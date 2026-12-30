package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noSpacesAfterFunctionName struct{ onAny }

var (
	statementLike = tokens.SetOf(token.Echo, token.Print, token.Include, token.IncludeOnce, token.Require, token.RequireOnce)
	functionLike  = statementLike.With(token.Array, token.Empty, token.Eval, token.Exit, token.Isset, token.List,
		token.Unset, token.Variable)
	calledBlocks = tokens.SetOf(token.RightParen, token.RightBracket, tokens.DynamicVarClose)
)

func (noSpacesAfterFunctionName) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).Is(token.LeftParen) && f.At(i-1).IsWhitespace() && f.isCall(i) {
			f.Clear(i - 1)
		}
	}
}

// isCall tells whether the parenthesis at a place has the arguments of a call, or of what looks like one.
func (f *file) isCall(open int) bool {
	name := f.PrevNonSpace(open)
	after := f.Next(f.BlockEnd(open))
	switch t := f.At(name); {
	case t.In(statementLike):
		return after == tokens.None || f.At(after).Is(token.Semicolon)
	case t.Is(token.Identifier):
		return !f.At(f.Prev(name)).Is(token.Function)
	default:
		return t.In(functionLike) || t.In(calledBlocks)
	}
}
