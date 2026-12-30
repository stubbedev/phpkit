package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type lowercaseCast struct{ onAny }

func (lowercaseCast) fix(f *file) {
	for i := range f.Len() {
		if t := f.At(i); t.In(tokens.Casts) {
			f.SetText(i, token.ToLowerASCII(t.Text))
		}
	}
}
