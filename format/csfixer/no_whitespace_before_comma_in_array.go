package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noWhitespaceBeforeCommaInArray struct {
	onAny
	afterHeredoc bool
}

func newNoWhitespaceBeforeCommaInArray(o *options) fixer {
	return noWhitespaceBeforeCommaInArray{onAny: onAny(arrayStarts), afterHeredoc: o.flag(optionAfterHeredoc, false)}
}

func (r noWhitespaceBeforeCommaInArray) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).In(arrayStarts) {
			continue
		}
		f.arrayCommas(i, func(comma int) {
			before := f.At(f.PrevNonSpace(comma - 1))
			if !before.IsComment() && (r.afterHeredoc || !before.Is(token.EndHeredoc)) {
				f.RemoveSpaceBefore(comma, tokens.Blanks)
			}
		})
	}
}
