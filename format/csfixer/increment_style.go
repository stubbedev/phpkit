package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type (
	preIncrement  struct{ onAny }
	postIncrement struct{ onAny }
)

func newIncrementStyle(o *options) fixer {
	if o.choice(optionStyle, valuePre, valuePost) == valuePre {
		return preIncrement{onAny(stepOperators)}
	}
	return postIncrement{onAny(stepOperators)}
}

var (
	afterStepStatement  = tokens.SetOf(token.Semicolon, token.RightParen)
	beforeStepStatement = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.OpenTag, token.RightParen)
	incrementedParts    = tokens.SetOf(token.Dollar, token.LeftParen, token.LeftBracket, tokens.DynamicPropOpen,
		tokens.DynamicVarOpen, token.NamespaceSeparator, token.Static, token.Identifier, token.Variable)
)

func (preIncrement) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.IsUnaryAfter(i) || !f.At(f.Next(i)).In(afterStepStatement) {
			continue
		}
		start := f.incrementedStart(i)
		if start != tokens.None && f.At(f.Prev(start)).In(beforeStepStatement) {
			f.moveToken(i, start)
		}
	}
}

func (postIncrement) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).In(stepOperators) || !f.IsUnaryBefore(i) || !f.At(f.Prev(i)).In(beforeStepStatement) {
			continue
		}
		end := f.incrementedEnd(i)
		if f.At(f.Next(end)).In(afterStepStatement) {
			f.moveToken(i, f.NextNonSpace(end))
		}
	}
}

// moveToken takes a token from its place and puts it in before another place.
func (f *file) moveToken(from, to int) {
	t := f.At(from)
	f.Clear(from)
	f.Insert(to, t)
}

// incrementedEnd gives the place where the variable ends that the operator at a place changes.
func (f *file) incrementedEnd(i int) int {
	for {
		next := f.Next(i)
		for f.At(next).In(incrementedParts) {
			if f.At(next).OpensBlock() {
				next = f.BlockEnd(next)
			}
			i = next
			next = f.Next(next)
		}
		switch t := f.At(next); {
		case t.IsObjectOperator():
			i = next
		case t.Is(token.DoubleColon):
			i = f.Next(next)
		default:
			return i
		}
	}
}
