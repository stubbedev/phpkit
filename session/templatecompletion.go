package session

import (
	"iter"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// WordKind tells what the text of a Completion is that is of no symbol.
type WordKind uint8

const (
	// NoWord is of a symbol.
	NoWord WordKind = iota
	// WordItem is the key of an item of an array.
	WordItem
	// WordTag is the name of a tag of a template.
	WordTag
	// WordAttribute is what the markup of a component passes that has no class.
	WordAttribute
	wordKinds
)

const (
	textWordItem      = "item"
	textWordTag       = "tag"
	textWordAttribute = "attribute"
)

var wordKindTexts = [wordKinds]string{WordItem: textWordItem, WordTag: textWordTag, WordAttribute: textWordAttribute}

func (k WordKind) String() string { return wordKindTexts[k] }

const methodMount = "mount"

// tagSlot gives the place of the name of a tag, if that is what is written at an offset of a template.
func tagSlot(seen Inspection, language analyzer.TemplateExtension, offset uint32) (slot, bool) {
	for _, t := range slices.Backward(seen.Tree.Tokens(nil, seen.Src[:offset])) {
		if t.Kind != token.OpenTag || t.Start == t.End {
			continue
		}
		typed := strings.TrimLeft(seen.Src[t.End:offset], token.TextBlanks+token.TextNewline)
		isName := strings.IndexFunc(typed, func(r rune) bool { return r < utf8.RuneSelf && !lexer.IsLabelChar(byte(r)) }) < 0
		return slot{kind: slotTag, start: offset - uint32(len(typed))}, isName && language.OpensTag(t.Text(seen.Src))
	}
	return slot{}, false
}

// arrayKeyedAt gives the array whose key is written as a string at an offset.
func arrayKeyedAt(seen Inspection, offset uint32) (ast.Expr, bool) {
	if at, ok := cursor.StringDimAt(seen.Tree, seen.Src, offset); ok && at.Value == cursor.ArgString {
		return at.Fetch.Array(), true
	}
	at := int(offset)
	for at > 0 && lexer.IsLabelChar(seen.Src[at-1]) {
		at--
	}
	if at < 2 || strings.IndexByte(token.TextQuotes, seen.Src[at-1]) < 0 || seen.Src[at-2] != token.CharLeftBracket {
		return ast.Expr{}, false
	}
	return endingAt(seen.Tree, uint32(at-2))
}

// endingAt gives the whole expression that ends at an offset.
func endingAt(tree *ast.File, offset uint32) (found ast.Expr, ok bool) {
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if e, is := ast.As[ast.Expr](n); is && !ok && n.Span().End == offset && n.Span().Start < offset {
			found, ok = e, true
		}
		return !ok
	})
	return found, ok
}

func (c *completing) word(kind WordKind, text string, t types.Type) *Completion {
	at := slices.IndexFunc(c.found, func(had Completion) bool { return had.Word == kind && had.Text == text })
	if at < 0 {
		at = len(c.found)
		c.found = append(c.found, Completion{Word: kind, Text: text, Type: t})
	} else {
		c.found[at].Type = c.arena.Union(c.found[at].Type, t)
	}
	return &c.found[at]
}

// tags adds the names of the tags of a language.
func (c *completing) tags() {
	names := slices.Collect(c.language.Names(token.TemplateTag))
	slices.Sort(names)
	for _, name := range slices.Compact(names) {
		if c.begins(name) {
			c.found = append(c.found, Completion{Word: WordTag, Text: name})
		}
	}
}

// items adds the keys that an array is known to have.
func (c *completing) items(array types.Type) {
	first, shapes := len(c.found), 0
	had := map[string]int{}
	for atom := range array.Atoms() {
		if atom.Kind() != types.KindShape {
			continue
		}
		shapes++
		for item := range atom.Elems() {
			if name, ok := item.Key().StringValue(); ok && c.begins(name) {
				one := c.word(WordItem, name, c.arena.Import(item.Value()))
				if one.Possibly = one.Possibly || item.Optional(); !item.Optional() {
					had[name]++
				}
			}
		}
	}
	for i := first; i < len(c.found); i++ {
		c.found[i].Possibly = c.found[i].Possibly || had[c.found[i].Text] < shapes
	}
}

// parameterAt is a parameter that an argument may name.
type parameterAt struct {
	Symbol
	of       types.Type
	variadic bool
}

func parametersOfMember(m codex.Member) iter.Seq[parameterAt] {
	return func(yield func(parameterAt) bool) {
		for p := range m.Params() {
			if !yield(parameterAt{Symbol{Kind: SymbolVariable, Name: p.Name(), Scope: codeAtMember(m)}, p.Type(), p.Flags()&symbols.Variadic != 0}) {
				return
			}
		}
	}
}

