package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type simplifiedNullReturn struct{ onKind }

func (r simplifiedNullReturn) fix(f *file) {
	r.fixRange(f, 1, f.Len()-1)
}

// fixRange leaves out what property hooks return, as those have a type.
func (r simplifiedNullReturn) fixRange(f *file, start, end int) {
	for i := start; i < end; i++ {
		switch t := f.At(i); {
		case t.Is(tokens.HookOpen):
			closing := f.BlockEnd(i)
			r.fixFunctions(f, i, closing)
			i = closing
		case t.Is(token.Return) && !f.returnsValue(i) && f.isNullReturn(i):
			f.clearReturned(i)
		}
	}
}

func (r simplifiedNullReturn) fixFunctions(f *file, start, end int) {
	for i := start; i < end; i++ {
		if f.At(i).Is(token.Function) {
			open := f.NextOf(i, leftBrace)
			closing := f.BlockEnd(open)
			r.fixRange(f, open, closing)
			i = closing
		}
	}
}

func (f *file) isNullReturn(i int) bool {
	var value strings.Builder
	for i = f.Next(i); f.Has(i) && !f.At(i).In(statementEnds); i = f.Next(i) {
		value.WriteString(f.At(i).Text)
	}
	text := strings.TrimRight(strings.TrimLeft(value.String(), token.TextLeftParen), closeParenText)
	return token.EqualFoldASCII(text, token.TextNull)
}

var (
	functionKeyword = tokens.SetOf(token.Function)
	namedTypes      = tokens.SetOf(token.Identifier, tokens.ArrayTypeHint)
)

// returnsValue tells whether the function around a return declares a type that a value has to be of.
func (f *file) returnsValue(i int) bool {
	for function := f.PrevOf(i, functionKeyword); function != tokens.None; function = f.PrevOf(function, functionKeyword) {
		open := f.NextOf(function, leftBrace)
		if f.BlockEnd(open) < i {
			continue
		}
		if last := f.At(f.Prev(open)); last.In(namedTypes) && last.Text != token.TextVoid {
			return true
		}
		nullable := f.NextOf(function, tokens.SetOf(tokens.NullableType))
		return nullable != tokens.None && nullable < open
	}
	return false
}

func (f *file) clearReturned(i int) {
	for i++; f.Has(i) && !f.At(i).In(statementEnds); i++ {
		t, next := f.At(i), f.At(i+1)
		if t.IsComment() || t.IsWhitespace() &&
			(next.IsComment() || next.Is(token.CloseTag) || f.At(i-1).IsComment() && next.Is(token.Semicolon)) {
			continue
		}
		f.Clear(i)
	}
}
