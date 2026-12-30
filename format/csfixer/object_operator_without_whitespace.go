package csfixer

import "github.com/stubbedev/phpkit/token"

type objectOperatorWithoutWhitespace struct{ onAny }

func (objectOperatorWithoutWhitespace) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).IsObjectOperator() {
			continue
		}
		for _, side := range [...]struct{ space, beyond int }{{i - 1, i - 2}, {i + 1, i + 2}} {
			if f.At(side.space).IsWhitespaceOf(token.TextBlanks) && !f.At(side.beyond).IsComment() {
				f.Clear(side.space)
			}
		}
	}
}
