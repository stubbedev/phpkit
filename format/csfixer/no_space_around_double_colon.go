package csfixer

import "github.com/stubbedev/phpkit/token"

type noSpaceAroundDoubleColon struct{ onKind }

func (noSpaceAroundDoubleColon) fix(f *file) {
	for i := f.Len() - 2; i > 1; i-- {
		if !f.At(i).Is(token.DoubleColon) {
			continue
		}
		if f.At(i+1).IsWhitespace() && !f.At(f.NextNonSpace(i)).IsComment() {
			f.Clear(i + 1)
		}
		if f.At(i-1).IsWhitespace() && !f.At(f.PrevNonSpace(i)).IsComment() {
			f.Clear(i - 1)
		}
	}
}
