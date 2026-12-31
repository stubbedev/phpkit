// Package neon reads NEON, the format of the configuration of Nette and PHPStan.
package neon

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

const (
	charItem   = '-'
	charEscape = token.CharBackslash
	blanks     = " \t\r"
	// NoParent is the parent of an entry at the outermost level.
	NoParent = -1

	heredocSingle = "'''"
	heredocDouble = `"""`
	twoSingle     = "''"
	opens         = "([{,=:'\"\n"
	escapes       = `nt"\/`
	escaped       = "\n\t\"\\/"
)

// Entry is an entry of a map, which has a Key, or an Item of a list. Its Value is as it is written,
// without quotes. That of a list or map which is written on one line also has its entries, and one
// whose entries are on lines of their own has no Value.
type Entry struct {
	Parent int
	Key    string
	Value  string
	Item   bool
	// Quoted tells that the value is text, whatever it looks like.
	Quoted bool
	// At is the line that it begins on.
	At ast.Span
}

type level struct {
	indent int
	entry  int
}

type reader struct {
	lines []string
	// start is where the next line begins, and at the line that is read.
	start   uint32
	at      ast.Span
	next    int
	entries []Entry
	stack   []level
}

// Parse gives the entries of a source, each behind its parent.
func Parse(src string) []Entry {
	r := &reader{lines: strings.Split(src, token.TextNewline)}
	for r.next < len(r.lines) {
		r.line()
	}
	return r.entries
}

// Children gives the entries of one of them, or the outermost of NoParent.
func Children(entries []Entry, parent int) (indexes []int) {
	for i := parent + 1; i < len(entries); i++ {
		if entries[i].Parent < parent {
			break
		}
		if entries[i].Parent == parent {
			indexes = append(indexes, i)
		}
	}
	return indexes
}

// take gives the next line.
func (r *reader) take() string {
	line := r.lines[r.next]
	r.next++
	r.start += uint32(len(line) + len(token.TextNewline))
	return line
}

func (r *reader) line() {
	start := r.start
	content := strings.TrimRight(stripComment(r.take()), blanks)
	indent := len(content) - len(strings.TrimLeft(content, blanks))
	r.at = ast.Span{Start: start + uint32(indent), End: start + uint32(len(content))}
	content = content[indent:]
	if content == token.TextNone {
		return
	}
	for len(r.stack) > 0 && r.stack[len(r.stack)-1].indent >= indent {
		r.stack = r.stack[:len(r.stack)-1]
	}
	parent := NoParent
	if len(r.stack) > 0 {
		parent = r.stack[len(r.stack)-1].entry
	}
	rest, isItem := listItem(content)
	if !isItem {
		key, value, _ := splitKey(content)
		r.stack = append(r.stack, level{indent, r.add(parent, key, r.whole(value), false)})
		return
	}
	key, value, mapped := splitKey(rest)
	if !mapped {
		r.stack = append(r.stack, level{indent, r.add(parent, token.TextNone, r.whole(rest), true)})
		return
	}
	item := r.add(parent, token.TextNone, token.TextNone, true)
	r.stack = append(r.stack, level{indent, item}, level{indent + len(content) - len(rest), r.add(item, key, r.whole(value), false)})
}

// whole adds the lines that a value goes on for.
func (r *reader) whole(value string) string {
	for _, quote := range [...]string{heredocSingle, heredocDouble} {
		if !strings.HasPrefix(value, quote) {
			continue
		}
		var lines []string
		for r.next < len(r.lines) {
			line := r.take()
			if strings.TrimSpace(line) == quote {
				break
			}
			lines = append(lines, line)
		}
		return quote + strings.Join(unindented(lines), token.TextNewline) + quote
	}
	for r.next < len(r.lines) && open(value) {
		value += token.TextNewline + stripComment(r.take())
	}
	return strings.TrimRight(value, blanks)
}

func unindented(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}
	indent := lines[0][:len(lines[0])-len(strings.TrimLeft(lines[0], blanks))]
	for i, line := range lines {
		lines[i] = strings.TrimPrefix(line, indent)
	}
	return lines
}

func (r *reader) add(parent int, key, raw string, item bool) int {
	at := len(r.entries)
	value, quoted := unquote(raw)
	r.entries = append(r.entries, Entry{Parent: parent, Key: key, Value: value, Item: item, Quoted: quoted, At: r.at})
	if inner, ok := bracketed(raw); ok {
		for part := range parts(inner) {
			if name, of, mapped := splitKey(part); mapped {
				r.add(at, name, of, false)
			} else {
				r.add(at, token.TextNone, part, true)
			}
		}
	}
	return at
}

