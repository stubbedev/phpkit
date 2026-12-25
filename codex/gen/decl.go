package main

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	space        = string(rune(token.CharSpace))
	indent       = space + space + space + space
	listSep      = string(rune(token.CharComma)) + space
	statementEnd = string(rune(token.CharSemicolon))
	emptyBody    = space + openBrace + closeBrace
	openBrace    = string(rune(token.CharLeftBrace))
	closeBrace   = string(rune(token.CharRightBrace))
	closeParen   = string(rune(token.CharRightParen))
	typeSep      = string(rune(token.CharColon)) + space
	assign       = space + string(rune(token.CharEquals)) + space
	ampersand    = string(rune(token.CharAmpersand))
	docOpen      = token.TextDocCommentStart + token.TextNewline
	docLine      = space + asterisk + space + string(rune(token.CharAt))
	asterisk     = string(rune(token.CharAsterisk))
	docClose     = space + token.TextBlockCommentEnd + token.TextNewline
	fileStart    = token.TextOpenTag + token.TextNewline
	readsState   = token.TextAttribute + token.TextNamespaceSeparator + token.TextJetBrainsPure + token.TextLeftParen + token.TextTrue + closeParen +
		closeAttribute
	closeAttribute = string(rune(token.CharRightBracket))
	singleQuote    = string(rune(token.CharSingleQuote))
)

type role uint8

const (
	roleHead role = iota
	roleParam
	roleOut
	roleReturn
	roleTail
)

type tag struct {
	kind     phpdoc.TagKind
	role     role
	index    int
	name     string
	text     string
	dropped  bool
	decisive bool
}

type param struct {
	name     string
	native   string
	text     string
	variadic bool
	byRef    bool
	optional bool
}

type callable struct {
	name            string
	head            string
	params          []param
	tail            string
	native          string
	documented      bool
	tentative       bool
	deprecated      string
	private         bool
	introduced      bool
	inherited       bool
	added           bool
	readsState      bool
	returnsAsStated bool
	tags            []tag
	base            codex.Member
}

func (c *callable) overlaid() bool { return c.added || len(c.tags) > 0 || c.readsState }

type member struct {
	kind       symbols.MemberKind
	name       string
	text       string
	private    bool
	added      bool
	deprecated string
	defined    string
	tags       []tag
}

func (m *member) declaration() string {
	if m.deprecated != token.TextNone && m.defined != token.TextNone {
		return m.defined
	}
	return m.text
}

type class struct {
	header   string
	concrete bool
	extends  string
	parents  []string
	tags     []tag
	members  []member
	methods  []callable
}

type decl struct {
	namespace string
	uses      []string
	key       string
	group     string
	class     *class
	fn        *callable
	other     *member
}

func (d *decl) owner() string {
	owner, _, _ := strings.Cut(d.key, token.TextDoubleColon)
	return owner
}

func (d *decl) extends(prev *decl) bool {
	return d.class != nil && prev.class != nil && d.owner() == prev.owner() && d.class.header == prev.class.header &&
		d.namespace == prev.namespace && slices.Equal(d.uses, prev.uses) &&
		(slices.Equal(d.class.tags, prev.class.tags) || !d.class.adds() && !prev.class.adds())
}

func joinDecls(decls []*decl) []*decl {
	var out []*decl
	for _, d := range decls {
		if len(out) == 0 {
			out = append(out, d)
			continue
		}
		if last := out[len(out)-1]; d.fn != nil && last.fn != nil && d.namespace == last.namespace && d.fn.joins(last.fn) {
			whole, fn := *last, *last.fn
			fn.join(d.fn)
			whole.fn = &fn
			out[len(out)-1] = &whole
			continue
		}
		if !d.extends(out[len(out)-1]) {
			out = append(out, d)
			continue
		}
		joined, class := *out[len(out)-1], *out[len(out)-1].class
		class.tags = joinTags(class.tags, d.class.tags)
		class.members = slices.Concat(class.members, d.class.members)
		class.methods = joinMethods(slices.Concat(class.methods, d.class.methods))
		joined.class = &class
		out[len(out)-1] = &joined
	}
	return out
}

