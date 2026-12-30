package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type nativeTypeDeclarationCasing struct{}

func (nativeTypeDeclarationCasing) candidate(l *tokens.List) bool {
	return l.FoundAny(tokens.Functions) || l.FoundAny(classMemberNames) && l.FoundAny(tokens.Classy)
}

var (
	classMemberNames = tokens.SetOf(token.Identifier, token.Const)
	notTypeBefore    = tokens.SetOf(token.Equals, token.Case, token.ObjectOperator, token.DoubleColon, token.NamespaceSeparator)
	notTypeAfter     = tokens.SetOf(token.Equals, token.NamespaceSeparator)
	beforeNativeType = tokens.SetOf(token.Const, tokens.NullableType, tokens.TypeAlternation, tokens.TypeColon)
	afterNativeType  = tokens.SetOf(token.Variable, tokens.TypeAlternation)
)

func (nativeTypeDeclarationCasing) fix(f *file) {
	for i := range f.Len() {
		text := f.At(i).Text
		if !token.IsBuiltinType(text, f.Version) && !token.IsClassFetchWord(text) {
			continue
		}
		lower := token.ToLowerASCII(text)
		if lower == text {
			continue
		}
		before, after := f.At(f.Prev(i)), f.At(f.Next(i))
		if before.In(notTypeBefore) || after.In(notTypeAfter) || !before.In(beforeNativeType) && !after.In(afterNativeType) {
			continue
		}
		f.SetText(i, lower)
	}
}
