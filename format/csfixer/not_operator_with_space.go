package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type notOperatorWithSpace struct{ onKind }

func (notOperatorWithSpace) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.Bang) {
			continue
		}
		if !f.At(i + 1).IsWhitespace() {
			f.Insert(i+1, tokens.Space(oneSpace))
		}
		if !f.At(i - 1).IsWhitespace() {
			f.Insert(i, tokens.Space(oneSpace))
		}
	}
}
