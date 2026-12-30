package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type functionDeclaration struct {
	onAny
	closeFunction, closeFn, trailingComma bool
}

func newFunctionDeclaration(o *options) fixer {
	return functionDeclaration{
		onAny:         onAny(tokens.Functions),
		closeFunction: o.choice(optionClosureFunctionSpacing, valueOne, valueOne, valueNone) == valueNone,
		closeFn:       o.choice(optionClosureFnSpacing, valueOne, valueOne, valueNone) == valueNone,
		trailingComma: o.flag(optionTrailingCommaSingleLine, false),
	}
}

var (
	parametersOrEnd = tokens.SetOf(token.LeftParen, token.Semicolon, token.CloseTag)
	bodyStarts      = tokens.SetOf(token.LeftBrace, token.DoubleArrow)
)

func (r functionDeclaration) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).In(tokens.Functions) {
			continue
		}
		if open := f.NextOf(i, parametersOrEnd); f.At(open).Is(token.LeftParen) {
			r.declaration(f, i, open)
		}
	}
}

func (r functionDeclaration) declaration(f *file, function, open int) {
	end := f.BlockEnd(open)
	r.dropTrailingComma(f, function, end)
	body := f.NextOf(end, bodyStarts.With(token.Semicolon))
	if before := f.At(body - 1); f.At(body).In(bodyStarts) &&
		(!before.IsWhitespace() || before.IsWhitespaceOf(token.TextBlanks)) {
		f.EnsureSpaceAt(body-1, 1, oneSpace)
	}
	if use := f.NextNonSpace(end); f.At(use).Is(tokens.UseLambda) {
		f.EnsureSpaceAt(use+1, 0, oneSpace)
		useOpen := f.NextOf(use, leftParen)
		useEnd := f.BlockEnd(useOpen)
		r.dropTrailingComma(f, function, useEnd)
		f.trimParentheses(useOpen, useEnd)
		f.EnsureSpaceAt(use-1, 1, oneSpace)
	}
	f.trimParentheses(open, end)
	lambda := f.IsLambda(function)
	if !lambda && f.At(open-1).IsWhitespace() && !f.At(f.PrevNonSpace(open-1)).IsComment() {
		f.Clear(open - 1)
	}
	closeUp := r.closeFunction
	if f.At(function).Is(token.Fn) {
		closeUp = r.closeFn
	}
	if !lambda || !closeUp {
		f.EnsureSpaceAt(function+1, 0, oneSpace)
	} else if f.At(function + 1).IsWhitespace() {
		f.Clear(function + 1)
	}
	if static := f.Prev(function); lambda && f.At(static).Is(token.Static) {
		f.EnsureSpaceAt(static+1, 0, oneSpace)
	}
}

func (r functionDeclaration) dropTrailingComma(f *file, function, end int) {
	if comma := f.Prev(end); !r.trailingComma && f.At(comma).Is(token.Comma) && !f.HasNewline(function, end) {
		f.ClearMerging(comma)
	}
}

// trimParentheses clears the blanks after an opening parenthesis and before its closing one.
func (f *file) trimParentheses(open, end int) {
	if last := f.PrevNonEmpty(end); f.At(last).IsWhitespaceOf(token.TextBlanks) {
		f.Clear(last)
	}
	if f.At(open + 1).IsWhitespaceOf(token.TextBlanks) {
		f.Clear(open + 1)
	}
}
