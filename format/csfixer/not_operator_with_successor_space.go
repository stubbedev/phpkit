package csfixer

import "github.com/stubbedev/phpkit/token"

type notOperatorWithSuccessorSpace struct{ onKind }

func (notOperatorWithSuccessorSpace) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if f.At(i).Is(token.Bang) {
			f.EnsureSpaceAt(i+1, 0, oneSpace)
		}
	}
}
