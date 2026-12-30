package csfixer

import "github.com/stubbedev/phpkit/token"

type integerLiteralCase struct{ onKind }

func (integerLiteralCase) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.Is(token.IntegerLiteral) || len(t.Text) < 3 || t.Text[0] != token.CharDigitZero || !token.IsLetterASCII(t.Text[1]) {
			continue
		}
		f.SetText(i, t.Text[:1]+token.ToLowerASCII(t.Text[1:2])+token.ToUpperASCII(t.Text[2:]))
	}
}
