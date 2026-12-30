package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noEmptyPhpdoc struct{ onKind }

func (noEmptyPhpdoc) fix(f *file) {
	for i := range f.Len() {
		if t := f.At(i); !t.Is(token.DocComment) || !isEmptyDoc(t.Text) {
			continue
		}
		before, after := f.At(i-1), f.At(i+1)
		size := tokens.NewlineSize(after.Text)
		if (before.Is(token.OpenTag) || before.Is(token.Whitespace)) && before.HasNewline() && after.Is(token.Whitespace) && size > 0 {
			f.SetText(i-1, strings.TrimRight(before.Text, token.TextBlanks))
			f.SetText(i+1, after.Text[size:])
		}
		f.ClearMerging(i)
	}
}

func isEmptyDoc(doc string) bool {
	return docs.SkipLines(doc, len(token.TextBlockCommentStart)) == len(doc)-1
}
