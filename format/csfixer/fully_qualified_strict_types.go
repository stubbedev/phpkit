package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	psalmPrefix      = "psalm-"
	phpstanPrefix    = "phpstan-"
	tagTemplate      = "template"
	tagCovariant     = "template-covariant"
	tagContravariant = "template-contravariant"
	tagImportType    = "import-type"
	tagStarts        = "*{"
	callEnd          = "()"
)

type fullyQualifiedStrictTypes struct {
	onAny
	leadingSlash, importSymbols bool
	tags                        []string
}

func newFullyQualifiedStrictTypes(o *options) fixer {
	return fullyQualifiedStrictTypes{
		onAny:         onAny(classNameUsers),
		leadingSlash:  o.flag(optionLeadingBackslashInGlobalNamespace, false),
		importSymbols: o.flag(optionImportSymbols, false),
		tags:          o.texts(optionPhpdocTags, shortenedTags, nil),
	}
}

var (
	shortenedTags = []string{
		docs.TagParam, phpstanPrefix + docs.TagParam, phpstanPrefix + docs.TagProperty,
		phpstanPrefix + docs.TagPropertyRead, phpstanPrefix + docs.TagPropertyWrite, phpstanPrefix + docs.TagReturn,
		phpstanPrefix + docs.TagVar, docs.TagProperty, docs.TagPropertyRead, docs.TagPropertyWrite,
		psalmPrefix + docs.TagParam, psalmPrefix + docs.TagProperty, psalmPrefix + docs.TagPropertyRead,
		psalmPrefix + docs.TagPropertyWrite, psalmPrefix + docs.TagReturn, psalmPrefix + docs.TagVar, docs.TagReturn,
		tagSee, docs.TagThrows, docs.TagVar,
	}
	classNameUsers = tokens.SetOf(tokens.UseTrait, token.Attribute, token.Catch, token.DoubleColon, token.DocComment,
		token.Extends, token.Function, token.Implements, token.InstanceOf, token.New, token.Variable)
	beforeClassName = tokens.SetOf(token.InstanceOf, token.New, tokens.UseTrait, tokens.TypeColon)
	typeSeparators  = tokens.SetOf(tokens.TypeParenOpen, tokens.TypeParenClose, tokens.TypeAlternation, tokens.TypeIntersection)
	catchSeparators = tokens.SetOf(token.RightParen, token.Variable, tokens.TypeAlternation)
	extendsEnds     = tokens.SetOf(token.Implements, token.LeftBrace)
)

func (r fullyQualifiedStrictTypes) fix(f *file) {
	for i := range f.Namespaces() {
		s := newNameShortener(r, f, f.Namespaces()[i])
		var added []string
		if r.importSymbols {
			s.discovering = true
			s.run()
			added = s.importDiscovered()
			s.discovering = false
		}
		s.run()
		if len(added) > 0 {
			f.insertImports([]newImports{{kind: tokens.ImportClass, names: added}}, s.importPlace())
		}
	}
}

// nameShortener writes the names of classes in a namespace as short as its imports allow.
type nameShortener struct {
	fullyQualifiedStrictTypes
	*file
	classNames
	of tokens.Namespace
	// lastImport is the place where the last import ends, or None.
	lastImport int
	// discovering tells that names are only put in discovered, which has each once.
	discovering bool
	discovered  []string
	seen        map[string]bool
}

func newNameShortener(r fullyQualifiedStrictTypes, f *file, n tokens.Namespace) *nameShortener {
	s := &nameShortener{
		fullyQualifiedStrictTypes: r, file: f, of: n, lastImport: tokens.None, seen: map[string]bool{},
		classNames: classNames{namespace: n.Name, leadingSlash: r.leadingSlash},
	}
	for _, use := range f.Imports() {
		if use.Kind == tokens.ImportClass && n.Contains(use.Start) {
			s.uses.put(strings.TrimLeft(use.Name, token.TextNamespaceSeparator), use.Short)
			s.lastImport = use.End
		}
	}
	s.uses.index()
	return s
}

