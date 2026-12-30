package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type spaceAfterSemicolon struct {
	onKind
	removeInEmptyFor bool
}

func newSpaceAfterSemicolon(o *options) fixer {
	return spaceAfterSemicolon{onKind(token.Semicolon), o.flag(optionRemoveInEmptyForExpressions, false)}
}

func (r spaceAfterSemicolon) fix(f *file) {
	forEnd := tokens.None
	for i := 0; i < f.Len()-1; i++ {
		t := f.At(i)
		switch {
		case r.removeInEmptyFor && t.Is(token.For):
			i = f.Next(i)
			forEnd = f.BlockEnd(i)
			continue
		case i == forEnd:
			forEnd = tokens.None
			continue
		case !t.Is(token.Semicolon):
			continue
		}
		space, after := f.At(i+1), f.At(i+2)
		switch {
		case !space.IsWhitespace():
			if !space.Is(token.RightParen) && !space.Is(token.InlineHTML) && (!r.removeInEmptyFor || !space.Is(token.Semicolon)) {
				f.Insert(i+1, tokens.Space(oneSpace))
			}
		case forEnd != tokens.None && (after.Is(token.Semicolon) || i+2 == forEnd) && tokens.Newlines(space.Text) == 0:
			f.Clear(i + 1)
		case f.Has(i+2) && space.IsWhitespaceOf(token.TextBlanks) && !after.IsComment() && !after.Is(token.RightParen):
			f.Set(i+1, tokens.Space(oneSpace))
		}
	}
}
