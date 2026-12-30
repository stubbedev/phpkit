package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type singleLineEmptyBody struct{ onAny }

func (r singleLineEmptyBody) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).In(tokens.Set(r.onAny)) {
			continue
		}
		open := f.NextOf(i, bodyOrEnd)
		if !f.At(open).Is(token.LeftBrace) || !f.At(f.NextNonSpace(open)).Is(token.RightBrace) {
			continue
		}
		f.EnsureSpaceAt(open+1, 0, token.TextNone)
		if !f.At(f.PrevNonSpace(open)).IsComment() {
			f.EnsureSpaceAt(open-1, 1, oneSpace)
		}
	}
}
