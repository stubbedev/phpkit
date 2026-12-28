package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	probeName      = "probe"
	probeOuter     = "outer"
	probeInner     = "inner"
	probePath      = probeName + token.TextSourceExtension
	errRendered    = "%s: rendered declaration does not parse: %s at %d in\n%s"
	errStray       = "%s: issue %q outside a doc tag in\n%s"
	reasonLeftover = "the type does not cover the tag text"
)

type drop struct {
	key    string
	tag    string
	reason string
}

func scan(path, src string) (*codex.File, []ast.Error, error) {
	var f *codex.File
	var syntax []ast.Error
	err := parser.Inspect(src, target, func(tree *ast.File) {
		syntax = tree.Errors
		resolved := names.Resolve(tree, src)
		f = codex.Scan(path, tree, src, resolved, symbols.Build(tree, src, resolved))
	})
	return f, syntax, err
}

func scanRendered(key, path, src string) (*codex.File, error) {
	f, syntax, err := scan(path, src)
	if err != nil {
		return nil, err
	}
	if len(syntax) > 0 {
		return nil, fmt.Errorf(errRendered, key, syntax[0].Message, syntax[0].Start, src)
	}
	return f, nil
}

func validate(d *decl) (*codex.File, []drop, error) {
	var drops []drop
	for {
		var p printer
		p.file([]*decl{d})
		src := p.b.String()
		if p.dropLeftovers(d.key, &drops) {
			continue
		}
		f, err := scanRendered(d.key, d.group, src)
		if err != nil {
			return nil, nil, err
		}
		clean := true
		for issue := range f.Issues() {
			t, ok := p.tagAt(int(issue.Span().Start))
			if !ok {
				return nil, nil, fmt.Errorf(errStray, d.key, issue.Message(), src)
			}
			clean = false
			if !t.dropped {
				t.dropped = true
				drops = append(drops, drop{key: d.key, tag: t.String(), reason: issue.Message()})
			}
		}
		if clean {
			return f, drops, nil
		}
	}
}

func (p *printer) dropLeftovers(key string, drops *[]drop) bool {
	var doc phpdoc.Doc
	found := false
	for _, s := range p.spans {
		line := token.TextDocCommentStart + p.b.String()[s.start:s.end] + space + token.TextBlockCommentEnd
		doc.Parse(line, ast.Span{Start: 0, End: uint32(len(line))})
		if len(doc.Errors) == 0 && len(doc.Tags) == 1 && doc.Tags[0].Description.End == doc.Tags[0].Description.Start {
			continue
		}
		s.tag.dropped, found = true, true
		*drops = append(*drops, drop{key: key, tag: s.tag.String(), reason: reasonLeftover})
	}
	return found
}

type narrower struct {
	checker *types.Checker
	arena   *types.Arena
}

func (n narrower) refuted(d *decl, f *codex.File) int {
	if d.fn == nil {
		return 0
	}
	dropped := 0
	for m := range f.Functions() {
		accepting, ok := codex.Accepting(token.TextNone, m.Name())
		if !ok {
			continue
		}
		taken := slices.Collect(accepting.Params())
		for i, p := range slices.Collect(m.Params()) {
			if i < len(taken) && !p.DocType().IsNil() && !taken[i].DocType().IsNil() && n.widens(taken[i].DocType(), p.DocType()) {
				dropped += d.fn.drop(roleParam, i)
			}
		}
	}
	return dropped
}

func (n narrower) widens(wide, narrow types.Type) bool {
	return n.checker.Contains(wide, narrow) && !n.checker.Contains(narrow, wide)
}

func (n narrower) filter(d *decl, f *codex.File, at base) int {
	dropped := 0
	if d.fn != nil {
		for m := range f.Functions() {
			dropped += n.callable(d.fn, m, at.functions[strings.ToLower(m.Name())])
		}
		return dropped
	}
	if d.class == nil {
		return 0
	}
	for c := range f.Classes() {
		for m := range c.Members(codex.Unnoted{}) {
			if m.Kind() != symbols.Method || m.Origin() != codex.Declared {
				continue
			}
			for i := range d.class.methods {
				if strings.EqualFold(d.class.methods[i].name, m.Name()) {
					dropped += n.callable(&d.class.methods[i], m, at.method(c.Name(), m.Name()))
				}
			}
		}
	}
	return dropped
}

func (n narrower) callable(c *callable, scanned, at codex.Member) int {
	native := c.base
	if native.File() == nil {
		native = scanned
	}
	dropped := 0
	switch {
	case untyped(at):
	case !n.narrows(native.Native(), scanned.DocType()):
		if !c.decides(roleReturn, 0) || equalText(native.Native(), scanned.DocType()) {
			dropped += c.drop(roleReturn, 0)
		}
	case !c.returnsAsStated && !c.decides(roleReturn, 0):
		for member := range n.undescribed(nativeAt(native, at), scanned.DocType()) {
			c.admit(roleReturn, 0, qualifyGlobal(member.String()))
		}
	}
	nativeParams := slices.Collect(native.Params())
	for i, p := range slices.Collect(scanned.Params()) {
		if i >= len(nativeParams) {
			continue
		}
		doc := p.DocType()
		nativeType := nativeParams[i].Native()
		if n.dropsNull(nativeType, doc) {
			if c.decides(roleParam, i) {
				c.params[i].dropNative()
				continue
			}
			doc = n.arena.Union(doc, n.arena.Null())
			c.admit(roleParam, i, token.TextNull)
		}
		if !untypedParam(at, i) && !n.narrows(nativeType, doc) {
			dropped += c.drop(roleParam, i)
		}
	}
	return dropped
}

