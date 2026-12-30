package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type controlStructureContinuationPosition struct {
	onAny
	nextLine bool
}

var continuations = tokens.SetOf(token.Catch, token.Else, token.ElseIf, token.Finally, token.While)

func newControlStructureContinuationPosition(o *options) fixer {
	position := o.choice(optionPosition, valueSameLine, valueSameLine, valueNextLine)
	return controlStructureContinuationPosition{onAny: onAny(continuations), nextLine: position == valueNextLine}
}

func (r controlStructureContinuationPosition) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		t := f.At(i)
		if !t.In(continuations) {
			continue
		}
		end := f.PrevNonSpace(i)
		if !f.At(end).Is(token.RightBrace) || t.Is(token.While) && !f.At(f.Prev(f.BlockStart(end))).Is(token.Do) {
			continue
		}
		space := oneSpace
		if r.nextLine {
			space = f.Newline + f.DetectIndent(i)
		}
		f.EnsureSpaceAt(i-1, 1, space)
	}
}
