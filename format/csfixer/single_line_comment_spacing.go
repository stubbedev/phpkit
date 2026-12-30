package csfixer

import (
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type singleLineCommentSpacing struct{ onKind }

func (singleLineCommentSpacing) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if t := f.At(i); t.Is(token.Comment) {
			f.SetText(i, spacedComment(t))
		}
	}
}

func spacedComment(t tokens.Token) string {
	text := t.Text
	switch t.CommentStyle() {
	case tokens.CommentHash:
		if strings.HasPrefix(text, token.TextAttribute) {
			return text
		}
		return spaceAfterMarker(text, len(textHashComment))
	case tokens.CommentSlashes:
		return spaceAfterMarker(text, len(token.TextLineComment))
	default:
		size := len(token.TextBlockCommentStart)
		inner := text[size : len(text)-len(token.TextBlockCommentEnd)]
		if inner == token.TextNone || inner[0] == token.CharAsterisk || strings.IndexByte(inner, token.CharNewline) >= 0 {
			return text
		}
		inner = strings.TrimRight(inner, tokens.Blanks)
		return spaceAfterMarker(text[:size]+inner+oneSpace+token.TextBlockCommentEnd, size)
	}
}

func spaceAfterMarker(comment string, size int) string {
	if len(comment) == size {
		return comment
	}
	if r, _ := utf8.DecodeRuneInString(comment[size:]); docs.IsBlank(r) {
		return comment
	}
	return comment[:size] + oneSpace + comment[size:]
}
