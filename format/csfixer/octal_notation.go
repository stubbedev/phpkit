package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	digitSeparator = string(rune(token.CharUnderscore))
	octalDigits    = "01234567" + digitSeparator
	zeroText       = "0"
	octalPrefix    = "0o"
)

type octalNotation struct{ onKind }

func (octalNotation) fix(f *file) {
	if f.Version < token.PHP81 {
		return
	}
	for i := range f.Len() {
		t := f.At(i)
		rest, ok := strings.CutPrefix(t.Text, zeroText)
		if !t.Is(token.IntegerLiteral) || !ok || strings.Trim(rest, octalDigits) != token.TextNone {
			continue
		}
		if digits := strings.TrimLeft(rest, digitSeparator); digits != token.TextNone {
			f.SetText(i, octalPrefix+digits)
		}
	}
}
