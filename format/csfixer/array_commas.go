package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var arrayStarts = tokens.SetOf(token.Array, tokens.ArrayBracketOpen)

// arrayCommas calls back for the commas between the items of an array, the last one first. An array in
// another is gone through with it, too.
func (f *file) arrayCommas(array int, visit func(comma int)) {
	open := array
	if f.At(array).Is(token.Array) {
		open = f.NextOf(array, leftParen)
	}
	for i := f.BlockEnd(open) - 1; i > open; i-- {
		i = f.skipInItem(i)
		if f.At(i).Is(token.Comma) {
			visit(i)
		}
	}
}

// skipInItem gives the place to go on from, backwards, when what is at a place has commas of its own.
func (f *file) skipInItem(i int) int {
	switch t := f.At(i); {
	case t.Is(token.RightBrace):
		return f.BlockStart(i)
	case t.Is(token.RightParen):
		if before := f.Prev(f.BlockStart(i)); !f.At(before).In(arrayStarts) {
			return before
		}
	case t.Is(token.Comma) && f.isInImplements(i):
		return i - 1
	}
	return i
}

var nameList = tokens.SetOf(token.Identifier, token.Comma)

func (f *file) isInImplements(comma int) bool {
	i := f.Prev(comma)
	for f.At(i).In(nameList) {
		i = f.Prev(i)
	}
	return f.At(i).Is(token.Implements)
}
