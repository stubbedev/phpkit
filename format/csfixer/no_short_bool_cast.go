package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noShortBoolCast struct{ onKind }

const textBoolCast = "(bool)"

func (noShortBoolCast) fix(f *file) {
	for i := f.Len() - 1; i > 1; i-- {
		if !f.At(i).Is(token.Bang) {
			continue
		}
		end := i
		i = max(f.Prev(i), 1)
		if i > 1 && f.At(i).Is(token.Bang) {
			f.castToBool(i, end)
		}
	}
}

// castToBool replaces the two ! at the places by a cast, which goes after the comments between them.
func (f *file) castToBool(start, end int) {
	for i := start; i <= end; i++ {
		t := f.At(i)
		if !t.IsComment() && (!t.IsWhitespace() || !f.At(i-1).IsComment()) {
			f.Clear(i)
		}
	}
	f.Insert(end+1, tokens.Token{Kind: token.BoolCast, Text: textBoolCast})
}
