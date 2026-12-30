package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type explicitStringVariable struct{ onKind }

var (
	stringParts    = tokens.SetOf(token.EncapsedAndWhitespace, token.StartHeredoc, token.DoubleQuote)
	squareBrackets = tokens.SetOf(token.LeftBracket, token.RightBracket)
)

func (explicitStringVariable) fix(f *file) {
	inBackticks := false
	for i := f.Len() - 1; i > 0; i-- {
		if f.At(i).Is(token.Backtick) {
			inBackticks = !inBackticks
			continue
		}
		if inBackticks || !f.At(i).Is(token.Variable) || !f.At(i-1).In(stringParts) {
			continue
		}
		for _, v := range slices.Backward(f.implicitVariables(i)) {
			f.makeExplicit(v)
		}
	}
}

// implicitVariables gives the variables that follow each other in a string from a place on, each with
// the offset or the property that it is read with.
func (f *file) implicitVariables(start int) []tokens.Span {
	all := []tokens.Span{{Start: start, End: start}}
	brackets := 0
	for i := start + 1; !f.At(i).In(stringParts); i++ {
		switch t := f.At(i); {
		case t.Is(token.CurlyOpen):
			i = f.mustNextOf(i, curlyClose)
		case t.Is(token.Variable) && brackets != 1:
			all = append(all, tokens.Span{Start: i, End: i})
		default:
			all[len(all)-1].End = i
			if t.In(squareBrackets) {
				brackets++
			}
		}
	}
	return all
}

var curlyClose = tokens.SetOf(tokens.CurlyClose)

func (f *file) makeExplicit(v tokens.Span) {
	for i := v.Start; i <= v.End; i++ {
		switch t := f.At(i); {
		case t.Is(token.NumString):
			f.Set(i, t.WithKind(token.IntegerLiteral))
		case t.Is(token.Identifier) && f.At(i+1).Is(token.RightBracket):
			f.Set(i, tokens.Token{Kind: token.ConstantString, Text: singleQuoteText + t.Text + singleQuoteText})
		}
	}
	f.Insert(v.End+1, tokens.Of(token.RightBrace).WithKind(tokens.CurlyClose))
	f.Insert(v.Start, tokens.Of(token.LeftBrace).WithKind(token.CurlyOpen))
}