func (s *nameShortener) importPlace() int {
	if s.lastImport != tokens.None {
		return s.lastImport + 1
	}
	if s.of.End != 0 {
		return s.of.End + 1
	}
	if first := s.Next(s.of.Start); s.At(first).Is(token.Declare) {
		return s.NextOf(first, semicolon) + 1
	}
	return s.of.Start + 1
}

func (s *nameShortener) run() {
	depth := 0
	size := s.Len()
	for i := s.of.Start; i < s.of.ScopeEnd+s.Len()-size; i++ {
		switch t := s.At(i); t.Kind {
		case token.LeftBrace:
			depth++
		case token.RightBrace:
			s.leave(depth)
			depth--
		case token.Variable:
			if s.At(s.Prev(i)).Is(token.Identifier) {
				s.nameBefore(i)
			}
		case token.DoubleColon:
			s.nameBefore(i)
		case token.Function:
			s.signature(i)
		case token.Attribute:
			s.attributes(i)
		case token.Catch:
			s.catch(i)
		case token.Extends, token.Implements:
			s.parents(i)
		case token.Comment:
			if name, ok := attributeInComment(t.Text); ok && s.discovering {
				s.short(name)
			}
		case token.DocComment:
			s.reserveDeclared(depth+1, t.Text)
			s.docblock(i)
		default:
			if t.In(beforeClassName) || s.discovering && t.IsClassy() {
				s.nameAfter(i)
			}
		}
	}
	s.local = nil
}

// short gives how to write a name, and false when that is as it is.
func (s *nameShortener) short(name string) (string, bool) {
	if s.discovering {
		if !s.seen[name] && !s.isReserved(name) {
			s.seen[name] = true
			s.discovered = append(s.discovered, name)
		}
		return name, false
	}
	short := s.shorten(s.resolve(name))
	return short, short != name
}

// shortenAt writes the name between two places short, both included, and gives how many tokens that added.
func (s *nameShortener) shortenAt(start, end int) int {
	short, ok := s.short(s.Text(start, end))
	if !ok {
		return 0
	}
	size := s.Len()
	s.Override(start, end, tokens.NameTokens(short))
	return s.Len() - size
}

func (s *nameShortener) nameBefore(i int) {
	end := s.Prev(i)
	start := i
	for i = end; s.At(i).In(nameKinds); i = s.Prev(i) {
		start = i
	}
	if start <= end && !s.At(i).IsObjectOperator() {
		s.shortenAt(start, end)
	}
}

func (s *nameShortener) nameAfter(i int) {
	start := s.Next(i)
	end := i
	for i = start; s.At(i).In(nameKinds); i = s.Next(i) {
		end = i
	}
	if start != tokens.None && start <= end {
		s.shortenAt(start, end)
	}
}

func (s *nameShortener) signature(function int) {
	size := s.Len()
	for _, p := range s.Parameters(function) {
		if p.Type != nil {
			added := s.Len() - size
			s.typeAt(tokens.Span{Start: p.Type.Start + added, End: p.Type.End + added})
		}
	}
	if t := s.ReturnType(function); t != nil {
		s.typeAt(t.Span)
	}
}

func (s *nameShortener) typeAt(span tokens.Span) {
	if s.At(span.Start).Is(tokens.NullableType) {
		span.Start = s.Next(span.Start)
	}
	s.namesUntil(span.Start, typeSeparators, func(i, added int) bool {
		return i == tokens.None || i > span.End+added
	})
}

func (s *nameShortener) catch(i int) {
	s.namesUntil(s.Next(s.Next(i)), catchSeparators, func(i, _ int) bool { return s.At(i).Is(token.RightParen) })
}

