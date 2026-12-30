package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type shortScalarCast struct{ onAny }

var shortCasts = map[string]string{
	token.TextBoolean:  token.TextBool,
	token.TextInteger:  token.TextInt,
	token.TextDouble:   token.TextFloat,
	token.TextRealCast: token.TextFloat,
	token.TextBinary:   token.TextString,
}

func (shortScalarCast) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.In(tokens.Casts) {
			continue
		}
		name := strings.Trim(t.Text[1:len(t.Text)-1], tokens.Blanks)
		if short, ok := shortCasts[token.ToLowerASCII(name)]; ok {
			f.SetText(i, strings.ReplaceAll(t.Text, name, short))
		}
	}
}
