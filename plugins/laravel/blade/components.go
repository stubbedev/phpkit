package blade

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	componentClose = "</x-"
	colonClose     = "</x:"
	slotName       = "slot"
	nameAttribute  = "name"
	attributeMarks = "-:.@%"
	tagEnds        = "/>"
	selfClosing    = "/>"
	bind           = "bind:"
	colon          = ":"
)

// Component is a tag as <x-card title="a" :$user>, by its name behind the x- or x:.
type Component struct {
	Name       string
	At         ast.Span
	Attributes []Attribute
	// Slots are the names of those that are given by tags within it.
	Slots []string
	// Open tells that it is given attributes that are computed.
	Open bool
}

type AttributeKind uint8

const (
	// Text is one with text as its value, of which echoes may be a part.
	Text AttributeKind = iota
	// Flag has no value and is true.
	Flag
	// Expression has PHP at its place.
	Expression
)

type Attribute struct {
	Name string
	Kind AttributeKind
	At   ast.Span
}

// Components finds the tags of components in a template, in the order in which they begin.
func (c Custom) Components(src string) []Component {
	if !strings.Contains(src, componentOpen) && !strings.Contains(src, colonOpen) {
		return nil
	}
	var found components
	r := reader{src: src, version: token.Latest, own: c.directives(), components: &found}
	r.read()
	return found.all
}

type components struct {
	all []Component
	// open are those whose end was not met yet, by their place.
	open []int
}

func (c *components) begin(src string, pos int) {
	t := tagReader{src: src, pos: pos + len(componentOpen)}
	name := t.name()
	short, isSlot := strings.CutPrefix(name, slotName)
	isSlot = isSlot && (short == token.TextNone || short[0] == token.CharColon)
	found := Component{Name: name, At: ast.Span{Start: uint32(t.pos - len(name)), End: uint32(t.pos)}}
	closed := t.attributes(&found)
	if isSlot {
		c.slot(src, strings.TrimPrefix(short, colon), found.Attributes)
		return
	}
	if !closed {
		c.open = append(c.open, len(c.all))
	}
	c.all = append(c.all, found)
}

func (c *components) slot(src, name string, attributes []Attribute) {
	if len(c.open) == 0 {
		return
	}
	of := &c.all[c.open[len(c.open)-1]]
	if name != token.TextNone {
		of.Slots = append(of.Slots, name)
		return
	}
	for _, a := range attributes {
		if a.Name != nameAttribute {
			continue
		}
		name = a.At.Text(src)
		if a.Kind != Text || strings.Contains(name, echoOpen) {
			of.Open = true
		} else {
			of.Slots = append(of.Slots, name)
		}
		return
	}
}

func (c *components) end(rest string) {
	name := rest[len(componentClose):]
	if after, ok := strings.CutPrefix(name, slotName); ok && (after == token.TextNone || !lexer.IsLabelChar(after[0])) {
		return
	}
	if n := len(c.open); n > 0 {
		c.open = c.open[:n-1]
	}
}

type tagReader struct {
	src string
	pos int
}

func (t *tagReader) name() string {
	from := t.pos
	for t.pos < len(t.src) && (lexer.IsLabelChar(t.src[t.pos]) || strings.IndexByte(attributeMarks, t.src[t.pos]) >= 0) {
		t.pos++
	}
	return t.src[from:t.pos]
}

// attributes reads up to the end of a tag, and tells whether that has no closing tag.
func (t *tagReader) attributes(to *Component) (closed bool) {
	for t.pos < len(t.src) {
		rest := t.src[t.pos:]
		switch {
		case rest[0] == token.CharGreaterThan:
			return false
		case strings.HasPrefix(rest, selfClosing):
			return true
		case strings.HasPrefix(rest, echoOpen):
			to.Open = true
			end := strings.Index(rest, echoClose)
			if end < 0 {
				return true
			}
			t.pos += end + len(echoClose)
		case strings.IndexByte(spaces+tagEnds, rest[0]) >= 0:
			t.pos++
		default:
			if !t.attribute(to) {
				to.Open = true
				return true
			}
		}
	}
	return true
}

func (t *tagReader) attribute(to *Component) bool {
	if strings.HasPrefix(t.src[t.pos:], colon+token.TextVariablePrefix) {
		from := t.pos + len(colon)
		t.pos = from + len(token.TextVariablePrefix)
		name := t.name()
		to.Attributes = append(to.Attributes, Attribute{Name: name, Kind: Expression, At: ast.Span{Start: uint32(from), End: uint32(t.pos)}})
		return true
	}
	name := t.name()
	if name == token.TextNone {
		return false
	}
	if name[0] == token.CharAt && t.directive() {
		return true
	}
	a := Attribute{Name: name, Kind: Flag}
	if strings.HasPrefix(t.src[t.pos:], assign) {
		t.pos += len(assign)
		a.Kind = Text
		if a.At = t.value(); a.At.End == uint32(len(t.src)) {
			return false
		}
	}
	bound, isBound := strings.CutPrefix(name, bind)
	if !isBound && !strings.HasPrefix(name, token.TextDoubleColon) {
		bound, isBound = strings.CutPrefix(name, colon)
	}
	if isBound && a.Kind == Text {
		a.Name, a.Kind = bound, Expression
	}
	a.Name = strings.TrimPrefix(a.Name, colon)
	to.Attributes = append(to.Attributes, a)
	return true
}

// directive skips the arguments of @class([...]) and @style([...]), if that is what was read. The
// attributes they give are no variables that a component would ask for.
func (t *tagReader) directive() bool {
	r := reader{src: t.src}
	_, end, closed := r.arguments(t.pos)
	if closed {
		t.pos = end
	}
	return closed
}

func (t *tagReader) value() ast.Span {
	if t.pos == len(t.src) {
		return ast.Span{Start: uint32(t.pos), End: uint32(t.pos)}
	}
	from, ends := t.pos, spaces+tagEnds
	if quote := strings.IndexByte(quotes, t.src[t.pos]); quote >= 0 {
		from, ends = from+1, quotes[quote:quote+1]
	}
	end := strings.IndexAny(t.src[from:], ends)
	if end < 0 {
		t.pos = len(t.src)
		return ast.Span{Start: uint32(from), End: uint32(t.pos)}
	}
	t.pos = from + end
	at := ast.Span{Start: uint32(from), End: uint32(t.pos)}
	if len(ends) == 1 {
		t.pos++
	}
	return at
}