func (n narrower) dropsNull(native, doc types.Type) bool {
	if native.IsNil() || doc.IsNil() || native.Kind() == types.KindMixed {
		return false
	}
	null := n.arena.Null()
	return n.checker.Contains(native, null) && !n.checker.Contains(doc, null)
}

func (c *callable) decides(r role, index int) bool {
	return slices.ContainsFunc(c.tags, func(t tag) bool { return t.role == r && t.index == index && t.decisive })
}

func (p *param) dropNative() {
	if _, name, typed := strings.Cut(p.text, space); typed && !strings.HasPrefix(p.text, token.TextVariablePrefix) {
		p.text = name
	}
}

func equalText(x, y types.Type) bool { return x.String() == y.String() }

func (c *callable) admit(r role, index int, member string) {
	for i := range c.tags {
		if t := &c.tags[i]; t.role == r && t.index == index && !t.dropped {
			t.text = member + phpdoc.TextUnion + t.text
		}
	}
}

func (n narrower) undescribed(native, doc types.Type) iter.Seq[types.Type] {
	return func(yield func(types.Type) bool) {
		if native.IsNil() || doc.IsNil() || !native.IsUnion() {
			return
		}
		for member := range native.Atoms() {
			if n.checker.Intersect(n.arena, member, doc).Kind() == types.KindNever && !yield(member) {
				return
			}
		}
	}
}

func (n narrower) narrows(native, doc types.Type) bool {
	if doc.IsNil() {
		return true
	}
	if native.IsNil() {
		return true
	}
	return !equalText(native, doc) && n.checker.Contains(native, doc)
}

func (c *callable) drop(r role, index int) int {
	dropped := 0
	for i := range c.tags {
		t := &c.tags[i]
		if t.role == r && t.index == index && !t.dropped {
			t.dropped = true
			dropped++
		}
	}
	return dropped
}

func (n narrower) prefers(owner, outer, inner string) (bool, error) {
	m, tags, err := probe(owner, owner, callable{
		params: []param{{name: probeOuter, text: token.TextVariablePrefix + probeOuter}, {name: probeInner, text: token.TextVariablePrefix + probeInner}},
		tail:   emptyBody,
		tags: []tag{
			{kind: phpdoc.TagParam, role: roleParam, index: 0, name: phpdoc.TagParam.String(), text: outer},
			{kind: phpdoc.TagParam, role: roleParam, index: 1, name: phpdoc.TagParam.String(), text: inner},
		},
	})
	switch {
	case err != nil || tags[1].tag.dropped:
		return false, err
	case tags[0].tag.dropped:
		return true, nil
	}
	o, i := m.Param(0).DocType(), m.Param(1).DocType()
	return o.Kind() == types.KindCallable && i.Kind() == types.KindCallable || n.checker.Contains(o, i), nil
}

func (n narrower) nativeType(within, owner, text string) (types.Type, error) {
	m, _, err := probe(within, owner, callable{tail: typeSep + text + emptyBody})
	return m.Native(), err
}

func probe(within, owner string, c callable) (codex.Member, []tagSpan, error) {
	c.name, c.head = probeName, token.TextFunction+space+probeName
	d := &decl{namespace: namespaceOf(within), fn: &c}
	if owner != token.TextNone {
		c.head = publicMethod + probeName
		d = &decl{namespace: d.namespace, class: &class{header: token.TextClass + space + lexer.LastSegment(owner), methods: []callable{c}}}
	}
	var p printer
	p.file([]*decl{d})
	f, err := scanRendered(probePath, probePath, p.b.String())
	if err != nil {
		return codex.Member{}, nil, err
	}
	for issue := range f.Issues() {
		if t, ok := p.tagAt(int(issue.Span().Start)); ok {
			t.dropped = true
		}
	}
	return probed(f, owner), p.spans, nil
}

func probed(f *codex.File, owner string) codex.Member {
	if owner == token.TextNone {
		for m := range f.Functions() {
			return m
		}
	}
	for c := range f.Classes() {
		for m := range c.Members(codex.Unnoted{}) {
			if m.Kind() == symbols.Method {
				return m
			}
		}
	}
	return codex.Member{}
}

func (b base) method(class, name string) codex.Member {
	c := b.classes[strings.ToLower(class)]
	if c.File() == nil {
		return codex.Member{}
	}
	m, _ := declaredMember(c, symbols.Method, name)
	return m
}

func nativeAt(latest, at codex.Member) types.Type {
	if at.File() == nil {
		return latest.Native()
	}
	return at.Native()
}

func untyped(m codex.Member) bool { return m.File() != nil && m.Native().IsNil() }

func untypedParam(m codex.Member, i int) bool {
	return m.File() != nil && (i >= m.NumParams() || m.Param(i).Native().IsNil())
}
