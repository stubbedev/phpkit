package mago

import "github.com/stubbedev/phpkit/token"

func isMultiplicative(k token.Kind) bool {
	return k == token.Asterisk || k == token.Slash || k == token.Percent
}

func isArithmetic(k token.Kind) bool {
	return isMultiplicative(k) || k == token.Plus || k == token.Minus || k == token.Pow
}

func isShift(k token.Kind) bool { return k == token.ShiftLeft || k == token.ShiftRight }

func isBitwise(k token.Kind) bool {
	return isShift(k) || k == token.Ampersand || k == token.BitwiseOr || k == token.BitwiseXor
}

// isComparison holds for the operators of equality too.
func isComparison(k token.Kind) bool {
	switch k {
	case token.IsEqual, token.IsNotEqual, token.IsIdentical, token.IsNotIdentical, token.Spaceship, token.LessThan,
		token.IsSmallerOrEqual, token.GreaterThan, token.IsGreaterOrEqual:
		return true
	default:
		return false
	}
}

// isWordOperator holds for and, or and xor, which bind looser than an assignment.
func isWordOperator(k token.Kind) bool { return k == token.And || k == token.Or || k == token.Xor }

func isLogical(k token.Kind) bool {
	return isWordOperator(k) || k == token.BooleanAnd || k == token.BooleanOr
}
