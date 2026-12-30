package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type simplifiedIfReturn struct{ onAll }

var ifKinds = tokens.SetOf(token.If, token.ElseIf)

func (simplifiedIfReturn) fix(f *file) {
	var returns []tokens.Slice
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).In(ifKinds) || f.At(f.Prev(i)).Is(token.RightParen) {
			continue
		}
		body := f.Next(f.BlockEnd(f.NextOf(i, leftParen)))
		both, negated := f.opposedReturns(body)
		if both == nil {
			continue
		}
		branch := i
		if f.At(i).Is(token.If) {
			branch = f.Prev(i)
		}
		if f.At(branch).In(elseKinds) && !f.isSuperfluousElse(branch) {
			continue
		}
		last := len(both) - 1
		for _, at := range slices.Backward(both[:last]) {
			f.ClearMerging(at)
		}
		f.RemoveSpaceBefore(both[last], tokens.Blanks)
		result := []tokens.Token{tokens.Of(token.Return), tokens.Space(oneSpace), boolCast}
		if negated {
			result[2] = tokens.Of(token.Bang)
		}
		returns = append(returns, tokens.Slice{Index: i, Tokens: result})
		f.Clear(i)
	}
	f.InsertAll(returns)
}

// opposedReturns gives the places of the tokens of a statement that returns true or false, with the braces
// around it, and of the next one, when that returns the other. It tells whether the first returns false.
func (f *file) opposedReturns(i int) (places []int, negated bool) {
	if f.At(i).Is(token.LeftBrace) {
		places = append(places, i)
		i = f.Next(i)
	}
	first, second := token.TextTrue, token.TextFalse
	if f.At(f.Next(i)) == tokens.Name(token.TextFalse) {
		first, second, negated = second, first, true
	}
	places, ok := f.appendReturn(places, i, first)
	if !ok {
		return nil, false
	}
	i = f.Next(places[len(places)-1])
	if f.At(i).Is(token.RightBrace) {
		places = append(places, i)
		i = f.Next(i)
	}
	places, ok = f.appendReturn(places, i, second)
	if !ok {
		return nil, false
	}
	return places, negated
}

// appendReturn adds the places of the tokens of a statement that returns a constant, or gives false when
// there is another one.
func (f *file) appendReturn(places []int, i int, constant string) ([]int, bool) {
	value := f.Next(i)
	end := f.Next(value)
	ok := f.At(i).Is(token.Return) && f.At(value) == tokens.Name(constant) && f.At(end).Is(token.Semicolon)
	return append(places, i, value, end), ok
}
