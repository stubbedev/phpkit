package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type (
	printToEcho struct{ onKind }
	echoToPrint struct{ onKind }
)

func newNoMixedEchoPrint(o *options) fixer {
	if o.choice(optionUse, valueEcho, valuePrint) == valueEcho {
		return printToEcho{onKind(token.Print)}
	}
	return echoToPrint{onKind(token.Echo)}
}

var (
	beforePrintStatement = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.RightParen, token.OpenTag, token.Else)
	echoBlocks           = tokens.SetOf(token.LeftParen, tokens.ArrayBracketOpen)
)

func (printToEcho) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).Is(token.Print) && f.At(f.Prev(i)).In(beforePrintStatement) {
			f.Set(i, tokens.Of(token.Echo))
		}
	}
}

func (echoToPrint) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).Is(token.Echo) && !f.echoesSeveral(i) {
			f.Set(i, tokens.Of(token.Print))
		}
	}
}

func (f *file) echoesSeveral(echo int) bool {
	end := f.NextOf(echo, statementEnds)
	for i := f.Next(echo); i < end; i++ {
		if f.At(i).In(echoBlocks) {
			i = f.BlockEnd(i)
		}
		if f.At(i).Is(token.Comma) {
			return true
		}
	}
	return false
}
