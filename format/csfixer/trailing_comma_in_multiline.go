package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type trailingCommaInMultiline struct {
	onAny
	afterHeredoc                                          bool
	arrays, arguments, parameters, matches, destructuring bool
}

var (
	listOpens    = tokens.SetOf(token.Array, tokens.ArrayBracketOpen, token.LeftParen, tokens.DestructuringOpen)
	calledBefore = tokens.SetOf(token.RightBracket, token.Class, token.Identifier, token.Variable, token.Static,
		token.Isset, token.Unset)
	noCommaAfter = tokens.SetOf(token.Comma, tokens.FirstClassCallable)
)

func newTrailingCommaInMultiline(o *options) fixer {
	elements := o.texts(optionElements, []string{valueArrays},
		[]string{valueArrayDestructuring, valueArguments, valueArrays, valueParameters, valueMatch})
	return trailingCommaInMultiline{
		onAny:         onAny(listOpens),
		afterHeredoc:  o.flag(optionAfterHeredoc, false),
		arrays:        slices.Contains(elements, valueArrays),
		arguments:     slices.Contains(elements, valueArguments),
		parameters:    slices.Contains(elements, valueParameters),
		matches:       slices.Contains(elements, valueMatch),
		destructuring: slices.Contains(elements, valueArrayDestructuring),
	}
}

func (r trailingCommaInMultiline) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if open := r.listAt(f, i); open != tokens.None {
			r.addComma(f, open)
		}
	}
}

// listAt gives where the list opens that the token at a place starts, or None when it starts none
// that the rule is for.
func (r trailingCommaInMultiline) listAt(f *file, i int) int {
	wanted := false
	switch f.At(i).Kind {
	case tokens.DestructuringOpen:
		wanted = r.destructuring
	case tokens.ArrayBracketOpen:
		wanted = r.arrays
	case token.LeftParen:
		before := f.Prev(i)
		if r.matches && f.Version >= token.PHP80 && f.At(before).Is(token.Match) {
			return f.NextOf(i, leftBrace)
		}
		wanted = r.wantsParenthesesAfter(f, before)
	}
	if wanted {
		return i
	}
	return tokens.None
}

func (r trailingCommaInMultiline) wantsParenthesesAfter(f *file, i int) bool {
	declares := f.At(f.Prev(i)).Is(token.Function)
	switch t := f.At(i); {
	case t.Is(token.Array):
		return r.arrays
	case t.Is(token.List):
		return r.destructuring || r.arguments
	case t.In(tokens.Functions), t.Is(token.Identifier) && declares:
		return r.parameters && f.Version >= token.PHP80
	default:
		return r.arguments && t.In(calledBefore) && !declares
	}
}

func (r trailingCommaInMultiline) addComma(f *file, open int) {
	if !f.IsBlockMultiLine(open) {
		return
	}
	end := f.BlockEnd(open)
	last := f.Prev(end)
	if last == open || !f.HasNewline(last, end) || f.At(last).In(noCommaAfter) ||
		f.At(last).Is(token.EndHeredoc) && !r.afterHeredoc {
		return
	}
	f.Insert(last+1, tokens.Of(token.Comma))
	if t := f.At(end); !t.IsComment() && !t.IsWhitespace() {
		f.EnsureSpaceAt(end, 1, oneSpace)
	}
}
