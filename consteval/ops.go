package consteval

import (
	"math"

	"github.com/stubbedev/phpkit/token"
)

type logicOp uint8

const (
	logicAnd logicOp = iota
	logicOr
	logicXor
)

func (op logicOp) decidedBy(operand bool) bool {
	return op == logicAnd && !operand || op == logicOr && operand
}

var logicOps = map[token.Kind]logicOp{
	token.BooleanAnd: logicAnd, token.And: logicAnd,
	token.BooleanOr: logicOr, token.Or: logicOr,
	token.Xor: logicXor,
}

var binaryOps = [token.NumKinds]func(left, right Value) Value{
	token.IsIdentical:      relation(identical, true),
	token.IsNotIdentical:   relation(identical, false),
	token.IsEqual:          relation(LooselyEqual, true),
	token.IsNotEqual:       relation(LooselyEqual, false),
	token.LessThan:         ordered(func(order int) bool { return order < 0 }),
	token.GreaterThan:      ordered(func(order int) bool { return order > 0 }),
	token.IsSmallerOrEqual: ordered(func(order int) bool { return order <= 0 }),
	token.IsGreaterOrEqual: ordered(func(order int) bool { return order >= 0 }),
	token.Plus:             func(l, r Value) Value { return arithmetic(l, r, addInt, addFloat) },
	token.Minus:            func(l, r Value) Value { return arithmetic(l, r, subtractInt, subtractFloat) },
	token.Asterisk:         multiply,
	token.Slash:            divide,
	token.Percent: integerOp(func(l, r int64) Value {
		if r == 0 {
			return UnknownValue()
		}
		return IntValue(l % r)
	}),
	token.BitwiseOr:                         integerOp(func(l, r int64) Value { return IntValue(l | r) }),
	token.AmpersandNotFollowedByVarOrVararg: integerOp(func(l, r int64) Value { return IntValue(l & r) }),
	token.AmpersandFollowedByVarOrVararg:    integerOp(func(l, r int64) Value { return IntValue(l & r) }),
	token.BitwiseXor:                        integerOp(func(l, r int64) Value { return IntValue(l ^ r) }),
}

var unaryOps = [token.NumKinds]func(Value) Value{
	token.Bang: func(v Value) Value {
		b, known := v.BoolCast()
		return boolOrUnknown(!b, known)
	},
	token.Minus: func(v Value) Value { return multiply(IntValue(-1), v) },
	token.Plus: func(v Value) Value {
		n, ok := v.arithmetic()
		if !ok {
			return UnknownValue()
		}
		return n
	},
	token.Tilde: func(v Value) Value {
		if v.kind != Int {
			return UnknownValue()
		}
		return IntValue(^v.num)
	},
}

var casts = [token.NumKinds]func(Value) Value{
	token.StringCast: scalarCast(func(v Value) Value {
		s, _ := v.StringCast()
		return StringValue(s)
	}),
	token.IntCast:   scalarCast(func(v Value) Value { return IntValue(v.IntCast()) }),
	token.FloatCast: scalarCast(func(v Value) Value { return FloatValue(v.FloatCast()) }),
	token.BoolCast:  func(v Value) Value { return boolOrUnknown(v.BoolCast()) },
	token.ArrayCast: castToArray,
}

func scalarCast(convert func(Value) Value) func(Value) Value {
	return func(v Value) Value {
		if !v.scalar() {
			return UnknownValue()
		}
		return convert(v)
	}
}

func relation(test func(left, right Value) (bool, bool), want bool) func(left, right Value) Value {
	return func(left, right Value) Value {
		result, known := test(left, right)
		return boolOrUnknown(result == want, known)
	}
}

func ordered(accept func(order int) bool) func(left, right Value) Value {
	return func(left, right Value) Value {
		order, known := looseCompare(left, right)
		return boolOrUnknown(accept(order), known)
	}
}

func arithmetic(left, right Value, intOp func(l, r int64) (int64, bool), floatOp func(l, r float64) float64) Value {
	l, leftNumeric := left.arithmetic()
	r, rightNumeric := right.arithmetic()
	if !leftNumeric || !rightNumeric {
		return UnknownValue()
	}
	if l.kind == Int && r.kind == Int {
		if result, exact := intOp(l.num, r.num); exact {
			return IntValue(result)
		}
	}
	return FloatValue(floatOp(l.FloatCast(), r.FloatCast()))
}

func integerOp(apply func(l, r int64) Value) func(left, right Value) Value {
	return func(left, right Value) Value {
		l, leftNumeric := left.arithmetic()
		r, rightNumeric := right.arithmetic()
		if !leftNumeric || !rightNumeric || left.kind == String && right.kind == String {
			return UnknownValue()
		}
		return apply(l.IntCast(), r.IntCast())
	}
}

func multiply(left, right Value) Value { return arithmetic(left, right, multiplyInt, multiplyFloat) }

func divide(left, right Value) Value {
	if divisor, ok := right.arithmetic(); ok && divisor.FloatCast() == 0 {
		return UnknownValue()
	}
	return arithmetic(left, right, divideInt, divideFloat)
}

func addInt(l, r int64) (int64, bool) {
	sum := l + r
	return sum, (sum > l) == (r > 0)
}

func subtractInt(l, r int64) (int64, bool) {
	diff := l - r
	return diff, (diff < l) == (r > 0)
}

func multiplyInt(l, r int64) (int64, bool) {
	if l == 0 || r == 0 {
		return 0, true
	}
	product := l * r
	negatesMin := l == -1 && r == math.MinInt64 || r == -1 && l == math.MinInt64
	return product, product/r == l && !negatesMin
}

func divideInt(l, r int64) (int64, bool) {
	if l == math.MinInt64 && r == -1 {
		return 0, false
	}
	return l / r, l%r == 0
}

func addFloat(l, r float64) float64 { return l + r }

func subtractFloat(l, r float64) float64 { return l - r }

func multiplyFloat(l, r float64) float64 { return l * r }

func divideFloat(l, r float64) float64 { return l / r }
