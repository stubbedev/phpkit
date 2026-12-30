package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noMultipleStatementsPerLine struct{ onKind }

var endsOfStatements = tokens.SetOf(token.RightBrace, token.CloseTag, token.EndIf, token.EndFor, token.EndSwitch,
	token.EndWhile, token.EndForeach)

func (noMultipleStatementsPerLine) fix(f *file) {
	for i := 1; i < f.Len()-1; i++ {
		switch t := f.At(i); {
		case t.Is(token.For):
			i = f.BlockEnd(f.NextOf(i, leftParen))
		case t.Is(tokens.HookOpen):
			i = f.BlockEnd(i)
		case t.Is(token.Semicolon) && f.goesOnInLine(i):
			at := i + 1
			for f.At(at).IsComment() {
				at++
			}
			f.EnsureSpaceAt(at, 0, f.Newline+f.LineIndent(i))
		}
	}
}

// goesOnInLine tells whether another statement comes after a semicolon in the same line.
func (f *file) goesOnInLine(semicolon int) bool {
	for i := semicolon + 1; i < f.Len()-1; i++ {
		t := f.At(i)
		if !t.IsWhitespace() && !t.IsComment() {
			return !t.In(endsOfStatements)
		}
		if tokens.Newlines(t.Text) > 0 {
			return false
		}
	}
	return false
}
