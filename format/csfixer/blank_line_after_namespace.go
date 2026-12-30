package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type blankLineAfterNamespace struct{ onKind }

func (blankLineAfterNamespace) fix(f *file) {
	last := f.Len() - 1
	for i := last; i >= 0; i-- {
		if !f.At(i).Is(token.Namespace) {
			continue
		}
		end := f.NextOf(i, statementEdges)
		if !f.At(end).Is(token.Semicolon) {
			continue
		}
		end = f.lineRest(end)
		if space := f.NextNonEmpty(end); f.At(space).Is(token.Whitespace) {
			f.Set(space, f.blankLine(f.At(space).Text, space == last))
		} else {
			f.Insert(end+1, f.blankLine(token.TextNone, end == last))
		}
	}
}

// lineRest gives the place of the last comment that is on the line of the token at a place, or that one.
func (f *file) lineRest(i int) int {
	for next := f.NextNonEmpty(i); next != tokens.None; next = f.NextNonEmpty(i) {
		switch t := f.At(next); {
		case t.IsComment():
		case !t.IsWhitespace(), tokens.Newlines(t.Text) > 0, !f.At(f.NextNonEmpty(next)).IsComment():
			return i
		}
		i = next
	}
	return i
}

func (f *file) blankLine(was string, atEnd bool) tokens.Token {
	lines := f.Newline
	if !atEnd {
		lines += f.Newline
	}
	if line := strings.LastIndexAny(was, lineEnds); line >= 0 {
		if indent := was[line+1:]; strings.Trim(indent, oneSpace) == token.TextNone {
			lines += indent
		}
	}
	return tokens.Space(lines)
}
