package analyzer

import (
	"math"

	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const calculateScalarsLimit = 128

type floatInterval struct {
	min, max float64
	infinite bool
}

type numberSet struct {
	ints   []types.Range
	floats []floatInterval
	nan    bool
}

func numbersOf(t types.Type) numberSet {
	var n numberSet
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindIntLit, types.KindInt:
			n.ints = append(n.ints, atom.Range())
		case types.KindFloatLit:
			if v := atom.FloatValue(); math.IsNaN(v) {
				n.nan = true
			} else {
				n.floats = append(n.floats, floatInterval{min: v, max: v, infinite: true})
			}
		case types.KindFloat:
			r, ranged := atom.FloatRange()
			if !ranged {
				r, n.nan = types.FloatRange{Min: math.Inf(-1), Max: math.Inf(1)}, true
			}
			n.floats = append(n.floats, floatInterval{min: r.Min, max: r.Max, infinite: true})
		}
	}
	return n
}

func (n numberSet) members() int {
	count := len(n.ints) + len(n.floats)
	if n.nan {
		count++
	}
	return count
}

func (n numberSet) empty() bool { return n.members() == 0 }

func (n numberSet) hasFloatRange() bool {
	for _, f := range n.floats {
		if f.min < f.max && !(n.nan && math.IsInf(f.min, -1) && math.IsInf(f.max, 1)) {
			return true
		}
	}
	return false
}

func (n numberSet) hull() numberSet {
	out := numberSet{nan: n.nan}
	if len(n.ints) > 0 {
		h := n.ints[0]
		for _, r := range n.ints[1:] {
			h.Min, h.HasMin = min(h.Min, r.Min), h.HasMin && r.HasMin
			h.Max, h.HasMax = max(h.Max, r.Max), h.HasMax && r.HasMax
		}
		out.ints = []types.Range{h}
	}
	if len(n.floats) > 0 {
		h := n.floats[0]
		for _, f := range n.floats[1:] {
			h.min, h.max = min(h.min, f.min), max(h.max, f.max)
		}
		out.floats = []floatInterval{h}
	}
	return out
}

func intFloats(r types.Range) floatInterval {
	f := floatInterval{min: math.Inf(-1), max: math.Inf(1)}
	if r.HasMin {
		f.min = float64(r.Min)
	}
	if r.HasMax {
		f.max = float64(r.Max)
	}
	return f
}

func integerDivisors(f floatInterval) []floatInterval {
	if f.min > 0 || f.max < 0 {
		return []floatInterval{f}
	}
	var out []floatInterval
	if f.min < 0 {
		out = append(out, floatInterval{min: f.min, max: -1})
	}
	out = append(out, floatInterval{})
	if f.max > 0 {
		out = append(out, floatInterval{min: 1, max: f.max})
	}
	return out
}

