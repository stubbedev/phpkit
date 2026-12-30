package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type ternaryToElvisOperator struct{ onKind }

var (
	beforeTernary = tokens.Assignments.Without(token.CoalesceEqual).With(token.OpenTag, token.OpenTagWithEcho,
		token.LeftParen, token.Comma, token.Semicolon, token.LeftBracket, token.LeftBrace, token.RightBrace)
	incrementOperators = tokens.SetOf(token.Increment, token.Decrement)
)

func (ternaryToElvisOperator) fix(f *file) {
	for i := f.Len() - 5; i > 1; i-- {
		if !f.At(i).Is(token.Question) || f.At(f.Next(i)).Is(token.Colon) {
			continue
		}
		condition, ok := f.ternaryCondition(i)
		if !ok {
			continue
		}
		if value := f.ternaryValue(i); f.SameCode(condition, value) {
			f.clearCode(value)
		}
	}
}

// ternaryCondition gives what is before the ? at a place, unless that is nothing or changes a variable.
func (f *file) ternaryCondition(question int) (tokens.Span, bool) {
	i := f.Prev(question)
	condition := tokens.Span{Start: tokens.None, End: i}
	for i != tokens.None && !f.At(i).In(beforeTernary) {
		start := i
		if f.At(i).ClosesBlock() {
			start = f.BlockStart(i)
		}
		if f.At(i).In(incrementOperators) || f.PrevOf(i, incrementOperators) > start {
			return condition, false
		}
		condition.Start = start
		i = f.Prev(start)
	}
	return condition, condition.Start != tokens.None
}

func (f *file) ternaryValue(question int) tokens.Span {
	i := f.Next(question)
	value := tokens.Span{Start: i}
	for ; !f.At(i).Is(token.Colon); i = f.Next(i) {
		if f.At(i).OpensBlock() {
			i = f.BlockEnd(i)
		}
		value.End = i
	}
	return value
}
