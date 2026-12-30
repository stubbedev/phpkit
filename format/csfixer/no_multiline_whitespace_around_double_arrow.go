package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noMultilineWhitespaceAroundDoubleArrow struct{ onKind }

func (noMultilineWhitespaceAroundDoubleArrow) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).Is(token.DoubleArrow) {
			continue
		}
		if before := f.At(i - 2); !before.IsComment() || strings.HasPrefix(before.Text, token.TextBlockCommentStart) {
			f.unbreakSpace(i - 1)
		}
		if !f.At(i + 2).IsComment() {
			f.unbreakSpace(i + 1)
		}
	}
}

func (f *file) unbreakSpace(i int) {
	if t := f.At(i); t.IsWhitespace() && !t.IsWhitespaceOf(token.TextBlanks) {
		f.Set(i, tokens.Space(oneSpace))
	}
}
