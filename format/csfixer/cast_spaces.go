package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type castSpaces struct {
	onAny
	single bool
}

func newCastSpaces(o *options) fixer {
	space := o.choice(optionSpace, valueSingle, valueNone, valueSingle)
	return castSpaces{onAny: onAny(tokens.Casts), single: space == valueSingle}
}

func (r castSpaces) fix(f *file) {
	for i := f.NextOf(tokens.None, tokens.Casts); i != tokens.None; i = f.NextOf(i, tokens.Casts) {
		f.SetText(i, strings.Map(func(c rune) rune {
			if strings.ContainsRune(tokens.Blanks, c) {
				return -1
			}
			return c
		}, f.At(i).Text))
		after := f.At(i + 1)
		switch {
		case !after.IsWhitespace():
			if r.single {
				f.Insert(i+1, tokens.Space(oneSpace))
			}
		case !r.single:
			f.Clear(i + 1)
		case after.IsWhitespaceOf(token.TextBlanks):
			f.Set(i+1, tokens.Space(oneSpace))
		}
	}
}
