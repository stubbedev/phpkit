package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type singleBlankLineAtEOF struct{ always }

var notCodeAtEnd = tokens.SetOf(token.InlineHTML, token.CloseTag, token.OpenTag)

func (singleBlankLineAtEOF) fix(f *file) {
	if last := f.Len() - 1; !f.At(last).In(notCodeAtEnd) {
		f.EnsureSpaceAt(last, 1, f.Newline)
	}
}