func (a *Analyzer) floatArithmetic(op token.Kind, l, r types.Type) types.Type {
	left, right := numbersOf(l), numbersOf(r)
	if left.members()*right.members() > calculateScalarsLimit {
		left, right = left.hull(), right.hull()
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for _, li := range left.ints {
		for _, rf := range right.floats {
			a.typeBuf = a.calculateFloats(op, intFloats(li), rf, a.typeBuf)
		}
	}
	for _, lf := range left.floats {
		for _, ri := range right.ints {
			divisors := []floatInterval{intFloats(ri)}
			if op == token.Slash {
				divisors = integerDivisors(divisors[0])
			}
			for _, d := range divisors {
				a.typeBuf = a.calculateFloats(op, lf, d, a.typeBuf)
			}
		}
		for _, rf := range right.floats {
			a.typeBuf = a.calculateFloats(op, lf, rf, a.typeBuf)
		}
	}
	if left.nan && !right.empty() || right.nan && !left.empty() {
		a.typeBuf = append(a.typeBuf, a.arena.FloatLit(math.NaN()))
	}
	if len(a.typeBuf) == mark {
		return a.arena.Never()
	}
	floats := a.arena.Union(a.typeBuf[mark:]...)
	if r, ranged := floats.FloatRange(); ranged && !left.hasFloatRange() && !right.hasFloatRange() && math.IsInf(r.Min, -1) && math.IsInf(r.Max, 1) {
		return a.arena.Float()
	}
	return floats
}

func (a *Analyzer) calculateFloats(op token.Kind, left, right floatInterval, dst []types.Type) []types.Type {
	ar := a.arena
	leftZero := left.min <= 0 && left.max >= 0
	rightZero := right.min <= 0 && right.max >= 0
	leftNegative := left.infinite && math.IsInf(left.min, -1)
	leftPositive := left.infinite && math.IsInf(left.max, 1)
	rightNegative := right.infinite && math.IsInf(right.min, -1)
	rightPositive := right.infinite && math.IsInf(right.max, 1)
	leftInfinite, rightInfinite := leftNegative || leftPositive, rightNegative || rightPositive
	var spans [2]floatInterval
	divisors := append(spans[:0], right)
	var nan bool
	switch op {
	case token.Plus:
		nan = leftPositive && rightNegative || leftNegative && rightPositive
	case token.Minus:
		nan = leftPositive && rightPositive || leftNegative && rightNegative
	case token.Asterisk:
		nan = leftZero && rightInfinite || rightZero && leftInfinite
	default:
		nan = leftInfinite && rightInfinite
		if rightZero {
			divisors = divisors[:0]
			if right.min < 0 {
				divisors = append(divisors, floatInterval{min: right.min, max: -math.SmallestNonzeroFloat64})
			}
			if right.max > 0 {
				divisors = append(divisors, floatInterval{min: math.SmallestNonzeroFloat64, max: right.max})
			}
			if a.cb.Version() < token.PHP80 {
				nan = nan || leftZero
				if left.min < 0 || left.max > 0 {
					dst = append(dst, ar.FloatRange(types.FloatRange{Min: math.Inf(-1), Max: math.Inf(1)}))
				}
			}
		}
	}
	for _, d := range divisors {
		low, high, found := math.Inf(1), math.Inf(-1), false
		for _, x := range [...]float64{left.min, left.max} {
			for _, y := range [...]float64{d.min, d.max} {
				if corner := calculateFloat(op, x, y); !math.IsNaN(corner) {
					low, high, found = min(low, corner), max(high, corner), true
					continue
				}
				for _, xv := range innerNeighbours(x, left.min, left.max) {
					for _, yv := range innerNeighbours(y, d.min, d.max) {
						if corner := calculateFloat(op, xv, yv); !math.IsNaN(corner) {
							low, high, found = min(low, corner), max(high, corner), true
						}
					}
				}
			}
		}
		if found {
			dst = append(dst, ar.FloatRange(types.FloatRange{Min: low, Max: high}))
		}
	}
	if nan {
		dst = append(dst, ar.FloatLit(math.NaN()))
	}
	return dst
}

func calculateFloat(op token.Kind, x, y float64) float64 {
	switch op {
	case token.Plus:
		return x + y
	case token.Minus:
		return x - y
	case token.Asterisk:
		return x * y
	}
	return x / y
}

func innerNeighbours(bound, low, high float64) []float64 {
	switch {
	case low == high:
	case math.IsInf(bound, 1):
		return []float64{bound, math.MaxFloat64}
	case math.IsInf(bound, -1):
		return []float64{bound, -math.MaxFloat64}
	case bound == 0 && bound == low:
		return []float64{bound, math.SmallestNonzeroFloat64}
	case bound == 0:
		return []float64{bound, -math.SmallestNonzeroFloat64}
	}
	return []float64{bound}
}

func (a *Analyzer) negatedFloats(t types.Type) types.Type {
	ar := a.arena
	n := numbersOf(t)
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for _, f := range n.floats {
		switch {
		case n.nan && math.IsInf(f.min, -1) && math.IsInf(f.max, 1):
			return ar.Float()
		case f.min == f.max:
			a.typeBuf = append(a.typeBuf, ar.FloatLit(-f.min))
		default:
			a.typeBuf = append(a.typeBuf, ar.FloatRange(types.FloatRange{Min: -f.max, Max: -f.min}))
		}
	}
	if n.nan {
		a.typeBuf = append(a.typeBuf, ar.FloatLit(math.NaN()))
	}
	return ar.Union(a.typeBuf[mark:]...)
}
