package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type lowercaseKeywords struct{ onAny }

var loweredKeywords = tokens.Keywords.Without(token.HaltCompiler)

func (lowercaseKeywords) fix(f *file) {
	for i := range f.Len() {
		if t := f.At(i); t.In(loweredKeywords) {
			f.SetText(i, token.ToLowerASCII(t.Text))
		}
	}
}
