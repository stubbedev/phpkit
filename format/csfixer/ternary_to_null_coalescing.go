package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type ternaryToNullCoalescing struct{ onKind }

var (
	bindsTighter = tokens.Ampersands.Or(tokens.Casts).Without(token.VoidCast).With(token.BooleanAnd, token.BooleanOr,
		token.Coalesce, token.Decrement, token.Increment, token.IsEqual, token.IsGreaterOrEqual, token.IsIdentical,
		token.IsNotEqual, token.IsNotIdentical, token.IsSmallerOrEqual, token.Pow, token.ShiftLeft, token.Spaceship,
		token.ShiftRight, token.Bang, token.Percent, token.Asterisk, token.Plus, token.Minus, token.Slash, token.Colon,
		token.BitwiseXor, token.BitwiseOr, token.Tilde, token.Dot)
	hasEffects = incrementOperators.With(token.Yield, token.YieldFrom, token.LeftParen)
	colon      = tokens.SetOf(token.Colon)
)

func (ternaryToNullCoalescing) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if f.At(i).Is(token.Isset) && !f.At(f.Prev(i)).In(bindsTighter) {
			f.issetToCoalesce(i)
		}
	}
}

func (f *file) issetToCoalesce(isset int) {
	open := f.NextOf(isset, leftParen)
	end := f.BlockEnd(open)
	question := f.Next(end)
	if !f.At(question).Is(token.Question) {
		return
	}
	for i := f.Next(open); i < end; i = f.Next(i) {
		if f.At(i).In(hasEffects) {
			return
		}
	}
	tested := f.codeBetween(open, end)
	otherwise := f.mustNextOf(question, colon)
	if tested == token.TextVariablePrefix+token.TextThis || tested != f.codeBetween(question, otherwise) {
		return
	}
	value := f.Next(question)
	comments := f.commentsBetween(isset, value)
	f.Set(otherwise, tokens.Of(token.Coalesce))
	f.Override(isset, value-1, comments)
}

// codeBetween gives the text between two places without white space and comments.
func (f *file) codeBetween(start, end int) string {
	var code strings.Builder
	for i := f.Next(start); i != tokens.None && i < end; i = f.Next(i) {
		code.WriteString(f.At(i).Text)
	}
	return code.String()
}

// commentsBetween gives the comments between two places, each with the white space after it.
func (f *file) commentsBetween(start, end int) []tokens.Token {
	var all []tokens.Token
	for i := start; i < end; i++ {
		if t := f.At(i); t.IsComment() || t.IsWhitespace() && f.At(i-1).IsComment() {
			all = append(all, t)
		}
	}
	return all
}
