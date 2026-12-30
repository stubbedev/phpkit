package csfixer

import "github.com/stubbedev/phpkit/token"

type elseif struct{ onAll }

func (elseif) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).Is(token.Else) {
			continue
		}
		condition := f.Next(i)
		if !f.At(condition).Is(token.If) || f.At(f.Next(f.BlockEnd(f.Next(condition)))).Is(token.Colon) {
			continue
		}
		f.Clear(i + 1)
		f.Set(i, f.At(i).WithKind(token.ElseIf).WithText(token.TextElseIf))
		f.Clear(condition)
		if f.At(f.PrevNonSpace(condition)).IsComment() && f.At(condition+1).IsWhitespace() {
			f.Clear(condition + 1)
		}
	}
}
