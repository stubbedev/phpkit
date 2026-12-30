package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noAlternativeSyntax struct{ amongHTML bool }

func newNoAlternativeSyntax(o *options) fixer {
	return noAlternativeSyntax{amongHTML: o.flag(optionFixNonMonolithicCode, true)}
}

func (r noAlternativeSyntax) candidate(l *tokens.List) bool {
	return l.HasAlternativeSyntax() && (r.amongHTML || l.IsOnlyPHP())
}

var (
	alternativeHeads = tokens.SetOf(token.If, token.Foreach, token.While, token.For, token.Switch, token.Declare)
	alternativeTails = tokens.SetOf(token.EndIf, token.EndForeach, token.EndWhile, token.EndFor, token.EndSwitch,
		token.EndDeclare)
)

func (noAlternativeSyntax) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		switch t := f.At(i); {
		case t.Is(token.ElseIf), t.Is(token.Else):
			if colon := f.Next(f.headEnd(i)); f.At(colon).Is(token.Colon) {
				f.braceBranch(i, colon)
			}
		case t.In(alternativeHeads):
			if colon := f.Next(f.afterCondition(i)); f.At(colon).Is(token.Colon) {
				f.braceForColon(colon)
			}
		case t.In(alternativeTails):
			next := f.Next(i)
			f.Set(i, tokens.Of(token.RightBrace))
			if f.At(next).Is(token.Semicolon) {
				f.Clear(next)
			}
		}
	}
}

func (f *file) braceForColon(i int) {
	if f.At(i - 1).IsWhitespace() {
		f.replaceBeforeSpace(i, tokens.Of(token.LeftBrace))
		return
	}
	f.replaceBeforeSpace(i, tokens.Space(oneSpace), tokens.Of(token.LeftBrace))
}

func (f *file) braceBranch(i, colon int) {
	f.replaceBeforeSpace(colon, tokens.Of(token.LeftBrace))
	f.replaceBeforeSpace(i, tokens.Of(token.RightBrace), tokens.Space(oneSpace), tokens.Of(f.At(i).Kind))
}

// replaceBeforeSpace puts tokens in the place of another, with white space after them.
func (f *file) replaceBeforeSpace(i int, items ...tokens.Token) {
	if !f.At(i + 1).IsWhitespace() {
		items = append(items, tokens.Space(oneSpace))
	}
	f.Clear(i)
	f.Insert(i, items...)
}
