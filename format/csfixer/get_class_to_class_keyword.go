package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type getClassToClassKeyword struct{ onAll }

func (getClassToClassKeyword) fix(f *file) {
	if f.Version < token.PHP80 {
		return
	}
	var keywords []tokens.Slice
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).IsWord(token.Identifier, valueGetClass) || !f.IsGlobalCall(i) {
			continue
		}
		open := f.Next(i)
		variable := f.onlyVariable(open)
		if variable == tokens.None {
			continue
		}
		keywords = append(keywords, tokens.Slice{Index: i, Tokens: []tokens.Token{f.At(variable), tokens.Of(token.DoubleColon), classConstant}})
		f.clearParentheses(open)
		f.clearQualifier(i)
		f.Clear(i)
	}
	f.InsertAll(keywords)
}

// onlyVariable gives the place of the variable that is the only argument of a call, or None. It is not
// $this, for which there is another rule.
func (f *file) onlyVariable(open int) int {
	variable := f.Next(open)
	for f.At(variable).Is(token.LeftParen) {
		variable = f.Next(variable)
	}
	if t := f.At(variable); !t.Is(token.Variable) || t.IsWord(token.Variable, thisVariable) {
		return tokens.None
	}
	end := f.BlockEnd(open)
	for i := f.Next(variable); i < end; i = f.Next(i) {
		if !f.At(i).Is(token.RightParen) {
			return tokens.None
		}
	}
	return variable
}
