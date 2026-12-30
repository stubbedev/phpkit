package csfixer

import "github.com/stubbedev/phpkit/token"

type nativeFunctionCasing struct{ onKind }

func (nativeFunctionCasing) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.Is(token.Identifier) || !f.At(f.Next(i)).Is(token.LeftParen) {
			continue
		}
		if name, ok := nativeNamesOf(f.Version).functions[token.ToLowerASCII(t.Text)]; ok && name != t.Text && f.IsGlobalCall(i) {
			f.SetText(i, name)
		}
	}
}
