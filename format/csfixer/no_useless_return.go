package csfixer

import "github.com/stubbedev/phpkit/token"

type noUselessReturn struct{ onAll }

func (noUselessReturn) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).Is(token.Function) {
			continue
		}
		if open := f.NextOf(i, bodyOrEnd); f.At(open).Is(token.LeftBrace) {
			f.dropLastReturn(open, f.BlockEnd(open))
		}
	}
}

func (f *file) dropLastReturn(start, end int) {
	for i := end; i > start; i-- {
		if !f.At(i).Is(token.Return) {
			continue
		}
		semicolon := f.Next(i)
		if !f.At(semicolon).Is(token.Semicolon) || f.Next(semicolon) != end {
			continue
		}
		if before := f.At(f.Prev(i)); before.Is(token.Else) || before.Is(token.RightParen) {
			continue
		}
		f.ClearMerging(i)
		f.ClearMerging(semicolon)
	}
}
