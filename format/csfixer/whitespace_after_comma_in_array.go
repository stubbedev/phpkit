package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type whitespaceAfterCommaInArray struct {
	onAny
	single bool
}

func newWhitespaceAfterCommaInArray(o *options) fixer {
	return whitespaceAfterCommaInArray{onAny: onAny(arrayStarts), single: o.flag(optionEnsureSingleSpace, false)}
}

func (r whitespaceAfterCommaInArray) fix(f *file) {
	var missing []int
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).In(arrayStarts) {
			continue
		}
		f.arrayCommas(i, func(comma int) {
			switch space := f.At(comma + 1); {
			case !space.IsWhitespace():
				missing = append(missing, comma+1)
			case r.single && space.IsWhitespaceOf(token.TextBlanks) &&
				(!f.At(comma+2).IsComment() || f.isBlank(comma+3)):
				f.Set(comma+1, tokens.Space(oneSpace))
			}
		})
	}
	slices.Sort(missing)
	missing = slices.Compact(missing)
	spaces := make([]tokens.Slice, len(missing))
	for n, i := range missing {
		spaces[n] = tokens.Slice{Index: i, Tokens: []tokens.Token{tokens.Space(oneSpace)}}
	}
	f.InsertAll(spaces)
}

func (f *file) isBlank(i int) bool {
	t := f.At(i)
	return !t.IsEmpty() && t.IsWhitespaceOf(token.TextBlanks)
}
