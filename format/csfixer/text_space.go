package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// lineEnd tells whether a line ends before what is left of a text.
type lineEnd func(rest string) bool

func atTextEnd(rest string) bool {
	return rest == token.TextNone
}

// atLastLine is true at the end of a text and before a last \n.
func atLastLine(rest string) bool {
	return rest == token.TextNone || rest == token.TextNewline
}

// blanksSize gives how long the blanks are that a text starts with.
func blanksSize(text string) int {
	return len(text) - len(strings.TrimLeft(text, token.TextBlanks))
}

// newlinesSize gives how long the ends of lines are that a text starts with.
func newlinesSize(text string) int {
	return len(text) - len(strings.TrimLeft(text, lineEnds))
}

// setLastIndent gives white space with the indent of its last line replaced.
func setLastIndent(space, indent string) string {
	out := rewrite{src: space}
	for space != token.TextNone {
		before := strings.IndexAny(space, lineEnds)
		if before < 0 {
			break
		}
		start := before + newlinesSize(space[before:])
		end := start + blanksSize(space[start:])
		out.put(space[:start])
		if atLastLine(space[end:]) {
			out.put(indent)
			start = end
		}
		space = space[start:]
	}
	out.put(space)
	return out.text()
}

// swapLastIndent replaces what the indent of the last line starts with, where that line has it.
func swapLastIndent(space, old, indent string, ends lineEnd) string {
	out := rewrite{src: space}
	for space != token.TextNone {
		before := strings.IndexAny(space, lineEnds)
		if before < 0 {
			break
		}
		start := before + tokens.NewlineSize(space[before:])
		out.put(space[:start])
		space = space[start:]
		if rest, ok := strings.CutPrefix(space, old); ok && ends(rest[blanksSize(rest):]) {
			out.put(indent)
			space = rest
		}
	}
	out.put(space)
	return out.text()
}

// swapLineIndents replaces what the lines of a comment after its first start with, where they have it
// and are not blank.
func swapLineIndents(text, old, indent string) string {
	if old == indent {
		return text
	}
	out := rewrite{src: text}
	for {
		before := strings.IndexAny(text, lineEnds)
		if before < 0 {
			break
		}
		start := before + tokens.NewlineSize(text[before:])
		out.put(text[:start])
		text = text[start:]
		rest, ok := strings.CutPrefix(text, old)
		if !ok {
			continue
		}
		if code := rest[blanksSize(rest):]; code == token.TextNone || strings.IndexByte(lineEnds, code[0]) >= 0 {
			continue
		}
		end := strings.IndexByte(rest, token.CharNewline)
		if end < 0 {
			end = len(rest)
		}
		out.put(indent)
		out.put(rest[:end])
		text = rest[end:]
	}
	out.put(text)
	return out.text()
}

// onlyPHP is what the rules embed that are about files with PHP alone.
type onlyPHP struct{}

func (onlyPHP) candidate(l *tokens.List) bool {
	return l.IsOnlyPHP() && !l.Found(token.OpenTagWithEcho)
}

// openTag gives the place of the first tag of a file with PHP alone.
func (f *file) openTag() int {
	if f.At(0).Is(token.InlineHTML) {
		return 1
	}
	return 0
}

// hasLines tells whether the code of the file goes over more than one line.
func (f *file) hasLines() bool {
	for i := range f.Len() {
		if t := f.At(i); (t.IsWhitespace() || t.Is(token.OpenTag)) && t.HasNewline() {
			return true
		}
	}
	return false
}

// breakAfterOpenTag ends the line of a tag that has code after it.
func (f *file) breakAfterOpenTag(tag int) {
	if t := f.At(tag); !t.HasNewline() {
		f.SetText(tag, strings.TrimRight(t.Text, tokens.Blanks)+f.Newline)
	}
}
