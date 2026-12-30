package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const asteriskText = string(rune(token.CharAsterisk))

// singleAsteriskEdges leaves one asterisk at both ends of a comment of several lines, and two at the start of
// a docblock.
type singleAsteriskEdges struct{ onAny }

func (singleAsteriskEdges) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.IsComment() || t.CommentStyle() != tokens.CommentBlock {
			continue
		}
		text := t.Text
		if t.Is(token.Comment) {
			text = openedOnce(text)
		}
		f.SetText(i, closedOnce(text))
	}
}

func openedOnce(comment string) string {
	rest := strings.TrimLeft(comment[1:], asteriskText)
	if rest[0] == token.CharSlash {
		rest = asteriskText + rest
	}
	if len(comment)-1-len(rest) <= 1 {
		return comment
	}
	return token.TextBlockCommentStart + rest
}

func closedOnce(comment string) string {
	start := strings.TrimRight(comment[:len(comment)-1], asteriskText)
	if strings.HasSuffix(start, token.TextPathSeparator) {
		start += asteriskText
	}
	if len(comment)-1-len(start) <= 1 {
		return comment
	}
	return start + token.TextBlockCommentEnd
}
