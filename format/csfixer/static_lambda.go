package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const leastTokensOfLambda = 4

type staticLambda struct{ onAny }

var calleeEnds = tokens.SetOf(token.RightParen, token.RightBracket, token.Identifier, token.Variable)

func (staticLambda) fix(f *file) {
	for i := f.Len() - leastTokensOfLambda; i > 0; i-- {
		if !f.At(i).In(tokens.Functions) || !f.IsLambda(i) || f.At(f.Prev(i)).Is(token.Static) {
			continue
		}
		body := f.lambdaBody(i)
		if f.mayUseThis(body.Start, body.End) || f.isBound(i, body.End) {
			continue
		}
		f.Insert(i, tokens.Of(token.Static), tokens.Space(oneSpace))
		i -= leastTokensOfLambda
	}
}

func (f *file) lambdaBody(i int) tokens.Span {
	parametersEnd := f.BlockEnd(f.NextOf(i, leftParen))
	if f.At(i).Is(token.Fn) {
		return tokens.Span{Start: f.NextOf(parametersEnd, tokens.SetOf(token.DoubleArrow)), End: f.ArrowFunctionEnd(i)}
	}
	open := f.NextOf(parametersEnd, leftBrace)
	return tokens.Span{Start: open, End: f.BlockEnd(open)}
}

// isBound tells whether a function in parentheses is given another $this at once.
func (f *file) isBound(lambda, end int) bool {
	closing := f.Next(end)
	if !f.At(closing).Is(token.RightParen) {
		return false
	}
	open := f.BlockStart(closing)
	if f.Next(open) != lambda || f.At(f.Prev(open)).In(calleeEnds) {
		return false
	}
	operator := f.Next(closing)
	method := f.At(f.Next(operator))
	return f.At(operator).IsObjectOperator() &&
		(method.IsWord(token.Identifier, token.TextBindTo) || method.IsWord(token.Identifier, token.TextCallClosure))
}

// mayUseThis tells whether the code from one place up to and with another could reach $this.
func (f *file) mayUseThis(start, end int) bool {
	for i := start; i <= end; i++ {
		switch t := f.At(i); {
		case t.IsWord(token.Variable, token.TextVariablePrefix+token.TextThis),
			t.In(anyVariable),
			t.Is(token.Dollar) && f.At(f.Next(i)).Is(token.Variable),
			t.IsWord(token.Identifier, token.TextParent):
			return true
		case t.IsClassy():
			open := f.NextOf(i, leftBrace)
			if f.mayUseThis(f.Next(i), open) {
				return true
			}
			i = f.BlockEnd(open)
		}
	}
	return false
}
