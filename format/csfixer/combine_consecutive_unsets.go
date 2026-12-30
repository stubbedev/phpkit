package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type combineConsecutiveUnsets struct{ onKind }

func (combineConsecutiveUnsets) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.Unset) {
			continue
		}
		before, end := f.unsetBefore(i)
		if end != tokens.None {
			f.moveUnset(i, end)
			before++
		}
		if before != tokens.None {
			i = before
		}
	}
}

// unsetBefore gives the places of the unset() that ends right before the one at a place and of its closing
// parenthesis. Without one the second is None, and the first is where there is something else.
func (f *file) unsetBefore(i int) (unset, end int) {
	at := f.Prev(i)
	for _, kind := range [...]token.Kind{token.Semicolon, token.RightParen} {
		if !f.At(at).Is(kind) {
			return at, tokens.None
		}
		end, at = at, f.Prev(at)
	}
	unset = f.Prev(f.BlockStart(end))
	if !f.At(unset).Is(token.Unset) {
		return unset, tokens.None
	}
	return unset, end
}

// moveUnset puts what an unset() has at the end of another one, whose closing parenthesis is at a place.
func (f *file) moveUnset(unset, to int) {
	open := f.NextOf(unset, leftParen)
	end := f.BlockEnd(open)
	moved := f.Copy(open+1, end-1)
	f.ClearRange(open+1, end-1)
	f.Insert(to, moved...)
	added := len(moved)
	if !f.At(to).IsWhitespace() {
		f.Insert(to, tokens.Space(oneSpace))
		added++
	}
	if last := f.Prev(to); !f.At(last).Is(token.Comma) {
		f.Insert(to, tokens.Of(token.Comma))
		added++
	} else if f.At(last + 1).IsWhitespace() {
		f.ClearMerging(last + 1)
	}
	for _, i := range [...]int{unset, open, end} {
		f.ClearMerging(i + added)
	}
	if after := f.Next(end + added); f.At(after).Is(token.Semicolon) {
		f.ClearMerging(after)
	}
}
