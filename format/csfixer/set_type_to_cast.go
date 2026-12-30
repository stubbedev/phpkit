package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const functionSettype = "settype"

type setTypeToCast struct{ onAll }

var (
	beforeSettype = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.OpenTag)
	floatCast     = castTo(token.FloatCast, token.TextFloat)
	boolCast      = castTo(token.BoolCast, token.TextBool)
	intCast       = castTo(token.IntCast, token.TextInt)
	settypeCasts  = map[string]tokens.Token{
		token.TextArray:   castTo(token.ArrayCast, token.TextArray),
		token.TextBool:    boolCast,
		token.TextBoolean: boolCast,
		token.TextDouble:  floatCast,
		token.TextFloat:   floatCast,
		token.TextInt:     intCast,
		token.TextInteger: intCast,
		token.TextObject:  castTo(token.ObjectCast, token.TextObject),
		token.TextString:  castTo(token.StringCast, token.TextString),
	}
)

func (setTypeToCast) fix(f *file) {
	type call struct{ name, open, end int }
	var calls []call
	for i := 1; i < f.Len(); i++ {
		name, open, end, found := f.FindCall(functionSettype, i, f.Len())
		if !found {
			break
		}
		calls = append(calls, call{name, open, end})
		i = open
	}
	for _, c := range slices.Backward(calls) {
		if f.At(f.Prev(c.name)).In(beforeSettype) {
			f.settypeToCast(c.name, c.open, c.end)
		}
	}
}

func (f *file) settypeToCast(name, open, end int) {
	arguments := f.Arguments(open, end)
	if len(arguments) != 2 {
		return
	}
	at := f.Next(open)
	comma := f.Next(at)
	typed := f.Next(comma)
	variable, to := f.At(at), f.At(typed)
	if !variable.Is(token.Variable) || !f.At(comma).Is(token.Comma) || !to.Is(token.ConstantString) || f.Next(typed) < arguments[1].End {
		return
	}
	var value []tokens.Token
	switch name := token.ToLowerASCII(strings.Trim(to.Text, token.TextQuotes)); name {
	case token.TextNull:
		value = []tokens.Token{tokens.Name(token.TextNull)}
	default:
		cast, ok := settypeCasts[name]
		if !ok {
			return
		}
		value = []tokens.Token{cast, tokens.Space(oneSpace), variable}
	}
	f.ClearMerging(end)
	if last := f.Prev(end); f.At(last).Is(token.Comma) {
		f.ClearMerging(last)
	}
	for _, i := range [...]int{typed, comma, at, open} {
		f.ClearMerging(i)
	}
	f.Clear(name)
	assignment := append([]tokens.Token{variable, tokens.Space(oneSpace), tokens.Of(token.Equals), tokens.Space(oneSpace)}, value...)
	f.Insert(name, assignment...)
	f.RemoveSpaceAfter(name+len(assignment)-1, tokens.Blanks)
}

// castTo gives the token of a cast to a type.
func castTo(kind token.Kind, name string) tokens.Token {
	return tokens.Token{Kind: kind, Text: token.TextLeftParen + name + token.TextRightParen}
}
