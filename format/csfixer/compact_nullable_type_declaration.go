package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type compactNullableTypeDeclaration struct{ onKind }

var hintNames = tokens.SetOf(tokens.ArrayTypeHint, token.Callable, token.NamespaceSeparator, token.Static, token.Identifier)

func (compactNullableTypeDeclaration) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if f.At(i).Is(tokens.NullableType) && f.At(i+1).IsWhitespace() && f.At(i+2).In(hintNames) {
			f.RemoveSpaceAfter(i, tokens.Blanks)
		}
	}
}
