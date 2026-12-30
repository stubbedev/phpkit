package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type emptyLoopBody struct {
	onAny
	braces bool
}

func newEmptyLoopBody(o *options) fixer {
	style := o.choice(optionStyle, valueSemicolon, valueSemicolon, valueBraces)
	return emptyLoopBody{onAny: onAny(conditionedLoops), braces: style == valueBraces}
}

func (r emptyLoopBody) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).In(conditionedLoops) {
			continue
		}
		body := f.Next(f.afterCondition(i))
		if r.braces {
			if f.At(body).Is(token.Semicolon) && (!f.At(i).Is(token.While) || !f.IsWhileOfDo(i)) {
				f.Set(body, tokens.Of(token.LeftBrace))
				f.Insert(body+1, tokens.Of(token.RightBrace))
			}
			continue
		}
		if end := f.NextNonSpace(body); f.At(body).Is(token.LeftBrace) && f.At(end).Is(token.RightBrace) {
			f.Set(body, tokens.Of(token.Semicolon))
			f.ClearMerging(end)
		}
	}
}
