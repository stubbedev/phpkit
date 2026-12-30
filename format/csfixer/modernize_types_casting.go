package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type modernizeTypesCasting struct{ onKind }

var (
	castFunctions = [...]struct {
		function string
		cast     tokens.Token
	}{
		{functionIntval, intCast},
		{functionFloatval, floatCast},
		{functionDoubleval, floatCast},
		{functionStrval, castTo(token.StringCast, token.TextString)},
		{functionBoolval, boolCast},
	}
	bindsBeforeCast = tokens.SetOf(token.LeftBracket, token.LeftBrace, token.Pow)
)

func (modernizeTypesCasting) fix(f *file) {
	for _, c := range castFunctions {
		for start := 0; ; {
			name, open, end, ok := f.FindCall(c.function, start, f.Len()-1)
			if !ok {
				break
			}
			start = open
			if len(f.Arguments(open, end)) == 1 {
				f.callToCast(name, open, end, c.cast)
				start = name
			}
		}
	}
}

func (f *file) callToCast(name, open, end int, cast tokens.Token) {
	argumentEnd := end
	if comma := f.Prev(end); f.At(comma).Is(token.Comma) {
		f.RemoveSpaceAfter(comma, tokens.Blanks)
		f.Clear(comma)
		argumentEnd = comma
	}
	size := 0
	for i := open + 1; i < argumentEnd; i++ {
		if !f.At(i).Is(token.Whitespace) {
			size++
		}
	}
	wrapped := f.At(f.Next(end)).In(bindsBeforeCast)
	if separator := f.Prev(name); f.At(separator).Is(token.NamespaceSeparator) {
		f.RemoveSpaceAfter(separator, tokens.Blanks)
		f.Clear(separator)
	}
	if size > 1 {
		f.RemoveSpaceAfter(name, tokens.Blanks)
	} else {
		f.RemoveSpaceBefore(end, tokens.Blanks)
		f.Clear(end)
		f.RemoveSpaceBefore(open, tokens.Blanks)
		f.RemoveSpaceAfter(open, tokens.Blanks)
		f.Clear(open)
	}
	put := []tokens.Token{cast, tokens.Space(oneSpace)}
	if wrapped {
		f.Insert(end, tokens.Of(token.RightParen))
		put = []tokens.Token{tokens.Of(token.LeftParen), cast, tokens.Space(oneSpace)}
	}
	f.Override(name, name, put)
}
