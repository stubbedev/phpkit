package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const emptyString = singleQuoteText + singleQuoteText

type implodeCall struct{ onKind }

func (implodeCall) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).IsWord(token.Identifier, functionImplode) || !f.IsGlobalCall(i) {
			continue
		}
		open := f.Next(i)
		arguments := f.Arguments(open, f.BlockEnd(open))
		for a := range arguments {
			arguments[a] = f.trimmed(arguments[a])
		}
		switch len(arguments) {
		case 1:
			f.Insert(arguments[0].Start, tokens.Token{Kind: token.ConstantString, Text: emptyString},
				tokens.Of(token.Comma), tokens.Space(oneSpace))
		case 2:
			f.putSeparatorFirst(arguments[0], arguments[1])
		}
	}
}

// trimmed gives a span without the white space and comments on both sides of it.
func (f *file) trimmed(s tokens.Span) tokens.Span {
	return tokens.Span{Start: f.Next(s.Start - 1), End: f.Prev(s.End + 1)}
}

func (f *file) putSeparatorFirst(pieces, separator tokens.Span) {
	text := f.At(separator.Start)
	if f.At(pieces.Start).Is(token.ConstantString) || !text.Is(token.ConstantString) || separator.End != separator.Start {
		return
	}
	moved := f.Copy(pieces.Start, pieces.End)
	f.Override(separator.Start, separator.Start, moved)
	f.Override(pieces.Start, pieces.End, []tokens.Token{text})
}
