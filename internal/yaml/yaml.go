package yaml

import (
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/token"
)

const (
	comment        = '#'
	seqMark        = '-'
	keyEnd         = ':'
	singleQuote    = '\''
	doubleQuote    = '"'
	flowSeqOpen    = '['
	flowSeqClose   = ']'
	flowMapOpen    = '{'
	flowMapClose   = '}'
	flowSep        = ','
	escape         = '\\'
	tagMark        = '!'
	literal        = "|"
	folded         = ">"
	nullMark       = "~"
	docStart       = "---"
	space          = token.TextSpace
	carriageReturn = "\r"
	escapedQuote   = "''"
	quoteText      = "'"
)

type Kind uint8

const (
	Null Kind = iota
	Plain
	Quoted
	Map
	Seq
	Opaque
)

type Node struct {
	Kind  Kind
	Text  string
	Items []Item
}

// Item is an entry of a map or list. At and End tell where the key is written, quotes included,
// and are both zero for one within braces.
type Item struct {
	Key     string
	Value   Node
	At, End uint32
}

func (n Node) Get(key string) (Node, bool) {
	for _, it := range n.Items {
		if it.Key == key {
			return it.Value, true
		}
	}
	return Node{}, false
}

type textLine struct {
	indent int
	text   string
	at     uint32
}

type parser struct {
	rest  string
	size  int
	line  textLine
	more  bool
	items []Item
	open  []Item
}

var parsers = sync.Pool{New: func() any { return new(parser) }}

func Read(src string, use func(Node)) {
	p := parsers.Get().(*parser)
	use(p.parse(src))
	p.release()
	parsers.Put(p)
}

func (p *parser) release() {
	clear(p.items)
	clear(p.open[:cap(p.open)])
	p.rest, p.line = token.TextNone, textLine{}
}

func (p *parser) parse(src string) Node {
	n := strings.Count(src, token.TextNewline) + 1
	p.items, p.open, p.rest = slices.Grow(p.items[:0], n), slices.Grow(p.open[:0], n), src
	p.size = len(src)
	p.advance()
	if !p.more {
		return Node{}
	}
	return p.block(p.line.indent)
}

func (p *parser) advance() {
	for p.rest != token.TextNone {
		raw, at := p.rest, p.size-len(p.rest)
		if end := strings.IndexByte(raw, token.CharNewline); end >= 0 {
			raw, p.rest = raw[:end], raw[end+1:]
		} else {
			p.rest = token.TextNone
		}
		raw = strings.TrimRight(raw, carriageReturn)
		text := strings.TrimLeft(raw, space)
		if text == token.TextNone || text[0] == comment || text == docStart {
			continue
		}
		p.line, p.more = textLine{len(raw) - len(text), text, uint32(at + len(raw) - len(text))}, true
		return
	}
	p.more = false
}

func (p *parser) push(it Item) { p.open = append(p.open, it) }

func (p *parser) close(kind Kind, from int) Node {
	start := len(p.items)
	p.items = append(p.items, p.open[from:]...)
	p.open = p.open[:from]
	return Node{Kind: kind, Items: p.items[start:len(p.items):len(p.items)]}
}

func (p *parser) block(indent int) Node {
	if p.more && isSeqItem(p.line.text) {
		return p.sequence(indent)
	}
	return p.mapping(indent)
}

func isSeqItem(text string) bool {
	return text[0] == seqMark && (len(text) == 1 || text[1] == space[0])
}

func (p *parser) sequence(indent int) Node {
	from := len(p.open)
	for p.more && p.line.indent == indent && isSeqItem(p.line.text) {
		line := p.line
		rest := strings.TrimLeft(line.text[1:], token.TextBlanks)
		if rest == token.TextNone {
			p.advance()
			p.push(Item{Value: p.child(indent)})
			continue
		}
		if _, _, _, keyed := splitKey(rest); !keyed && !isSeqItem(rest) {
			p.advance()
			p.push(Item{Value: p.inline(stripComment(rest), indent)})
			continue
		}
		skipped := len(line.text) - len(rest)
		p.line = textLine{indent + skipped, rest, line.at + uint32(skipped)}
		p.push(Item{Value: p.block(p.line.indent)})
	}
	return p.close(Seq, from)
}

func (p *parser) mapping(indent int) Node {
	from := len(p.open)
	for p.more && p.line.indent == indent {
		line := p.line
		key, value, end, ok := splitKey(line.text)
		if !ok {
			p.advance()
			p.skipDeeper(indent)
			continue
		}
		p.advance()
		item := Item{Key: key, At: line.at, End: line.at + uint32(end)}
		switch {
		case value == token.TextNone:
			item.Value = p.child(indent)
		case value == literal || value == folded || strings.HasPrefix(value, literal) || strings.HasPrefix(value, folded):
			p.skipDeeper(indent)
			item.Value = Node{Kind: Quoted}
		default:
			item.Value = p.inline(value, indent)
		}
		p.push(item)
	}
	return p.close(Map, from)
}

