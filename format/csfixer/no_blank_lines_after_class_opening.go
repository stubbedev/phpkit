package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

type noBlankLinesAfterClassOpening struct{ onAny }

func (noBlankLinesAfterClassOpening) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).IsClassy() {
			continue
		}
		at := f.NextOf(i, leftBrace) + 1
		space := f.At(at)
		if space.IsWhitespace() && strings.Count(space.Text, token.TextNewline) > 1 {
			f.SetText(at, f.Newline+space.Text[strings.LastIndexByte(space.Text, token.CharNewline)+1:])
		}
	}
}
