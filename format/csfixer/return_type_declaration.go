package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
)

type returnTypeDeclaration struct {
	onKind
	spaceBefore bool
}

func newReturnTypeDeclaration(o *options) fixer {
	before := o.choice(optionSpaceBefore, valueNone, valueNone, valueOne)
	return returnTypeDeclaration{onKind: onKind(tokens.TypeColon), spaceBefore: before == valueOne}
}

func (r returnTypeDeclaration) fix(f *file) {
	for i := 0; i < f.Len(); i++ {
		if !f.At(i).Is(tokens.TypeColon) {
			continue
		}
		switch spaced := f.At(i - 1).IsWhitespace(); {
		case spaced && f.At(f.PrevNonSpace(i-1)).IsComment():
		case spaced && r.spaceBefore:
			f.Set(i-1, tokens.Space(oneSpace))
		case spaced:
			f.Clear(i - 1)
		case r.spaceBefore:
			f.EnsureSpaceAt(i, 0, oneSpace)
			i++
		}
		i++
		f.EnsureSpaceAt(i, 0, oneSpace)
	}
}
