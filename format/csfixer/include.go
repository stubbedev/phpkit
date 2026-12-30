package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type include struct{ onAny }

// inclusion is where an include, its statement and the parentheses after it are, or None.
type inclusion struct {
	index, end, open, close int
}

func (include) fix(f *file) {
	all := f.inclusions()
	for _, a := range slices.Backward(all) {
		f.fixInclusion(a)
	}
}

func (f *file) inclusions() []inclusion {
	var all []inclusion
	for i := range f.Len() {
		if !f.At(i).In(inclusions) {
			continue
		}
		in := inclusion{index: i, end: f.NextOf(i, statementEnds), open: tokens.None, close: tokens.None}
		if open := f.Next(i); f.At(open).Is(token.LeftParen) {
			in.open, in.close = open, f.BlockEnd(open)
		}
		all = append(all, in)
	}
	return all
}

var spacedInclusions = tokens.SetOf(token.Variable, token.ConstantString, token.Comment)

func (f *file) fixInclusion(in inclusion) {
	if !f.At(in.end).Is(token.CloseTag) && !f.At(f.NextNonSpace(in.end)).IsComment() {
		f.RemoveSpaceBefore(in.end, tokens.Blanks)
	}
	if in.open != tokens.None {
		prev, next := f.Prev(in.index), f.Next(in.close)
		if !f.At(next).In(statementEnds) && !f.IsBlock(prev, next) {
			return
		}
		f.removeSpaceBeside(in.open)
		f.removeSpaceBeside(in.close)
		f.ClearMerging(in.open)
		f.ClearMerging(in.close)
	}
	next := f.NextNonEmpty(in.index)
	switch {
	case f.At(next).IsWhitespace():
		f.Set(next, tokens.Space(oneSpace))
	case in.open != tokens.None, f.At(next).In(spacedInclusions):
		f.Insert(in.index+1, tokens.Space(oneSpace))
	}
}

func (f *file) removeSpaceBeside(i int) {
	if !f.At(f.NextNonSpace(i)).IsComment() {
		f.RemoveSpaceBefore(i, tokens.Blanks)
	}
	if !f.At(f.PrevNonSpace(i)).IsComment() {
		f.RemoveSpaceAfter(i, tokens.Blanks)
	}
}
