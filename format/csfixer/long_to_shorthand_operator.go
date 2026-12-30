package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type longToShorthandOperator struct{ onAny }

var (
	shorthandOf = map[token.Kind]token.Kind{
		token.Plus:                              token.PlusEqual,
		token.Minus:                             token.MinusEqual,
		token.Asterisk:                          token.MulEqual,
		token.Slash:                             token.DivEqual,
		token.Ampersand:                         token.AndEqual,
		token.AmpersandFollowedByVarOrVararg:    token.AndEqual,
		token.AmpersandNotFollowedByVarOrVararg: token.AndEqual,
		token.Dot:                               token.ConcatEqual,
		token.Percent:                           token.ModEqual,
		token.BitwiseOr:                         token.OrEqual,
		token.BitwiseXor:                        token.XorEqual,
	}
	longOperators = func() (all tokens.Set) {
		for operator := range shorthandOf {
			all = all.With(operator)
		}
		return all
	}()
	bindsLooser = tokens.SetOf(token.Question, token.InstanceOf)
)

func (longToShorthandOperator) fix(f *file) {
	f.shortenAssignments(shorthandAssignment)
}

// shorthandAssignment takes only an operator that is the last one of its expression.
func shorthandAssignment(f *file, i int) (token.Kind, bool) {
	kind, ok := shorthandOf[f.At(i).Kind]
	return kind, ok && f.isLastOperator(i)
}

func (f *file) isLastOperator(i int) bool {
	for i = f.Next(i); i != tokens.None; i = f.Next(i) {
		t := f.At(i)
		switch {
		case t.In(statementEnds), t.ClosesBlock():
			return true
		case t.In(bindsLooser), f.IsBinary(i):
			return false
		case t.OpensBlock():
			i = f.BlockEnd(i)
		}
	}
	return false
}
