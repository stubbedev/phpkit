package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type newWithParentheses struct {
	onKind
	named, anonymous bool
}

func newNewWithParentheses(o *options) fixer {
	return newWithParentheses{
		onKind:    onKind(token.New),
		named:     o.flag(optionNamedClass, true),
		anonymous: o.flag(optionAnonymousClass, true),
	}
}

var afterNewClass = tokens.Ampersands.With(token.Question, token.Semicolon, token.Comma, token.LeftParen,
	token.RightParen, token.LeftBracket, token.RightBracket, token.Colon, token.Dot, token.RightBrace, token.LessThan,
	token.GreaterThan, token.Plus, token.Minus, token.Asterisk, token.Slash, token.Percent, token.BitwiseXor,
	token.BitwiseOr, token.Class, token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.IsEqual, token.IsNotEqual,
	token.IsIdentical, token.IsNotIdentical, token.CloseTag, token.And, token.Or, token.Xor, token.BooleanAnd,
	token.BooleanOr, token.ShiftLeft, token.ShiftRight, token.InstanceOf, token.As, token.DoubleArrow, token.Pow,
	token.Spaceship, token.Coalesce, tokens.ArrayBracketOpen, tokens.ArrayBracketClose, tokens.NewOpen, tokens.NewClose)

func (r newWithParentheses) fix(f *file) {
	for i := f.Len() - 3; i > 0; i-- {
		if !f.At(i).Is(token.New) {
			continue
		}
		next, wanted := f.NextOf(i, afterNewClass), r.named
		if f.At(next).Is(token.Class) {
			next, wanted = f.Next(next), r.anonymous
		} else {
			for f.At(next).Is(token.LeftBracket) {
				next = f.Next(f.BlockEnd(next))
			}
		}
		if wanted {
			f.addParentheses(next)
		} else {
			f.removeParentheses(next)
		}
	}
}

func (f *file) addParentheses(i int) {
	if t := f.At(i); !t.Is(token.LeftParen) && !t.IsObjectOperator() {
		f.Insert(f.Prev(i)+1, tokens.Of(token.LeftParen), tokens.Of(token.RightParen))
	}
}

func (f *file) removeParentheses(open int) {
	end := f.Next(open)
	if !f.At(open).Is(token.LeftParen) || !f.At(end).Is(token.RightParen) || f.At(f.Next(end)).IsObjectOperator() {
		return
	}
	f.ClearMerging(end)
	f.ClearMerging(open)
}