func (t *tag) String() string {
	if t.text == token.TextNone {
		return t.name
	}
	return t.name + space + t.text
}

type tagSpan struct {
	start, end int
	tag        *tag
}

type printer struct {
	b     strings.Builder
	spans []tagSpan
}

func (p *printer) file(decls []*decl) {
	p.b.WriteString(fileStart)
	var prev *decl
	for _, d := range decls {
		if prev == nil || d.namespace != prev.namespace || !slices.Equal(d.uses, prev.uses) {
			if prev != nil {
				p.b.WriteString(closeBrace + token.TextNewline)
			}
			p.open(d)
		}
		p.decl(d)
		prev = d
	}
	if prev != nil {
		p.b.WriteString(closeBrace + token.TextNewline)
	}
}

func (p *printer) open(d *decl) {
	p.b.WriteString(token.TextNewline + token.TextNamespace + space)
	if d.namespace != token.TextNone {
		p.b.WriteString(d.namespace + space)
	}
	p.b.WriteString(openBrace + token.TextNewline)
	for _, u := range d.uses {
		p.b.WriteString(u + token.TextNewline)
	}
}

func (p *printer) decl(d *decl) {
	p.b.WriteString(token.TextNewline)
	switch {
	case d.class != nil:
		p.class(d.class)
	case d.fn != nil:
		p.callable(token.TextNone, d.fn)
	default:
		p.member(token.TextNone, d.other)
	}
}

func (p *printer) class(c *class) {
	p.docs(token.TextNone, c.tags, nil)
	p.b.WriteString(c.header + token.TextNewline + openBrace + token.TextNewline)
	for i := range c.members {
		p.member(indent, &c.members[i])
	}
	for i := range c.methods {
		p.callable(indent, &c.methods[i])
	}
	p.b.WriteString(closeBrace + token.TextNewline)
}

func (p *printer) member(prefix string, m *member) {
	p.docs(prefix, m.tags, nil)
	p.attribute(prefix, m.deprecated)
	p.b.WriteString(prefix + m.declaration() + token.TextNewline)
}

func (p *printer) attribute(prefix, text string) {
	if text != token.TextNone {
		p.b.WriteString(prefix + text + token.TextNewline)
	}
}

func (p *printer) callable(prefix string, c *callable) {
	p.docs(prefix, c.tags, c.params)
	p.attribute(prefix, c.deprecated)
	if c.readsState {
		p.attribute(prefix, readsState)
	}
	p.b.WriteString(prefix + c.head + token.TextLeftParen)
	for i, param := range c.params {
		if i > 0 {
			p.b.WriteString(listSep)
		}
		p.b.WriteString(param.text)
	}
	p.b.WriteString(closeParen + c.tail + token.TextNewline)
}

func (p *printer) docs(prefix string, tags []tag, params []param) {
	order := make([]*tag, 0, len(tags))
	for i := range tags {
		if !tags[i].dropped {
			order = append(order, &tags[i])
		}
	}
	if len(order) == 0 {
		return
	}
	slices.SortStableFunc(order, func(a, b *tag) int {
		return cmp.Or(cmp.Compare(a.role, b.role), cmp.Compare(a.index, b.index))
	})
	p.b.WriteString(prefix + docOpen)
	for _, t := range order {
		start := p.b.Len()
		p.b.WriteString(prefix + docLine + t.name)
		if t.text != token.TextNone {
			p.b.WriteString(space + t.text)
		}
		if t.role == roleParam || t.role == roleOut {
			p.b.WriteString(space + token.TextVariablePrefix + params[t.index].name)
		}
		p.spans = append(p.spans, tagSpan{start: start, end: p.b.Len(), tag: t})
		p.b.WriteString(token.TextNewline)
	}
	p.b.WriteString(prefix + docClose)
}

func (p *printer) tagAt(offset int) (*tag, bool) {
	i, found := slices.BinarySearchFunc(p.spans, offset, func(s tagSpan, at int) int {
		switch {
		case at < s.start:
			return 1
		case at >= s.end:
			return -1
		}
		return 0
	})
	if !found {
		return nil, false
	}
	return p.spans[i].tag, true
}
