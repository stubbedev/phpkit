package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type typesSpaces struct {
	onAny
	single, singleInCatch bool
}

func newTypesSpaces(o *options) fixer {
	space := o.choice(optionSpace, valueNone, valueNone, valueSingle)
	if v, given := o.value(optionSpaceMultipleCatch); given && v == nil {
		delete(o.given, optionSpaceMultipleCatch)
	}
	inCatch := o.choice(optionSpaceMultipleCatch, space, valueNone, valueSingle)
	return typesSpaces{onAny: onAny(typeOperators), single: space == valueSingle, singleInCatch: inCatch == valueSingle}
}

var catchEnds = tokens.SetOf(token.RightParen, tokens.TypeAlternation)

func (r typesSpaces) fix(f *file) {
	for i := 0; i < f.Len()-1; i++ {
		switch t := f.At(i); {
		case t.In(typeOperators):
			f.spaceAround(i, r.single)
		case t.Is(token.Catch):
			for i = f.NextOf(i, catchEnds); !f.At(i).Is(token.RightParen); i = f.NextOf(i, catchEnds) {
				f.spaceAround(i, r.singleInCatch)
			}
		}
	}
}

func (f *file) spaceAround(i int, single bool) {
	for _, side := range [...]struct{ at, insert int }{{i + 1, i + 1}, {i - 1, i}} {
		space := f.At(side.at)
		switch {
		case !space.IsWhitespace():
			if single {
				f.Insert(side.insert, tokens.Space(oneSpace))
			}
		case tokens.Newlines(space.Text) > 0:
		case single:
			f.Set(side.at, tokens.Space(oneSpace))
		default:
			f.Clear(side.at)
		}
	}
}
