package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type semicolonAfterInstruction struct{ onKind }

var needNoSemicolon = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.Colon, token.OpenTag)

func (semicolonAfterInstruction) fix(f *file) {
	for i := f.Len() - 1; i > 1; i-- {
		if !f.At(i).Is(token.CloseTag) {
			continue
		}
		if last := f.Prev(i); !f.At(last).In(needNoSemicolon) {
			f.Insert(last+1, tokens.Of(token.Semicolon))
		}
	}
}
