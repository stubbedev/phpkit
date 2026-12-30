package csfixer

import (
	"strings"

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

// withNewlines gives a text with the same end for all of its lines.
func withNewlines(text, newline string) string {
	out := rewrite{src: text}
	for {
		end := strings.IndexAny(text, lineEnds)
		if end < 0 {
			break
		}
		out.put(text[:end])
		out.put(newline)
		text = text[end+tokens.NewlineSize(text[end:]):]
	}
	out.put(text)
	return out.text()
}
