package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type strictComparison struct{ onAny }

var looseComparisons = tokens.SetOf(token.IsEqual, token.IsNotEqual)

func (strictComparison) fix(f *file) {
	for i := range f.Len() {
		switch f.At(i).Kind {
		case token.IsEqual:
			f.Set(i, tokens.Of(token.IsIdentical))
		case token.IsNotEqual:
			f.Set(i, tokens.Of(token.IsNotIdentical))
		}
	}
}
