package csfixer

import "github.com/stubbedev/phpkit/token"

type standardizeNotEquals struct{ onKind }

func (standardizeNotEquals) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).Is(token.IsNotEqual) {
			f.SetText(i, token.TextIsNotEqual)
		}
	}
}
