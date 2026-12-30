package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// falsyComment is the only text of a comment that PHP takes for none.
const falsyComment = "0"

type singleLineCommentStyle struct {
	onKind
	asterisk, hash bool
}

func newSingleLineCommentStyle(o *options) fixer {
	all := []string{valueAsterisk, valueHash}
	types := o.texts(optionCommentTypes, all, all)
	return singleLineCommentStyle{
		onKind:   onKind(token.Comment),
		asterisk: slices.Contains(types, valueAsterisk),
		hash:     slices.Contains(types, valueHash),
	}
}

func (r singleLineCommentStyle) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.Is(token.Comment) {
			continue
		}
		switch style := t.CommentStyle(); {
		case style == tokens.CommentHash && r.hash:
			if !strings.HasPrefix(t.Text, token.TextAttribute) {
				f.SetText(i, token.TextLineComment+t.Text[len(textHashComment):])
			}
		case style == tokens.CommentBlock && r.asterisk:
			f.unblockComment(i)
		}
	}
}

func (f *file) unblockComment(i int) {
	text := f.At(i).Text
	inner := text[len(token.TextBlockCommentStart) : len(text)-len(token.TextBlockCommentEnd)]
	said := strings.TrimFunc(inner, isCommentFill)
	if strings.Contains(inner, token.TextCloseTag) || strings.ContainsFunc(said, isLineEnd) {
		return
	}
	if f.Has(i + 1) {
		next := f.At(i + 1)
		if !next.IsWhitespace() || tokens.Newlines(next.Text) == 0 {
			return
		}
		f.SetText(i+1, strings.TrimLeft(next.Text, token.TextBlanks))
	}
	if said == token.TextNone || inner == falsyComment {
		f.SetText(i, token.TextLineComment)
		return
	}
	f.SetText(i, token.TextLineComment+oneSpace+said)
}
