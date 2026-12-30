package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type unaryOperatorSpaces struct {
	always
	onlySteps bool
}

var stepOperators = tokens.SetOf(token.Increment, token.Decrement)

func newUnaryOperatorSpaces(o *options) fixer {
	return unaryOperatorSpaces{onlySteps: o.flag(optionOnlyDecInc, false)}
}

func (r unaryOperatorSpaces) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		switch {
		case r.onlySteps && !f.At(i).In(stepOperators):
		case f.IsUnaryAfter(i):
			if !f.At(f.PrevNonSpace(i)).IsComment() {
				f.RemoveSpaceBefore(i, tokens.Blanks)
			}
		case f.IsUnaryBefore(i):
			f.RemoveSpaceAfter(i, tokens.Blanks)
		}
	}
}
