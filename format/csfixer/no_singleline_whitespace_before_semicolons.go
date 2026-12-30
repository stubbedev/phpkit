package csfixer

import "github.com/stubbedev/phpkit/token"

type noSinglelineWhitespaceBeforeSemicolons struct{ onKind }

func (noSinglelineWhitespaceBeforeSemicolons) fix(f *file) {
	for i := 1; i < f.Len(); i++ {
		if !f.At(i).Is(token.Semicolon) || !f.At(i-1).IsWhitespaceOf(token.TextBlanks) {
			continue
		}
		switch before := f.At(i - 2); {
		case before.Is(token.Semicolon):
			f.EnsureSpaceAt(i-1, 0, oneSpace)
		case !before.IsComment():
			f.Clear(i - 1)
		}
	}
}
