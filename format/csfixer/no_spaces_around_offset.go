package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noSpacesAroundOffset struct {
	onKind
	inside, outside bool
}

var offsetPositions = []string{valueInside, valueOutside}

func newNoSpacesAroundOffset(o *options) fixer {
	positions := o.texts(optionPositions, offsetPositions, offsetPositions)
	return noSpacesAroundOffset{
		onKind:  onKind(token.LeftBracket),
		inside:  slices.Contains(positions, valueInside),
		outside: slices.Contains(positions, valueOutside),
	}
}

func (r noSpacesAroundOffset) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).Is(token.LeftBracket) {
			continue
		}
		if r.inside {
			for _, edge := range [...]int{i + 1, f.BlockEnd(i) - 1} {
				if f.At(edge).IsWhitespaceOf(token.TextBlanks) {
					f.Clear(edge)
				}
			}
		}
		if r.outside && !f.At(f.PrevNonSpace(i)).IsComment() {
			f.RemoveSpaceBefore(i, tokens.Blanks)
		}
	}
}
