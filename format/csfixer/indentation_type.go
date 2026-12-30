package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	tabIndent = string(rune(token.CharTab))
	tabSpaces = 4
	spacedTab = oneSpace + oneSpace + oneSpace + oneSpace
)

type indentationType struct{ onAny }

func (indentationType) fix(f *file) {
	for i := range f.Len() {
		switch t := f.At(i); {
		case t.IsComment():
			f.SetText(i, indentComment(t.Text, f.Indent))
		case t.IsWhitespace():
			f.SetText(i, indentSpace(t.Text, f.Indent, f.At(i-1).HasNewline()))
		}
	}
}

// indentComment gives a comment with the indent of its lines written in one way. The tabs after four
// blanks or more are only replaced when another line has one after fewer.
func indentComment(text, indent string) string {
	tabs := false
	for line := range strings.SplitSeq(text, token.TextNewline) {
		tabs = tabs || strings.HasPrefix(line[min(leadingSpaces(line), tabSpaces-1):], tabIndent)
	}
	out := rewrite{src: text}
	for line := range strings.Lines(text) {
		size := leadingSpaces(line)
		blanks := line[:size]
		if tabs {
			blanks = line[:blanksSize(line)]
			if size < tabSpaces && size < len(blanks) {
				blanks = blanks[size:]
			}
			size = blanksSize(line)
			blanks = strings.ReplaceAll(blanks, tabIndent, spacedTab)
		}
		out.put(inIndent(blanks, indent))
		out.put(line[size:])
	}
	return out.text()
}

func leadingSpaces(line string) int {
	return len(line) - len(strings.TrimLeft(line, oneSpace))
}

// inIndent gives blanks with a tab for each four of them when the indent is a tab.
func inIndent(blanks, indent string) string {
	if indent != tabIndent {
		return blanks
	}
	return strings.ReplaceAll(blanks, spacedTab, tabIndent)
}

// indentSpace gives white space with the indent of its lines written in one way. Its first line has an
// indent only when it is at the start of one.
func indentSpace(space, indent string, atStart bool) string {
	out := rewrite{src: space}
	for {
		if atStart {
			size := blanksSize(space)
			out.put(inIndent(expandTabs(space[:size]), indent))
			space = space[size:]
		}
		atStart = true
		end := strings.IndexAny(space, lineEnds)
		if end < 0 {
			break
		}
		end += tokens.NewlineSize(space[end:])
		out.put(space[:end])
		space = space[end:]
	}
	out.put(space)
	return out.text()
}

// expandTabs writes spaces for each tab, together with those before it when these are too few to be an
// indent.
func expandTabs(blanks string) string {
	if strings.IndexByte(blanks, token.CharTab) < 0 {
		return blanks
	}
	var out strings.Builder
	for {
		spaces, rest, found := strings.Cut(blanks, tabIndent)
		if !found {
			out.WriteString(spaces)
			return out.String()
		}
		if len(spaces) >= tabSpaces {
			out.WriteString(spaces)
		}
		out.WriteString(spacedTab)
		blanks = rest
	}
}
