package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionPow = "pow"
	powCallSize = 7
)

type powToExponentiation struct{}

var (
	ellipsis       = tokens.SetOf(token.Ellipsis)
	tighterThanPow = tokens.ObjectOperators.Or(tokens.Comments).With(token.FloatLiteral, token.IntegerLiteral, token.Variable,
		token.Identifier, token.ConstantString, token.FloatCast, token.IntCast, token.Increment, token.Decrement,
		token.NamespaceSeparator, token.Whitespace, token.Invalid, token.DoubleColon, token.LineConst,
		tokens.NamespaceOperator)
)

func (powToExponentiation) candidate(l *tokens.List) bool {
	return l.Len() > powCallSize && l.Found(token.Identifier)
}

func (powToExponentiation) fix(f *file) {
	type call struct{ name, open int }
	var calls []call
	last := f.Len() - powCallSize + 1
	for i := 1; i < last; i++ {
		name, open, _, found := f.FindCall(functionPow, i, last)
		if !found {
			break
		}
		calls = append(calls, call{name, open})
		i = open
	}
	for _, c := range slices.Backward(calls) {
		end := f.BlockEnd(c.open)
		arguments := f.Arguments(c.open, end)
		spread := f.NextOf(c.open, ellipsis)
		if len(arguments) != 2 || spread != tokens.None && spread < end {
			continue
		}
		f.callToPow(c.name, c.open, end, arguments)
	}
}

func (f *file) callToPow(name, open, end int, arguments []tokens.Span) {
	f.Set(arguments[0].End+1, tokens.Of(token.Pow))
	f.Clear(end)
	if comma := f.Prev(end); f.At(comma).Is(token.Comma) {
		f.Clear(comma)
	}
	for _, a := range slices.Backward(arguments) {
		if f.isLooserThanPow(a) {
			f.Insert(a.End+1, tokens.Of(token.RightParen))
			f.Insert(a.Start, tokens.Of(token.LeftParen))
		}
	}
	f.Clear(open)
	f.ClearMerging(name)
	f.clearQualifier(name)
}

func (f *file) isLooserThanPow(argument tokens.Span) bool {
	for i := argument.Start; i <= argument.End; i++ {
		switch t := f.At(i); {
		case t.In(tighterThanPow):
		case t.OpensBlock():
			i = f.BlockEnd(i)
		case t.Is(token.Dollar) && f.At(f.Next(i)).Is(tokens.DynamicVarOpen):
			i = f.BlockEnd(f.Next(i))
		case t.Is(token.Plus) && f.Prev(i) < argument.Start:
		default:
			return true
		}
	}
	return false
}
