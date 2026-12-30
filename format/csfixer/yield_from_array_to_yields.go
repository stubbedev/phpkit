package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var statementStarts = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.OpenTag)

type yieldFromArrayToYields struct{ onKind }

func (yieldFromArrayToYields) fix(f *file) {
	var yields []tokens.Slice
	for i := 1; i < f.Len(); i++ {
		if !f.At(i).Is(token.YieldFrom) || !f.At(f.Prev(i)).In(statementStarts) {
			continue
		}
		array := f.Next(i)
		if !f.IsArray(array) {
			continue
		}
		open := f.arrayOpen(array)
		end := f.BlockEnd(open)
		if inner := f.NextOf(open, tokens.SetOf(token.YieldFrom)); f.Next(open) == end || inner != tokens.None && inner < end {
			continue
		}
		f.ClearMerging(i)
		if array != open {
			f.ClearMerging(array)
		}
		f.ClearMerging(open)
		f.ClearMerging(end)
		yields = f.yieldItems(yields, f.Next(open), end)
	}
	f.InsertAll(yields)
}

// yieldItems ends each item of an array between two places with a semicolon, and adds a yield to put in
// before it.
func (f *file) yieldItems(yields []tokens.Slice, item, end int) []tokens.Slice {
	yields = append(yields, yieldBefore(item))
	last := f.Prev(end)
	trailing := false
	for i := item; i <= last; i++ {
		if f.At(i).OpensBlock() {
			i = f.BlockEnd(i)
			continue
		}
		if !f.At(i).Is(token.Comma) {
			continue
		}
		f.Set(i, tokens.Of(token.Semicolon))
		if next := f.Next(i); next < end {
			yields = append(yields, yieldBefore(next))
		} else {
			trailing = true
		}
	}
	if trailing {
		f.ClearMerging(f.Next(end))
	}
	return yields
}

func yieldBefore(i int) tokens.Slice {
	return tokens.Slice{Index: i, Tokens: []tokens.Token{tokens.Of(token.Yield), tokens.Space(oneSpace)}}
}
