package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type operatorLinebreak struct {
	onAny
	atEnd bool
}

func newOperatorLinebreak(o *options) fixer {
	operators := booleanOperators
	if !o.flag(optionOnlyBooleans, false) {
		operators = operators.Or(lineBreakingOperators)
	}
	return operatorLinebreak{onAny(operators), o.choice(optionPosition, valueBeginning, valueEnd) == valueEnd}
}

var (
	booleanOperators      = tokens.SetOf(token.BooleanAnd, token.BooleanOr, token.And, token.Or, token.Xor)
	lineBreakingOperators = tokens.Ampersands.Or(tokens.ObjectOperators).With(token.Percent, token.Asterisk, token.Plus,
		token.Minus, token.Dot, token.Slash, token.Colon, token.LessThan, token.Equals, token.GreaterThan,
		token.Question, token.BitwiseXor, token.BitwiseOr, token.AndEqual, token.ConcatEqual, token.DivEqual,
		token.DoubleArrow, token.IsEqual, token.IsGreaterOrEqual, token.IsIdentical, token.IsNotEqual,
		token.IsNotIdentical, token.IsSmallerOrEqual, token.MinusEqual, token.ModEqual, token.MulEqual, token.OrEqual,
		token.DoubleColon, token.PlusEqual, token.Pow, token.PowEqual, token.ShiftLeft, token.ShiftLeftEqual,
		token.ShiftRight, token.ShiftRightEqual, token.XorEqual, token.Coalesce, token.Spaceship, token.Pipe)
)

func (r operatorLinebreak) fix(f *file) {
	switchColons := f.SwitchColons()
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).In(tokens.Set(r.onAny)) || f.isOtherColon(i, switchColons) || f.IsReference(i) {
			continue
		}
		operator := tokens.Span{Start: i, End: i}
		if before := f.Prev(i); f.At(i).Is(token.Colon) && f.At(before).Is(token.Question) {
			operator.Start = before
		}
		i = operator.Start
		if r.atEnd {
			f.moveToLineEnd(operator)
		} else {
			f.moveToLineStart(operator)
		}
	}
}

func (f *file) moveToLineStart(operator tokens.Span) {
	next := f.Next(operator.End)
	if !f.HasNewline(operator.End, next-1) || !f.breaksBetween(operator.End, next) {
		return
	}
	spaced := f.At(f.PrevNonEmpty(operator.Start)).IsWhitespace()
	moved := f.takeOperator(operator, -1)
	if spaced {
		moved = append(moved, tokens.Space(oneSpace))
	}
	f.Insert(next, moved...)
}

func (f *file) moveToLineEnd(operator tokens.Span) {
	prev := f.Prev(operator.Start)
	if !f.HasNewline(prev+1, operator.Start) || !f.breaksBetween(prev, operator.End) {
		return
	}
	spaced := f.At(f.NextNonEmpty(operator.End)).IsWhitespace()
	moved := f.takeOperator(operator, 1)
	if spaced {
		moved = slices.Insert(moved, 0, tokens.Space(oneSpace))
	}
	f.Insert(prev+1, moved...)
}

// breaksBetween tells whether there is white space with the end of a line between two places.
func (f *file) breaksBetween(after, before int) bool {
	for i := after + 1; i < before; i++ {
		if t := f.At(i); t.IsWhitespace() && tokens.Newlines(t.Text) > 0 {
			return true
		}
	}
	return false
}

// takeOperator clears an operator, with the white space on one side of each of its tokens.
func (f *file) takeOperator(operator tokens.Span, side int) []tokens.Token {
	taken := make([]tokens.Token, 0, 3)
	for i := operator.Start; i != tokens.None && i <= operator.End; i = f.Next(i) {
		taken = append(taken, f.At(i))
		if f.At(i + side).IsWhitespace() {
			f.Clear(i + side)
		}
		f.Clear(i)
	}
	return taken
}
