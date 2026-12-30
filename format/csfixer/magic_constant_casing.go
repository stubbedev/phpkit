package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type magicConstantCasing struct{ onAny }

var (
	upperConstants = tokens.MagicConstants.With(token.PropertyConst)
	casedConstants = upperConstants.With(tokens.ClassConstant)
)

func (magicConstantCasing) fix(f *file) {
	for i := range f.Len() {
		switch t := f.At(i); {
		case t.In(upperConstants):
			f.SetText(i, token.ToUpperASCII(t.Text))
		case t.Is(tokens.ClassConstant):
			f.SetText(i, token.TextClass)
		}
	}
}
