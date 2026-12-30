package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type newExpressionParentheses struct {
	onKind
	wrap bool
}

func newNewExpressionParentheses(o *options) fixer {
	return newExpressionParentheses{onKind(token.New), o.flag(optionUseParentheses, false)}
}

var instantiated = memberOperators.With(token.Identifier, token.NamespaceSeparator, tokens.NamespaceOperator, token.Variable,
	token.Dollar, tokens.DynamicVarOpen, token.LeftBracket)

func (r newExpressionParentheses) fix(f *file) {
	if f.Version < token.PHP84 {
		return
	}
	for i := f.Len() - 3; i > 0; i-- {
		if !f.At(i).Is(token.New) {
			continue
		}
		end := f.instantiationEnd(f.Next(i))
		switch {
		case end == tokens.None:
		case r.wrap:
			f.wrapNew(i, end)
		default:
			f.unwrapNew(i, end)
		}
	}
}

// instantiationEnd gives the place where a new expression ends of which the class is at a place, or None
// when it has no arguments.
func (f *file) instantiationEnd(class int) int {
	if f.At(class).Is(token.Class) {
		if next := f.Next(class); f.At(next).Is(token.LeftParen) {
			class = f.BlockEnd(next)
		}
		return f.BlockEnd(f.NextOf(class, leftBrace))
	}
	open := class
	switch t := f.At(class); {
	case t.Is(token.LeftParen):
		open = f.Next(f.BlockEnd(class))
	case !t.In(instantiated):
		return tokens.None
	}
	for f.At(open).In(instantiated) {
		if f.At(open).OpensBlock() {
			open = f.BlockEnd(open)
		}
		open = f.Next(open)
	}
	if !f.At(open).Is(token.LeftParen) {
		return tokens.None
	}
	return f.BlockEnd(open)
}

func (f *file) wrapNew(start, end int) {
	if !f.At(f.Next(end)).In(memberOperators) {
		return
	}
	f.Insert(end+1, tokens.Of(token.RightParen).WithKind(tokens.NewClose))
	f.Insert(start, tokens.Of(token.LeftParen).WithKind(tokens.NewOpen))
}

func (f *file) unwrapNew(start, end int) {
	open, closing := f.Prev(start), f.Next(end)
	if !f.At(open).Is(tokens.NewOpen) || !f.At(closing).Is(tokens.NewClose) || !f.At(f.Next(closing)).In(memberOperators) {
		return
	}
	f.ClearMerging(open)
	f.ClearMerging(closing)
}
