package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noEmptyComment struct{ onKind }

func (noEmptyComment) fix(f *file) {
	for i := 1; i < f.Len(); i++ {
		if !f.At(i).Is(token.Comment) {
			continue
		}
		start := i
		var empty bool
		i, empty = f.commentBlock(i)
		if empty {
			for at := start; at <= i; at++ {
				f.ClearMerging(at)
			}
		}
	}
}

// commentBlock gives where the line comments end that start at a place, with the white space after
// them, and whether all are empty.
func (f *file) commentBlock(i int) (end int, empty bool) {
	style := f.At(i).CommentStyle()
	empty = isEmptyComment(f.At(i))
	if style == tokens.CommentBlock {
		return i, empty
	}
	for i++; i < f.Len(); i++ {
		t := f.At(i)
		switch {
		case t.IsComment():
			if t.CommentStyle() != style {
				return i - 1, empty
			}
			empty = empty && isEmptyComment(t)
		case !t.IsWhitespace(), tokens.Newlines(t.Text) > 1:
			return i - 1, empty
		}
	}
	return i - 1, empty
}

func isEmptyComment(t tokens.Token) bool {
	switch t.CommentStyle() {
	case tokens.CommentHash:
		return strings.TrimLeftFunc(t.Text[len(textHashComment):], docs.IsSpace) == token.TextNone
	case tokens.CommentSlashes:
		return strings.TrimLeftFunc(t.Text[len(token.TextLineComment):], docs.IsSpace) == token.TextNone
	default:
		inner := t.Text[len(token.TextBlockCommentStart) : len(t.Text)-len(token.TextBlockCommentEnd)]
		return strings.TrimLeftFunc(inner, isCommentFill) == token.TextNone
	}
}

// isCommentFill tells whether a character says nothing in a comment with asterisks.
func isCommentFill(r rune) bool {
	return r == token.CharAsterisk || docs.IsSpace(r)
}
