package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUselessSprintf struct{ onKind }

func (noUselessSprintf) fix(f *file) {
	f.unwrapOnlyArguments(token.TextSprintf)
}

// unwrapOnlyArguments puts the argument of each call of a function that has only one in the place of
// the call, and gives where the names were, from the last to the first.
func (f *file) unwrapOnlyArguments(function string) []int {
	var calls []int
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).IsWord(token.Identifier, function) || !f.IsGlobalCall(i) {
			continue
		}
		open := f.Next(i)
		end := f.BlockEnd(open)
		if f.At(f.Next(open)).Is(token.Ellipsis) || len(f.Arguments(open, end)) != 1 {
			continue
		}
		f.ClearMerging(end)
		if comma := f.Prev(end); f.At(comma).Is(token.Comma) {
			f.ClearMerging(comma)
		}
		f.ClearMerging(open)
		f.ClearMerging(i)
		f.clearSeparatorBefore(i)
		calls = append(calls, i)
	}
	return calls
}

// clearSeparatorBefore takes out the \ that a name at a place starts with.
func (f *file) clearSeparatorBefore(i int) {
	if separator := f.Prev(i); f.At(separator).Is(token.NamespaceSeparator) {
		f.ClearMerging(separator)
	}
}

// tokensAt gives the same tokens to put in at several places.
func tokensAt(places []int, put ...tokens.Token) []tokens.Slice {
	all := make([]tokens.Slice, len(places))
	for i, at := range places {
		all[i] = tokens.Slice{Index: at, Tokens: put}
	}
	return all
}
