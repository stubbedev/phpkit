package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type trimArraySpaces struct{ onAny }

func (r trimArraySpaces) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).In(tokens.Set(r.onAny)) {
			f.trimArray(i)
		}
	}
}

func (f *file) trimArray(start int) {
	if f.At(start).Is(token.Array) {
		start = f.Next(start)
	}
	end := f.BlockEnd(start)
	first, last := f.NextNonSpace(start), f.PrevNonSpace(end)
	blankFirst := f.At(start + 1).IsWhitespaceOf(token.TextBlanks)
	blankLast := f.At(end - 1).IsWhitespaceOf(token.TextBlanks)
	if blankFirst && (!f.At(first).IsComment() || first == last ||
		f.At(first+1).IsWhitespaceOf(token.TextBlanks) ||
		strings.HasPrefix(f.At(first).Text, token.TextBlockCommentStart)) {
		f.Clear(start + 1)
	}
	if blankLast && !f.At(last).Is(token.Comma) {
		f.Clear(end - 1)
	}
}
