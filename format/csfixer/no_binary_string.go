package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	binaryPrefix = 'b'
	binaryQuote  = string(rune(binaryPrefix)) + string(rune(token.CharDoubleQuote))
)

type noBinaryString struct{ onAny }

func (noBinaryString) fix(f *file) {
	for i := range f.Len() {
		switch t := f.At(i); t.Kind {
		case token.ConstantString, token.StartHeredoc:
			if hasBinaryPrefix(t.Text) {
				f.SetText(i, t.Text[1:])
			}
		case token.DoubleQuote:
			if t.Text == binaryQuote {
				f.Set(i, tokens.Of(token.DoubleQuote))
			}
		}
	}
}

func hasBinaryPrefix(literal string) bool {
	return token.LowerASCII(literal[0]) == binaryPrefix
}
