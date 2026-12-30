package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type combineConsecutiveIssets struct{ onAll }

var (
	shortCircuits = tokens.SetOf(token.BooleanAnd, token.BooleanOr)
	beforeIssets  = shortCircuits.With(token.LeftParen, token.LeftBrace, token.Semicolon, token.Equals, token.OpenTag)
	afterIssets   = shortCircuits.With(token.RightParen, token.RightBrace, token.Semicolon, token.CloseTag)
)

func (combineConsecutiveIssets) fix(f *file) {
	for i := 1; i < f.Len(); i++ {
		if f.At(i).Is(token.Isset) && f.At(f.Prev(i)).In(beforeIssets) {
			i = f.combineIssets(i)
		}
	}
}

// combineIssets puts what the calls of isset() have that follow the one at a place into that, and gives the
// place where to go on from.
func (f *file) combineIssets(first int) int {
	call := f.issetTokens(first)
	end := call[len(call)-1]
	to := call[len(call)-2] + 1
	for {
		and := f.Next(end)
		if !f.At(and).Is(token.BooleanAnd) {
			return first
		}
		isset := f.Next(and)
		if !f.At(isset).Is(token.Isset) {
			return isset
		}
		call = f.issetTokens(isset)
		after := f.Next(call[len(call)-1])
		if !f.At(after).In(afterIssets) {
			return after
		}
		moved := []tokens.Token{tokens.Of(token.Comma), tokens.Space(oneSpace)}
		for _, i := range call[1 : len(call)-1] {
			moved = append(moved, f.At(i))
		}
		for _, i := range append(call, isset, and) {
			f.ClearMerging(i)
		}
		f.Insert(to, moved...)
		end += len(moved)
		to += len(moved)
	}
}

// issetTokens gives the places of what isset() has at a place, with its parentheses and without comments.
func (f *file) issetTokens(isset int) []int {
	open := f.Next(isset)
	end := f.BlockEnd(open)
	var all []int
	for i := open; i != tokens.None && i <= end; i = f.Next(i) {
		all = append(all, i)
	}
	return all
}