func bracketed(raw string) (string, bool) {
	if len(raw) < len(twoSingle) {
		return token.TextNone, false
	}
	switch [...]byte{raw[0], raw[len(raw)-1]} {
	case [...]byte{token.CharLeftBracket, token.CharRightBracket}, [...]byte{token.CharLeftBrace, token.CharRightBrace}:
		return raw[1 : len(raw)-1], true
	}
	return token.TextNone, false
}

// parts gives what is between the commas and line ends of a list on one line.
func parts(inner string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for inner != token.TextNone {
			end := unquoted(inner, func(i, depth int) bool {
				return depth == 0 && (inner[i] == token.CharComma || inner[i] == token.CharNewline)
			})
			part := strings.TrimSpace(inner[:end])
			inner = inner[min(end+1, len(inner)):]
			if part != token.TextNone && !yield(part) {
				return
			}
		}
	}
}

func listItem(content string) (string, bool) {
	if content[0] != charItem {
		return token.TextNone, false
	}
	if len(content) == 1 {
		return token.TextNone, true
	}
	if !blank(content[1]) {
		return token.TextNone, false
	}
	return strings.TrimLeft(content[1:], blanks), true
}

func stripComment(line string) string {
	at := unquoted(line, func(i, _ int) bool {
		return line[i] == token.CharHash && (i == 0 || blank(line[i-1]))
	})
	return line[:at]
}

// splitKey gives the key and value of an entry of a map. What has no key is all value.
func splitKey(content string) (key, value string, mapped bool) {
	at := unquoted(content, func(i, depth int) bool {
		return content[i] == token.CharColon && depth == 0 && (i+1 == len(content) || blank(content[i+1]))
	})
	if at == len(content) {
		return token.TextNone, content, false
	}
	key, _ = unquote(strings.TrimRight(content[:at], blanks))
	return key, strings.TrimLeft(content[at+1:], blanks), true
}

func blank(c byte) bool { return strings.IndexByte(blanks, c) >= 0 }

// open tells whether a bracket of a value is not closed yet.
func open(s string) bool {
	if s == token.TextNone || s[0] != token.CharLeftBracket && s[0] != token.CharLeftBrace {
		return false
	}
	closed := false
	unquoted(s, func(i, depth int) bool {
		closed = depth == 1 && (s[i] == token.CharRightBracket || s[i] == token.CharRightBrace)
		return closed
	})
	return !closed
}

func unquoted(s string, match func(i, depth int) bool) int {
	var quote byte
	depth := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == charEscape && quote == token.CharDoubleQuote {
				i++
			} else if c == quote {
				quote = 0
			}
		case (c == token.CharSingleQuote || c == token.CharDoubleQuote) && starts(s, i):
			quote = c
		case match(i, depth):
			return i
		case c == token.CharLeftParen || c == token.CharLeftBracket || c == token.CharLeftBrace:
			depth++
		case c == token.CharRightParen || c == token.CharRightBracket || c == token.CharRightBrace:
			depth--
		}
	}
	return len(s)
}

// starts tells whether a quote is not within a word, as that of don't is.
func starts(s string, at int) bool {
	return at == 0 || blank(s[at-1]) || strings.IndexByte(opens, s[at-1]) >= 0
}

func unquote(s string) (text string, quoted bool) {
	for _, quote := range [...]string{heredocSingle, heredocDouble} {
		if inner, ok := strings.CutPrefix(s, quote); ok && strings.HasSuffix(inner, quote) {
			return strings.TrimSuffix(inner, quote), true
		}
	}
	if len(s) < len(twoSingle) || s[0] != s[len(s)-1] {
		return s, false
	}
	inner := s[1 : len(s)-1]
	switch s[0] {
	case token.CharSingleQuote:
		return strings.ReplaceAll(inner, twoSingle, twoSingle[:1]), true
	case token.CharDoubleQuote:
		return unescape(inner), true
	}
	return s, false
}

func unescape(s string) string {
	if strings.IndexByte(s, charEscape) < 0 {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != charEscape || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		if at := strings.IndexByte(escapes, s[i]); at >= 0 {
			b.WriteByte(escaped[at])
		} else {
			b.WriteString(s[i-1 : i+1])
		}
	}
	return b.String()
}