func (s *nameShortener) parents(i int) {
	ends := extendsEnds
	if s.At(i).Is(token.Implements) {
		ends = leftBrace
	}
	s.namesUntil(s.Next(i), extendsEnds.With(token.Comma), func(i, _ int) bool { return s.At(i).In(ends) })
}

// namesUntil writes the names short that are from a place on between separators. The end is told by the
// place and how many tokens were added so far.
func (s *nameShortener) namesUntil(i int, separators tokens.Set, atEnd func(i, added int) bool) {
	size := s.Len()
	start, end := tokens.None, tokens.None
	for ; ; i = s.Next(i) {
		last := atEnd(i, s.Len()-size)
		if !last && !s.At(i).In(separators) {
			if start == tokens.None {
				start = i
			}
			end = i
			continue
		}
		if start != tokens.None {
			added := s.shortenAt(start, end)
			start = tokens.None
			if i != tokens.None {
				i += added
			}
		}
		if last {
			return
		}
	}
}

func (s *nameShortener) attributes(i int) {
	for _, a := range s.AttributeGroup(i).Attributes {
		before := a.Start
		for s.At(before).In(nameKinds) {
			before = s.Prev(before)
		}
		s.nameAfter(before)
	}
}

// attributeInComment gives the name after the first #[ in a comment that has one.
func attributeInComment(text string) (string, bool) {
	for i := strings.Index(text, token.TextAttribute); i >= 0; {
		start := i + len(token.TextAttribute)
		for start < len(text) && strings.IndexByte(token.TextSpaces, text[start]) >= 0 {
			start++
		}
		if end := classNameEnd(text, start); end > start {
			return text[start:end], true
		}
		next := strings.Index(text[start:], token.TextAttribute)
		if next < 0 {
			break
		}
		i = start + next
	}
	return token.TextNone, false
}

// classNameEnd gives where the name of a class from a place on ends, or that place when there is none.
func classNameEnd(text string, i int) int {
	at := i
	if at < len(text) && text[at] == token.CharBackslash {
		at++
	}
	end := docs.IdentifierEnd(text, at)
	if end < 0 {
		return i
	}
	for end < len(text) && text[end] == token.CharBackslash {
		next := docs.IdentifierEnd(text, end+1)
		if next < 0 {
			break
		}
		end = next
	}
	return end
}

// reserveDeclared keeps the names that a docblock declares, as those of templates, from being taken for
// classes.
func (s *nameShortener) reserveDeclared(depth int, text string) {
	for i := range len(text) {
		if text[i] != token.CharAsterisk {
			continue
		}
		at := docs.SkipBlanks(text, i+1)
		if at == len(text) || text[at] != token.CharAt {
			continue
		}
		tagEnd := at + 1
		for tagEnd < len(text) && strings.IndexByte(token.TextSpaces, text[tagEnd]) < 0 {
			tagEnd++
		}
		name := docs.SkipBlanks(text, tagEnd)
		if name == tagEnd || !declaresName(token.ToLowerASCII(text[at+1:tagEnd])) {
			continue
		}
		end := docs.IdentifierEnd(text, name)
		if end > 0 && (end == len(text) || strings.IndexByte(token.TextSpaces, text[end]) >= 0) {
			s.reserve(depth, text[name:end])
		}
	}
}

func declaresName(tag string) bool {
	if rest, ok := strings.CutPrefix(tag, psalmPrefix); ok {
		tag = rest
	} else {
		tag = strings.TrimPrefix(tag, phpstanPrefix)
	}
	switch tag {
	case tagTemplate, tagCovariant, tagContravariant, docs.TagType, tagImportType:
		return true
	default:
		return false
	}
}

func (s *nameShortener) docblock(i int) {
	if len(s.tags) == 0 {
		return
	}
	text := s.documentedTypes(s.At(i).Text)
	if slices.Contains(s.tags, tagSee) {
		text = s.documentedMembers(text)
	}
	s.SetText(i, text)
}

