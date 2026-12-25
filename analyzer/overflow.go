package analyzer

import (
	"iter"
	"math"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// overflow tells of a value typed as an integer whether an operation that made
// it may have left the integer range, which PHP answers with a float.
type overflow uint8

const (
	overflowsTyped overflow = 1 << iota
	overflowsNatively

	inRange       overflow = 0
	overflowsBoth          = overflowsTyped | overflowsNatively
)

func holdsInt(t types.Type) bool {
	for atom := range t.Atoms() {
		if isInt(atom) {
			return true
		}
	}
	return false
}

func (o overflow) of(typ, native types.Type) overflow {
	if o == inRange {
		return o
	}
	if !holdsInt(typ) {
		o &^= overflowsTyped
	}
	if !holdsInt(native) {
		o &^= overflowsNatively
	}
	return o
}

func (a *Analyzer) orOverflown(t types.Type, overflows bool) types.Type {
	if !overflows {
		return t
	}
	return a.arena.Union(t, a.arena.Float())
}

const firstAboveIntegers = -float64(math.MinInt64)

func (a *Analyzer) whichever(t types.Type, overflows bool) iter.Seq[types.Type] {
	return func(yield func(types.Type) bool) {
		if !yield(t) || !overflows {
			return
		}
		if yield(a.arena.FloatRange(types.FloatRange{Min: math.Inf(-1), Max: -firstAboveIntegers})) {
			yield(a.arena.FloatRange(types.FloatRange{Min: firstAboveIntegers, Max: math.Inf(1)}))
		}
	}
}

func (a *Analyzer) related(l, r valued, natively bool, relation func(l, r types.Type) types.Truth) types.Truth {
	left, right, bit := l.typ, r.typ, overflowsTyped
	if natively {
		left, right, bit = a.orMixed(l.native), a.orMixed(r.native), overflowsNatively
	}
	truth := relation(left, right)
	if truth == types.MaybeTruthy || (l.overflows|r.overflows)&bit == 0 {
		return truth
	}
	for x := range a.whichever(left, l.overflows&bit != 0) {
		for y := range a.whichever(right, r.overflows&bit != 0) {
			if relation(x, y) != truth {
				return types.MaybeTruthy
			}
		}
	}
	return truth
}

func (a *Analyzer) withOverflow(v valued) types.Type {
	return a.orOverflown(v.typ, v.overflows&overflowsTyped != 0)
}

func (a *Analyzer) withNativeOverflow(v valued) types.Type {
	return a.orOverflown(v.native, v.overflows&overflowsNatively != 0)
}

func (a *Analyzer) refinedBy(v valued, typed, natively func(types.Type) types.Type) valued {
	t, typedOverflow := a.refinedOverflown(v.typ, v.overflows&overflowsTyped, typed)
	native, nativeOverflow := a.refinedOverflown(v.native, v.overflows&overflowsNatively, natively)
	refined := normalized(t, native)
	refined.overflows = typedOverflow | nativeOverflow
	return refined
}

func (a *Analyzer) refinedOverflown(t types.Type, overflows overflow, derive func(types.Type) types.Type) (types.Type, overflow) {
	derived := derive(t)
	if overflows == inRange || derived.IsNil() {
		return derived, inRange
	}
	left := a.check.Intersect(a.arena, derive(a.arena.Float()), a.arena.Float())
	switch {
	case left.Kind() == types.KindNever:
		return derived, inRange
	case holdsInt(derived):
		return derived, overflows
	}
	return a.arena.Union(derived, left), inRange
}

func (a *Analyzer) intersected(v, known valued) valued {
	t := a.check.Intersect(a.arena, v.typ, known.typ)
	if (v.overflows|known.overflows)&overflowsTyped == 0 {
		return v.learned(t)
	}
	narrowed := overflowsTyped
	if v.certain() {
		narrowed |= overflowsNatively
	}
	left := a.filter(a.check.Intersect(a.arena, a.withOverflow(v), a.withOverflow(known)), isFloat)
	v.overflows &^= narrowed
	switch {
	case left.Kind() == types.KindNever, a.anyOf(t, isFloat):
	case holdsInt(t):
		v.overflows |= narrowed
	default:
		t = a.arena.Union(t, left)
	}
	return v.learned(t)
}

func beyondFloat(integer, float types.Type) bool {
	floats, ranged := float.FloatRange()
	ints := intFloats(integer.Range())
	return ranged && float.Kind() == types.KindFloat && (ints.max < floats.Min || floats.Max < ints.min)
}

func (a *Analyzer) staysInteger(op token.Kind, l, r types.Type) bool {
	if isUnknown(l) || isUnknown(r) {
		return true
	}
	left, right := a.filter(a.asNumber(l), isInt), a.filter(a.asNumber(r), isInt)
	if left.Kind() == types.KindNever || right.Kind() == types.KindNever {
		return true
	}
	if left.NumAtoms()*right.NumAtoms() > types.ScalarsLimit {
		left, right = a.arena.IntRange(bounds(left)), a.arena.IntRange(bounds(right))
	}
	for x := range left.Atoms() {
		for y := range right.Atoms() {
			if !rangesStayInteger(op, extent(x), extent(y)) {
				return false
			}
		}
	}
	return true
}

func extent(integer types.Type) types.Range {
	r := integer.Range()
	if !r.HasMin {
		r.Min = math.MinInt64
	}
	if !r.HasMax {
		r.Max = math.MaxInt64
	}
	return r
}

func rangesStayInteger(op token.Kind, x, y types.Range) bool {
	fits := func(l, r int64) bool {
		_, ok := checkedIntOp(op, l, r)
		return ok
	}
	switch op {
	case token.Plus:
		return fits(x.Min, y.Min) && fits(x.Max, y.Max)
	case token.Minus:
		return fits(x.Min, y.Max) && fits(x.Max, y.Min)
	case token.Asterisk:
		return fits(x.Min, y.Min) && fits(x.Min, y.Max) && fits(x.Max, y.Min) && fits(x.Max, y.Max)
	case token.Pow:
		_, low := powChecked(x.Min, y.Max)
		_, high := powChecked(x.Max, y.Max)
		return y.Min >= 0 && low && high
	case token.Slash:
		return x.Min > math.MinInt64 || y.Min > -1 || y.Max < -1
	}
	return true
}

func (a *Analyzer) operationOverflows(op token.Kind, l, r valued) overflow {
	switch op {
	case token.Plus, token.Minus, token.Asterisk, token.Pow, token.Slash:
	default:
		return inRange
	}
	overflows := l.overflows | r.overflows
	if overflows&overflowsTyped == 0 && !a.staysInteger(op, l.typ, r.typ) {
		overflows |= overflowsTyped
	}
	switch {
	case overflows&overflowsNatively != 0:
	case l.certain() && r.certain():
		if overflows&overflowsTyped != 0 {
			overflows |= overflowsNatively
		}
	case !a.staysInteger(op, l.native, r.native):
		overflows |= overflowsNatively
	}
	return overflows
}

func (a *Analyzer) stepOverflows(op token.Kind, v valued) overflow {
	return a.operationOverflows(stepOperator(op), v, certain(a.arena.IntLit(1)))
}

func (a *Analyzer) overflowsOf(e ast.Expr, mark int) overflow {
	switch e.Kind() {
	case ast.KindAssign:
		return a.evaluated(ast.Narrow[ast.Assign](e).Value(), mark).overflows
	case ast.KindPostfix:
		return a.evaluated(ast.Narrow[ast.Postfix](e).Operand(), mark).overflows
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](e)
		operand := a.evaluated(u.Operand(), mark)
		switch u.Op() {
		case token.Plus:
			return operand.overflows
		case token.Minus:
			return a.operationOverflows(token.Minus, certain(a.arena.IntLit(0)), operand)
		case token.Increment, token.Decrement:
			return a.stepOverflows(u.Op(), operand)
		}
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](e)
		l, r := a.evaluated(b.Left(), mark), a.evaluated(b.Right(), mark)
		if b.Op().Canonical() == token.Coalesce {
			return l.overflows | r.overflows
		}
		return a.operationOverflows(b.Op().Canonical(), l, r)
	}
	return inRange
}

func (a *Analyzer) letsOverflowIn(native types.Type) bool {
	return native.IsNil() || !a.allOf(native, isInt)
}

func (a *Analyzer) testedArgument(conditional types.Type, name string, s conditionSubjects) types.Type {
	for n := s.narrowed; n != nil; n = n.outer {
		if n.name == name {
			return n.typ
		}
	}
	given := a.argumentOf(name, s.c, s.matched)
	if !a.allOf(conditional.Then(), isBoolean) || !a.allOf(conditional.Else(), isBoolean) {
		return given
	}
	for i := range s.matched {
		if m := &s.matched[i]; m.param.name == name {
			return a.orOverflown(given, m.arg.overflows&overflowsTyped != 0 && a.letsOverflowIn(m.param.native))
		}
	}
	return given
}
