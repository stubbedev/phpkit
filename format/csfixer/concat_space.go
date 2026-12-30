package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type concatSpace struct {
	onKind
	one bool
}

func newConcatSpace(o *options) fixer {
	return concatSpace{onKind(token.Dot), o.choice(optionSpacing, valueNone, valueOne) == valueOne}
}

var keepsConcatSpace = tokens.Comments.With(token.IntegerLiteral)

func (r concatSpace) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		switch {
		case !f.At(i).Is(token.Dot):
		case r.one:
			f.putOneSpace(i+1, i+1, i+2)
			f.putOneSpace(i-1, i, i-2)
		default:
			before := f.At(f.PrevNonSpace(i))
			if !before.In(keepsConcatSpace) || strings.HasPrefix(before.Text, token.TextBlockCommentStart) {
				f.RemoveSpaceBefore(i, token.TextBlanks)
			}
			if !f.At(f.NextNonSpace(i)).In(keepsConcatSpace) {
				f.RemoveSpaceAfter(i, token.TextBlanks)
			}
		}
	}
}
