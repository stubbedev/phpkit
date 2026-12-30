package csfixer

import "github.com/stubbedev/phpkit/format/internal/tokens"

type noWhitespaceInEmptyArray struct{ onKind }

func (noWhitespaceInEmptyArray) fix(f *file) {
	for i := f.Len() - 1; i > 1; i-- {
		if f.At(i).Is(tokens.ArrayBracketClose) && f.At(i-1).IsWhitespace() && f.At(i-2).Is(tokens.ArrayBracketOpen) {
			f.Clear(i - 1)
		}
	}
}
