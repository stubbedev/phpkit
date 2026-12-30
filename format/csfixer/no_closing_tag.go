package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noClosingTag struct{}

func (noClosingTag) candidate(l *tokens.List) bool {
	return l.Found(token.CloseTag) && l.IsOnlyPHP()
}

var closedStatements = tokens.SetOf(token.Semicolon, token.RightBrace, token.OpenTag)

func (noClosingTag) fix(f *file) {
	tag := f.NextOf(tokens.None, tokens.SetOf(token.CloseTag))
	if f.At(tag - 1).IsWhitespace() {
		f.Clear(tag - 1)
	}
	f.Clear(tag)
	if last := f.Prev(tag); !f.At(last).In(closedStatements) {
		f.Insert(last+1, tokens.Of(token.Semicolon))
	}
}