// textChange is a text with parts of it replaced from the start to the end.
type textChange struct {
	from string
	to   strings.Builder
	// done is up to where the text is in to.
	done int
}

func (c *textChange) replace(start, end int, text string) {
	if c.from[start:end] == text {
		return
	}
	c.to.WriteString(c.from[c.done:start])
	c.to.WriteString(text)
	c.done = end
}

func (c *textChange) String() string {
	if c.done == 0 {
		return c.from
	}
	return c.to.String() + c.from[c.done:]
}

// endsReference tells whether a type or a name may end before a place: white space, a } or nothing is there.
func endsReference(text string, i int) bool {
	return i == len(text) || text[i] == token.CharRightBrace || strings.IndexByte(token.TextSpaces, text[i]) >= 0
}

// documentedTypes writes the names in the types of tags short.
func (s *nameShortener) documentedTypes(text string) string {
	change := textChange{from: text}
	for i := 0; i < len(text); i++ {
		if strings.IndexByte(tagStarts, text[i]) < 0 {
			continue
		}
		at := docs.SkipBlanks(text, i+1)
		if at == len(text) || text[at] != token.CharAt {
			continue
		}
		tagEnd := at + 1
		for tagEnd < len(text) && strings.IndexByte(token.TextSpaces, text[tagEnd]) < 0 {
			tagEnd++
		}
		start := docs.SkipBlanks(text, tagEnd)
		if tagEnd == at+1 || start == tagEnd {
			continue
		}
		end := docs.TypesEnd(text, start, func(end int) bool { return endsReference(text, end) })
		if end < 0 {
			continue
		}
		types, tag := text[start:end], text[at+1:tagEnd]
		if slices.Contains(s.tags, tag) && (tag != tagSee || !strings.HasSuffix(types, callEnd)) {
			change.replace(start, end, s.shortType(types))
		}
		i = end - 1
	}
	return change.String()
}

func (s *nameShortener) shortType(text string) string {
	return docs.ParseType(text).Map(func(t docs.Type) docs.Type {
		if t.IsComposite() || classNameEnd(t.Text, 0) != len(t.Text) || t.Text == phpdoc.KeywordMin || t.Text == phpdoc.KeywordMax {
			return t
		}
		if short, ok := s.short(t.Text); ok {
			return docs.ParseType(short)
		}
		return t
	}).Text
}

// documentedMembers writes the names of classes short in each @see of a property or a method.
func (s *nameShortener) documentedMembers(text string) string {
	change := textChange{from: text}
	for i := 0; i < len(text); i++ {
		if strings.IndexByte(tagStarts, text[i]) < 0 {
			continue
		}
		rest, ok := strings.CutPrefix(text[docs.SkipBlanks(text, i+1):], phpdoc.TextTagMark+tagSee)
		if !ok {
			continue
		}
		tagEnd := len(text) - len(rest)
		start := docs.SkipBlanks(text, tagEnd)
		end := classNameEnd(text, start)
		if start == tagEnd || end == start {
			continue
		}
		memberEnd := documentedMemberEnd(text, end)
		if memberEnd == end || !endsReference(text, memberEnd) {
			continue
		}
		change.replace(start, end, s.shortType(text[start:end]))
		i = memberEnd - 1
	}
	return change.String()
}

// documentedMemberEnd gives where a ::$property or ::method() from a place on ends, or that place.
func documentedMemberEnd(text string, i int) int {
	rest, ok := strings.CutPrefix(text[i:], token.TextDoubleColon)
	if !ok {
		return i
	}
	w := newWordText(text)
	start := len(text) - len(rest)
	if name, isProperty := strings.CutPrefix(rest, token.TextVariablePrefix); isProperty {
		start = len(text) - len(name)
		if end := w.wordEnd(start); end > start {
			return end
		}
		return i
	}
	if end := w.wordEnd(start); end > start && strings.HasPrefix(text[end:], callEnd) {
		return end + len(callEnd)
	}
	return i
}
