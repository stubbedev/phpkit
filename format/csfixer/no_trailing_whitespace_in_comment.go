package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noTrailingWhitespaceInComment struct{ onAny }

func (noTrailingWhitespaceInComment) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		switch {
		case !t.IsComment():
		case t.CommentStyle() == tokens.CommentBlock:
			f.SetText(i, trimLinesOfComment(t.Text))
		case f.Has(i+1) && f.At(i+1).IsWhitespace():
			f.EnsureSpaceAt(i+1, 0, strings.TrimLeft(f.At(i+1).Text, token.TextBlanks))
		}
	}
}

// trimLinesOfComment takes the blanks away from the end of each line of a comment.
func trimLinesOfComment(comment string) string {
	out := rewrite{src: comment}
	kept := 0
	for i, r := range comment {
		if !isLineEnd(r) {
			continue
		}
		out.put(strings.TrimRightFunc(comment[kept:i], docs.IsBlank))
		kept = i
	}
	if kept == 0 {
		return comment
	}
	out.put(comment[kept:])
	return out.text()
}
