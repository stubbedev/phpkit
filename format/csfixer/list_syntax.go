package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

func newListSyntax(o *options) fixer {
	if o.choice(optionSyntax, valueShort, valueShort, valueLong) == valueLong {
		return longList{onKind(tokens.DestructuringOpen)}
	}
	return shortList{onKind(token.List)}
}

type shortList struct{ onKind }

func (shortList) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.List) {
			continue
		}
		open := f.NextOf(i, leftParen)
		end := f.BlockEnd(open)
		f.Set(open, tokens.Of(token.LeftBracket).WithKind(tokens.DestructuringOpen))
		f.Set(end, tokens.Of(token.RightBracket).WithKind(tokens.DestructuringClose))
		f.ClearMerging(i)
	}
}

type longList struct{ onKind }

var destructuringEdges = tokens.SetOf(tokens.DestructuringClose, token.LeftBracket)

func (longList) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(tokens.DestructuringOpen) {
			continue
		}
		end := f.NextOf(i, destructuringEdges)
		if !f.At(end).Is(tokens.DestructuringClose) {
			continue
		}
		f.Set(i, tokens.Of(token.LeftParen))
		f.Set(end, tokens.Of(token.RightParen))
		f.Insert(i, tokens.Of(token.List))
	}
}
