package syntax

import (
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// Operators are those that the extensions of an application add between two operands.
type Operators []Operator

// Operator is what one BinaryOperatorExpressionParser of an extension says.
type Operator struct {
	Text string
	// Class is that of the node, by which an operator is one of PHP.
	Class      string
	Precedence int
	Right      bool
}

const (
	classAnd        = `Twig\Node\Expression\Binary\AndBinary`
	classOr         = `Twig\Node\Expression\Binary\OrBinary`
	classXor        = `Twig\Node\Expression\Binary\XorBinary`
	classEqual      = `Twig\Node\Expression\Binary\EqualBinary`
	classNotEqual   = `Twig\Node\Expression\Binary\NotEqualBinary`
	classSame       = `Twig\Node\Expression\Binary\SameAsBinary`
	classNotSame    = `Twig\Node\Expression\Binary\NotSameAsBinary`
	classConcat     = `Twig\Node\Expression\Binary\ConcatBinary`
	classBitwiseAnd = `Twig\Node\Expression\Binary\BitwiseAndBinary`
	classBitwiseOr  = `Twig\Node\Expression\Binary\BitwiseOrBinary`
	classBitwiseXor = `Twig\Node\Expression\Binary\BitwiseXorBinary`
)

var classes = map[string]token.Kind{
	classAnd: token.BooleanAnd, classOr: token.BooleanOr, classXor: token.Xor, classEqual: token.IsEqual, classNotEqual: token.IsNotEqual, classSame: token.IsIdentical, classNotSame: token.IsNotIdentical,
	classConcat: token.Dot, classBitwiseAnd: token.AmpersandNotFollowedByVarOrVararg, classBitwiseOr: token.BitwiseOr, classBitwiseXor: token.BitwiseXor,
}

// at gives the operator that code begins with, the longest of them, and its length.
func (all Operators) at(code string) (operator, int) {
	var found operator
	longest := 0
	for _, one := range all {
		length := 0
		if one.Text != token.TextNone && lexer.IsLabelChar(one.Text[0]) {
			length = phrase(code, one.Text)
		} else if strings.HasPrefix(code, one.Text) {
			length = len(one.Text)
		}
		if length <= longest {
			continue
		}
		kind, known := classes[one.Class]
		if !known {
			kind = token.Identifier
		}
		found, longest = operator{kind: kind, binds: one.Precedence, right: one.Right}, length
	}
	return found, longest
}
