package tree

import "github.com/stubbedev/phpkit/token"

// Precedence is how tight an operator binds, in the order of mago, from the loosest to the tightest.
type Precedence uint8

const (
	BindLowest Precedence = iota
	BindKeyOr
	BindKeyXor
	BindKeyAnd
	BindPrint
	BindYield
	BindYieldFrom
	BindAssignment
	BindConditional
	BindCoalesce
	BindOr
	BindAnd
	BindBitwiseOr
	BindBitwiseXor
	BindBitwiseAnd
	BindEquality
	BindComparison
	BindPipe
	BindConcatenation
	BindShift
	BindAddition
	BindMultiplication
	BindUnary
	BindInstanceOf
	BindCast
	BindPower
	BindClone
	BindStep
	BindReference
	BindCall
	BindNew
	BindIndex
	BindAccess
	BindHighest
)

var infix = [token.NumKinds]Precedence{
	token.Pow:              BindPower,
	token.InstanceOf:       BindInstanceOf,
	token.Asterisk:         BindMultiplication,
	token.Slash:            BindMultiplication,
	token.Percent:          BindMultiplication,
	token.Plus:             BindAddition,
	token.Minus:            BindAddition,
	token.ShiftLeft:        BindShift,
	token.ShiftRight:       BindShift,
	token.Dot:              BindConcatenation,
	token.Pipe:             BindPipe,
	token.LessThan:         BindComparison,
	token.IsSmallerOrEqual: BindComparison,
	token.GreaterThan:      BindComparison,
	token.IsGreaterOrEqual: BindComparison,
	token.IsEqual:          BindEquality,
	token.IsNotEqual:       BindEquality,
	token.IsIdentical:      BindEquality,
	token.IsNotIdentical:   BindEquality,
	token.Spaceship:        BindEquality,
	token.Ampersand:        BindBitwiseAnd,
	token.BitwiseXor:       BindBitwiseXor,
	token.BitwiseOr:        BindBitwiseOr,
	token.BooleanAnd:       BindAnd,
	token.BooleanOr:        BindOr,
	token.Coalesce:         BindCoalesce,
	token.Question:         BindConditional,
	token.Equals:           BindAssignment,
	token.PlusEqual:        BindAssignment,
	token.MinusEqual:       BindAssignment,
	token.MulEqual:         BindAssignment,
	token.DivEqual:         BindAssignment,
	token.ConcatEqual:      BindAssignment,
	token.ModEqual:         BindAssignment,
	token.AndEqual:         BindAssignment,
	token.OrEqual:          BindAssignment,
	token.XorEqual:         BindAssignment,
	token.ShiftLeftEqual:   BindAssignment,
	token.ShiftRightEqual:  BindAssignment,
	token.CoalesceEqual:    BindAssignment,
	token.PowEqual:         BindAssignment,
	token.And:              BindKeyAnd,
	token.Xor:              BindKeyXor,
	token.Or:               BindKeyOr,
}

var postfix = [token.NumKinds]Precedence{
	token.Increment:              BindStep,
	token.Decrement:              BindStep,
	token.LeftParen:              BindCall,
	token.LeftBracket:            BindIndex,
	token.LeftBrace:              BindIndex,
	token.ObjectOperator:         BindAccess,
	token.NullsafeObjectOperator: BindAccess,
	token.DoubleColon:            BindAccess,
}

// Associativity is how operators of the same precedence group.
type Associativity uint8

const (
	NonAssociative Associativity = iota
	LeftAssociative
	RightAssociative
)

func (p Precedence) Associativity() Associativity {
	switch p {
	case BindMultiplication, BindAddition, BindConcatenation, BindShift, BindBitwiseAnd, BindBitwiseOr, BindBitwiseXor,
		BindAnd, BindOr, BindKeyAnd, BindKeyXor, BindKeyOr, BindPipe, BindConditional, BindAccess:
		return LeftAssociative
	case BindPower, BindCoalesce, BindAssignment, BindUnary, BindNew:
		return RightAssociative
	default:
		return NonAssociative
	}
}

// InfixPrecedence is that of an operator between two operands, and BindLowest for any other token.
func InfixPrecedence(k token.Kind) Precedence { return infix[k] }

// PrefixPrecedence is that of an operator before its operand.
func PrefixPrecedence(k token.Kind) Precedence {
	switch k {
	case token.Ampersand:
		return BindReference
	case token.Increment, token.Decrement:
		return BindStep
	case token.Bang:
		return BindUnary
	}
	return BindCast
}
