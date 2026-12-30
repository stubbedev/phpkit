package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type singleTraitInsertPerStatement struct{ onKind }

var traitListParts = tokens.SetOf(token.Comma, token.Semicolon, token.LeftBrace)

func (singleTraitInsertPerStatement) fix(f *file) {
	for i := f.Len() - 1; i > 1; i-- {
		if !f.At(i).Is(tokens.UseTrait) {
			continue
		}
		for _, comma := range slices.Backward(f.traitCommas(i)) {
			f.splitTraitUse(i, comma)
		}
	}
}

// traitCommas gives the places of the commas between the traits of a use without a block.
func (f *file) traitCommas(use int) []int {
	var commas []int
	i := f.NextOf(use, traitListParts)
	for ; f.At(i).Is(token.Comma); i = f.NextOf(i, traitListParts) {
		commas = append(commas, i)
	}
	if f.At(i).Is(token.LeftBrace) {
		return nil
	}
	return commas
}

func (f *file) splitTraitUse(use, comma int) {
	next := f.Next(comma)
	insert := make([]tokens.Token, 0, 3)
	if space := f.At(next - 1); space.IsWhitespace() {
		if tokens.Newlines(space.Text) > 0 {
			insert = append(insert, f.At(use-1))
		}
		f.Clear(next - 1)
	}
	f.Set(comma, tokens.Of(token.Semicolon))
	f.Insert(next, append(insert, tokens.Token{Kind: tokens.UseTrait, Text: token.TextUse}, tokens.Space(oneSpace))...)
}
