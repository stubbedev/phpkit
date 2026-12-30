package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type strictParam struct{ onKind }

// strictCall is what a function needs to compare strictly: as many arguments as have no value that
// could be put in, and the values of those after them.
type strictCall struct {
	needed int
	values [][]tokens.Token
}

var (
	strictFlag  = []tokens.Token{tokens.Name(token.TextTrue)}
	strictCalls = map[string]strictCall{
		functionArrayKeys:    {needed: 2, values: [][]tokens.Token{strictFlag}},
		functionArraySearch:  {needed: 2, values: [][]tokens.Token{strictFlag}},
		functionBase64Decode: {needed: 1, values: [][]tokens.Token{strictFlag}},
		functionInArray:      {needed: 2, values: [][]tokens.Token{strictFlag}},
		functionMbDetectEncoding: {needed: 1, values: [][]tokens.Token{
			{tokens.Name(functionMbDetectOrder), tokens.Of(token.LeftParen), tokens.Of(token.RightParen)},
			strictFlag,
		}},
	}
	argumentBlocks = tokens.SetOf(token.LeftParen, tokens.ArrayBracketOpen)
)

func (strictParam) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.Identifier) || !f.At(f.Next(i)).Is(token.LeftParen) {
			continue
		}
		if call, ok := strictCalls[token.ToLowerASCII(f.At(i).Text)]; ok && f.IsGlobalCall(i) {
			f.addArguments(f.Next(i), call)
		}
	}
}

func (f *file) addArguments(open int, call strictCall) {
	end := f.BlockEnd(open)
	given := f.countValues(open, end) - call.needed
	if given < 0 || given >= len(call.values) {
		return
	}
	var added []tokens.Token
	for _, value := range call.values[given:] {
		added = append(added, tokens.Of(token.Comma), tokens.Space(oneSpace))
		added = append(added, value...)
	}
	last := f.Prev(end)
	if f.At(last).Is(token.Comma) {
		added = append(slices.Delete(added, 0, 1), tokens.Of(token.Comma))
	}
	f.Insert(last+1, added...)
}

// countValues counts what commas separate, also those within braces.
func (f *file) countValues(open, end int) int {
	n := 0
	expected := true
	for i := open + 1; i < end; i++ {
		t := f.At(i)
		if expected && !t.IsWhitespace() && !t.IsComment() {
			n++
			expected = false
		}
		if t.In(argumentBlocks) {
			i = f.BlockEnd(i)
		} else if t.Is(token.Comma) {
			expected = true
		}
	}
	return n
}
