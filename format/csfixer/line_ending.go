package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type lineEnding struct{ always }

var withLineEndings = tokens.Comments.With(token.CloseTag, token.OpenTag, token.StartHeredoc, token.Whitespace)

func (lineEnding) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if t.In(withLineEndings) || t.Is(token.EncapsedAndWhitespace) && f.At(f.Next(i)).Is(token.EndHeredoc) {
			f.SetText(i, withNewlines(t.Text, f.Newline))
		}
	}
}