func (p *parser) child(indent int) Node {
	if p.more && (p.line.indent > indent || p.line.indent == indent && isSeqItem(p.line.text)) {
		return p.block(p.line.indent)
	}
	return Node{}
}

func (p *parser) skipDeeper(indent int) {
	for p.more && p.line.indent > indent {
		p.advance()
	}
}

func (p *parser) inline(value string, indent int) Node {
	if value[0] == flowSeqOpen || value[0] == flowMapOpen {
		for !balanced(value) && p.more && p.line.indent > indent {
			value += space + p.line.text
			p.advance()
		}
		n, _ := p.flow(value)
		return n
	}
	p.skipDeeper(indent)
	return scalarNode(value)
}

func balanced(s string) bool {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case flowSeqOpen, flowMapOpen:
			depth++
		case flowSeqClose, flowMapClose:
			depth--
		case singleQuote, doubleQuote:
			i += quotedEnd(s[i:])
		}
	}
	return depth <= 0
}

func quotedEnd(s string) int {
	quote := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case quote == doubleQuote && s[i] == escape:
			i++
		case s[i] == quote && quote == singleQuote && i+1 < len(s) && s[i+1] == singleQuote:
			i++
		case s[i] == quote:
			return i
		}
	}
	return len(s) - 1
}

func (p *parser) flow(s string) (Node, string) {
	s = strings.TrimLeft(s, token.TextBlanks)
	if s == token.TextNone {
		return Node{}, s
	}
	open := s[0]
	if open != flowSeqOpen && open != flowMapOpen {
		end := flowScalarEnd(s)
		return scalarNode(strings.TrimSpace(s[:end])), s[end:]
	}
	kind := Seq
	if open == flowMapOpen {
		kind = Map
	}
	from := len(p.open)
	rest := s[1:]
	for {
		rest = strings.TrimLeft(rest, token.TextBlanks)
		if rest == token.TextNone {
			return p.close(kind, from), rest
		}
		if rest[0] == flowSeqClose || rest[0] == flowMapClose {
			return p.close(kind, from), rest[1:]
		}
		if rest[0] == flowSep {
			rest = rest[1:]
			continue
		}
		var item Item
		if kind == Map {
			colon := flowScalarEnd(rest)
			if colon >= len(rest) || rest[colon] != keyEnd {
				p.open = p.open[:from]
				return Node{Kind: Opaque}, token.TextNone
			}
			item.Key = unquote(strings.TrimSpace(rest[:colon]))
			rest = rest[colon+1:]
		}
		item.Value, rest = p.flow(rest)
		p.push(item)
	}
}

func flowScalarEnd(s string) int {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case singleQuote, doubleQuote:
			i += quotedEnd(s[i:])
		case flowSep, flowSeqClose, flowMapClose:
			return i
		case keyEnd:
			if i+1 == len(s) || strings.IndexByte(token.TextBlanks, s[i+1]) >= 0 {
				return i
			}
		}
	}
	return len(s)
}

// splitKey gives the key and value of an entry of a map, and where the written key ends.
func splitKey(text string) (key, value string, end int, ok bool) {
	at := 0
	if text[0] == flowSeqOpen || text[0] == flowMapOpen {
		return token.TextNone, token.TextNone, 0, false
	}
	if text[0] == singleQuote || text[0] == doubleQuote {
		at = quotedEnd(text) + 1
	}
	for i := at; i < len(text); i++ {
		if text[i] != keyEnd || i+1 < len(text) && strings.IndexByte(token.TextBlanks, text[i+1]) < 0 {
			continue
		}
		written := strings.TrimSpace(text[:i])
		return unquote(written), stripComment(strings.TrimSpace(text[i+1:])), len(written), true
	}
	return token.TextNone, token.TextNone, 0, false
}

func stripComment(value string) string {
	if value == token.TextNone || value[0] == comment {
		return token.TextNone
	}
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case singleQuote, doubleQuote:
			if i == 0 {
				i += quotedEnd(value)
			}
		case comment:
			if strings.IndexByte(token.TextBlanks, value[i-1]) >= 0 {
				return strings.TrimSpace(value[:i])
			}
		}
	}
	return value
}

func scalarNode(value string) Node {
	switch {
	case value == token.TextNone || value == nullMark:
		return Node{}
	case value[0] == tagMark:
		return Node{Kind: Opaque}
	case value[0] == singleQuote || value[0] == doubleQuote:
		return Node{Kind: Quoted, Text: unquote(value)}
	}
	return Node{Kind: Plain, Text: value}
}

func unquote(s string) string {
	if s == token.TextNone {
		return s
	}
	switch s[0] {
	case singleQuote:
		return strings.ReplaceAll(s[1:quotedEnd(s)], escapedQuote, quoteText)
	case doubleQuote:
		return unescapeDouble(s[1:quotedEnd(s)])
	}
	return s
}

func unescapeDouble(s string) string {
	if strings.IndexByte(s, escape) < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == escape && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
