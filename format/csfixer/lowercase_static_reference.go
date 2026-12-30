package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type lowercaseStaticReference struct{ onAny }

var (
	staticReferences     = tokens.SetOf(token.Static, token.Identifier)
	afterStaticReference = tokens.SetOf(token.Variable, tokens.TypeAlternation, token.LeftParen, token.RightParen,
		token.LeftBrace, token.Semicolon)
	beforeStaticReference = tokens.SetOf(token.New, token.Private, token.Protected, token.Public, tokens.NullableType,
		tokens.TypeColon, tokens.TypeAlternation, token.LeftParen, token.LeftBrace)
)

func (lowercaseStaticReference) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.In(staticReferences) || !token.IsClassFetchWord(t.Text) {
			continue
		}
		if lower := token.ToLowerASCII(t.Text); lower != t.Text && f.isStaticReference(i) {
			f.SetText(i, lower)
		}
	}
}

func (f *file) isStaticReference(i int) bool {
	before, after := f.At(f.Prev(i)), f.At(f.Next(i))
	switch {
	case after.Is(token.DoubleColon):
		return true
	case !after.In(afterStaticReference):
		return false
	case before.Is(token.InstanceOf):
		return true
	case before.Is(token.Case):
		return !after.Is(token.Semicolon)
	case !before.In(beforeStaticReference),
		before.Is(token.LeftParen) && after.Is(token.RightParen),
		f.At(i).Is(token.Static) && after.Is(token.Variable):
		return false
	}
	return true
}
