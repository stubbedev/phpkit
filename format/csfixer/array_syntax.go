package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type arraySyntax struct{ onKind }

func newArraySyntax(o *options) fixer {
	if o.choice(optionSyntax, valueShort, valueShort, valueLong) == valueLong {
		return arraySyntax{onKind(tokens.ArrayBracketOpen)}
	}
	return arraySyntax{onKind(token.Array)}
}

func (r arraySyntax) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		switch t := f.At(i); {
		case !t.Is(token.Kind(r.onKind)):
		case t.Is(token.Array):
			f.shortenArray(i)
		default:
			end := f.BlockEnd(i)
			f.Set(i, tokens.Of(token.LeftParen))
			f.Set(end, tokens.Of(token.RightParen))
			f.Insert(i, tokens.Of(token.Array))
		}
	}
}

func (f *file) shortenArray(i int) {
	open := f.NextOf(i, leftParen)
	end := f.BlockEnd(open)
	f.Set(open, tokens.Of(token.LeftBracket).WithKind(tokens.ArrayBracketOpen))
	f.Set(end, tokens.Of(token.RightBracket).WithKind(tokens.ArrayBracketClose))
	f.ClearMerging(i)
}