// parameter adds one that an argument can name.
func (c *completing) parameter(p parameterAt) {
	if !slices.ContainsFunc(c.found, func(had Completion) bool { return had.Symbol == p.Symbol }) {
		c.found = append(c.found, Completion{Symbol: p.Symbol, Type: c.arena.Import(p.of), Argument: true})
	}
}

// functionsNamed gives the parameters of each function of a template that the name at a place in another
// may mean.
func (s *Session) functionsNamed(path string, offset uint32) (found [][]parameterAt, err error) {
	n := s.names
	if len(n.parts) == 0 {
		return nil, nil
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	used, ok, err := s.usedAt(path, offset)
	if !ok || err != nil {
		return nil, err
	}
	l, err := s.lookup()
	if err != nil {
		return nil, err
	}
	all, err := l.candidates(used.UsedWithin, used.at)
	if err != nil {
		return nil, err
	}
	for _, one := range named(all, used.Text) {
		f, err := s.file(one.at.path)
		if err != nil {
			continue
		}
		if parameters, ok := functionWritten(f, one.At); ok {
			found = append(found, parameters)
		}
	}
	return found, nil
}

// functionWritten gives the parameters of the function that a template writes under the name at a place,
// which stands right before it.
func functionWritten(f *file, name ast.Span) (found []parameterAt, ok bool) {
	src := f.body.text()
	tree, _ := f.read()
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		tag, is := ast.As[ast.TemplateUse](n)
		if ok || !is || tag.Use() != token.TemplateTag || tag.Args().IsNil() || tag.Args().Args().Len() < 2 {
			return !ok
		}
		args := tag.Args().Args()
		if !args.At(0).Span().Covers(name) || args.At(1).Value().Kind() != ast.KindClosure {
			return true
		}
		written := args.At(1).Value().Node()
		for p := range parametersOf(written) {
			found = append(found, parameterAt{Symbol{Kind: SymbolVariable, Name: ast.VariableName(src, p.Var()), Scope: Location{Path: f.path, Span: written.Span()}}, types.Type{}, p.Variadic()})
		}
		ok = true
		return false
	})
	return found, ok
}

// attributes adds what the component takes in whose markup a name is awaited at the position.
func (c *completing) attributes(s *Session) error {
	var tag naming.Tag
	for one := range s.names.tagsOf(c.seen.Tree, c.seen.Src[:c.offset]) {
		tag = one
	}
	if tag.Awaited == (ast.Span{}) {
		return nil
	}
	passes := func(name string) bool {
		return slices.ContainsFunc(tag.Passed, func(v naming.TagVariable) bool { return v.Name == name && v.Name != tag.Awaited.Text(c.seen.Src) })
	}
	known := false
	for _, name := range tag.Classes {
		if k, ok := c.in.Class(name); ok {
			known = true
			c.taken(k, passes)
		}
	}
	if known {
		return nil
	}
	s.names.mu.Lock()
	components, err := s.namesOf(naming.Component)
	s.names.mu.Unlock()
	if err != nil {
		return err
	}
	for _, one := range components {
		if one.Text != tag.At.Text(c.seen.Src) || hostfs.Key(one.Path) == hostfs.Key(c.path) {
			continue
		}
		declared := s.passedBy(one.Path, true)
		for _, v := range declared.defaults {
			if c.begins(v.Name) && !passes(v.Name) {
				c.word(WordAttribute, v.Name, c.arena.Import(v.Type))
			}
		}
		for _, name := range declared.required {
			if c.begins(name) && !passes(name) {
				c.word(WordAttribute, name, c.arena.Mixed(types.MixedAny))
			}
		}
	}
	return nil
}

// taken adds what a component with a class takes: the parameters of its method that mounts it, and the
// other properties that can be written.
func (c *completing) taken(k codex.Class, passes func(string) bool) {
	mounted := map[string]bool{}
	if mounts, ok := k.Method(methodMount); ok {
		for p := range parametersOfMember(mounts.Member()) {
			mounted[p.Name] = true
			if c.begins(p.Name) && !passes(p.Name) {
				c.parameter(p)
			}
		}
	}
	for look := range k.Members() {
		m := look.Member()
		if m.Kind() != symbols.Property || m.Flags()&symbols.Static != 0 || look.Visibility() != symbols.Public || mounted[look.Name()] || !c.begins(look.Name()) || passes(look.Name()) {
			continue
		}
		of := SymbolOf(look.Declaring(), m)
		of.Name = look.Name()
		c.found = append(c.found, Completion{Symbol: of, Type: look.Type(c.arena), Argument: true})
	}
}
