package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const yieldFromText = token.TextYield + oneSpace + token.TextFrom

type returnToYieldFrom struct{}

func (returnToYieldFrom) candidate(l *tokens.List) bool {
	return l.FoundAll(token.Function, token.Return) && l.FoundAny(arrayStarts)
}

func (returnToYieldFrom) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).Is(token.Return) && f.returnsIterableArray(i) {
			f.Set(i, tokens.Token{Kind: token.YieldFrom, Text: yieldFromText})
		}
	}
}

// arrayOpen gives the place of the bracket or parenthesis of the array that starts at a place.
func (f *file) arrayOpen(i int) int {
	if f.At(i).Is(token.Array) {
		return f.NextOf(i, leftParen)
	}
	return i
}

// returnsIterableArray tells whether the return at a place gives an array as the last thing that a
// function does which declares to return an iterable.
func (f *file) returnsIterableArray(i int) bool {
	array := f.Next(i)
	if !f.IsArray(array) {
		return false
	}
	end := f.Next(f.BlockEnd(f.arrayOpen(array)))
	for f.At(end).Is(token.Semicolon) {
		end = f.Next(end)
	}
	if !f.At(end).Is(token.RightBrace) {
		return false
	}
	returned := f.Prev(f.BlockStart(end))
	return f.At(returned).IsWord(token.Identifier, token.TextIterable) && f.At(f.Prev(returned)).Is(tokens.TypeColon)
}
