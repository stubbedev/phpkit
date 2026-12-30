package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type declareParentheses struct{ onKind }

func (declareParentheses) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.Declare) {
			continue
		}
		f.RemoveSpaceAfter(i, tokens.Blanks)
		open := f.NextOf(i, leftParen)
		f.RemoveSpaceAfter(open, tokens.Blanks)
		f.RemoveSpaceBefore(f.BlockEnd(open), tokens.Blanks)
	}
}
