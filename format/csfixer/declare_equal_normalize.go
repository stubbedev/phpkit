package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type declareEqualNormalize struct {
	onKind
	single bool
}

func newDeclareEqualNormalize(o *options) fixer {
	return declareEqualNormalize{onKind(token.Declare), o.choice(optionSpace, valueNone, valueSingle) == valueSingle}
}

func (r declareEqualNormalize) fix(f *file) {
	for i, end := 0, f.Len()-6; i < end; i++ {
		if !f.At(i).Is(token.Declare) {
			continue
		}
		open := f.Next(i)
		for at := f.BlockEnd(open); at > open; at-- {
			switch {
			case !f.At(at).Is(token.Equals):
			case r.single:
				f.spaceDeclareEqual(at)
			default:
				if !f.At(f.PrevNonSpace(at)).IsComment() {
					f.RemoveSpaceBefore(at, tokens.Blanks)
				}
				f.RemoveSpaceAfter(at, tokens.Blanks)
			}
		}
	}
}

func (f *file) spaceDeclareEqual(i int) {
	f.EnsureSpaceAt(i+1, 0, oneSpace)
	if !f.At(i-1).IsWhitespace() || !f.At(f.PrevNonSpace(i-1)).IsComment() {
		f.EnsureSpaceAt(i-1, 1, oneSpace)
	}
}
