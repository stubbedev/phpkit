package csfixer

import "github.com/stubbedev/phpkit/token"

type noAliasLanguageConstructCall struct{ onKind }

func (noAliasLanguageConstructCall) fix(f *file) {
	for i := range f.Len() {
		if t := f.At(i); t.Is(token.Exit) && !token.EqualFoldASCII(t.Text, token.TextExit) {
			f.SetText(i, token.TextExit)
		}
	}
}
