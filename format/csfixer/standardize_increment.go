package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const textOne = "1"

type standardizeIncrement struct{ onAny }

var (
	addingAssignments   = tokens.SetOf(token.PlusEqual, token.MinusEqual)
	incrementEnds       = tokens.SetOf(token.Semicolon, token.RightParen, token.RightBracket, token.Comma, token.Colon, tokens.DynamicPropClose, tokens.DynamicVarClose, token.CloseTag)
	incrementedStarts   = tokens.SetOf(token.Dollar, token.Variable)
	incrementedScopes   = tokens.SetOf(token.Static, token.Identifier)
	incrementedScopeRun = incrementedScopes.With(token.NamespaceSeparator)
	incrementedPath     = incrementedScopeRun.Or(tokens.ObjectOperators).Or(tokens.BlockStarts).With(token.DoubleColon)
)

func (standardizeIncrement) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).In(incrementEnds) {
			continue
		}
		number := f.Prev(i)
		if t := f.At(number); !t.Is(token.IntegerLiteral) || t.Text != textOne {
			continue
		}
		operator := f.Prev(number)
		if !f.At(operator).In(addingAssignments) {
			continue
		}
		start := f.incrementedStart(operator)
		if start == tokens.None {
			continue
		}
		step := token.Increment
		if f.At(operator).Is(token.MinusEqual) {
			step = token.Decrement
		}
		for at := f.Prev(operator) + 1; at <= number; at++ {
			if t := f.At(at); !t.IsComment() && !t.IsWhitespaceOf(lineBreakChars) {
				f.Clear(at)
			}
		}
		f.Insert(start, tokens.Of(step))
	}
}

// incrementedStart gives the place where the variable starts that the operator at a place changes, or
// None when what is changed starts with no variable. There the tool goes on to one of an earlier
// statement, which changes what the code does.
func (f *file) incrementedStart(i int) int {
	for {
		i = f.Prev(i)
		if i == tokens.None {
			return i
		}
		if f.At(i).ClosesBlock() {
			i = f.BlockStart(i)
		}
		if t := f.At(i); !t.In(incrementedStarts) {
			if t.In(incrementedPath) {
				continue
			}
			return tokens.None
		}
		before := f.Prev(i)
		switch t := f.At(before); {
		case t.Is(token.Dollar):
		case t.IsObjectOperator():
			i = before
		case t.Is(token.DoubleColon):
			if f.At(f.Prev(before)).In(incrementedScopes) {
				return f.Next(f.PrevNotOf(before, incrementedScopeRun))
			}
			i = before
		default:
			return i
		}
	}
}
