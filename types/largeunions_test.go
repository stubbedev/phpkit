package types_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	atOnceCases = "atonce.txt"
	largeRounds = 300
	largeFrom   = 30
	largeAtoms  = 150
	largeValues = 50
	stepAtoms   = 400
	stepSlack   = 40
	manyShared  = 100
	fewShared   = 40
	fewCases    = 20

	relatesJoined = "joining them"
	relatesAdded  = "adding one"
	relatesLeft   = "taking one out"
	relatesShared = "sharing all but one"

	errLargeHolds    = "%s holds %s: %t, want %t"
	errLargeApart    = "%s and %s are apart: %t, want %t"
	errLargeLeft     = "%s without %s is %s, which holds %s: %t, want %t"
	errLargeShared   = "%s and %s share %s, which holds %s: %t, want %t"
	errLargeWidened  = "%s is left, want %s"
	errLargeMeant    = "%s of a benevolent union is not benevolent"
	errLargeKnown    = "%s was joined with %s, though it lacks %s"
	errLargeOrder    = "%s has %s before %s"
	errLargeSteps    = "case %d relates %d pairs beside %d atoms and %d beside %d"
	errCasePairs     = "%s relates %d cases and null in %d pairs"
	errSharedExactly = "%d constants shared exactly are %d types after they were shared otherwise"
)

// mixture tells what a union is made of.
type mixture int

const (
	onlyIntegers mixture = iota
	onlyCases
	anyConstants
	anyAtoms
	mixtures
)

type largeUnions struct {
	a        *types.Arena
	c        *types.Checker
	r        *rand.Rand
	integers []types.Type
	cases    []types.Type
	values   []types.Type
}

func newLargeUnions(t *testing.T) largeUnions {
	h := loadHierarchy(t)
	a := types.NewArena()
	a.NormalizeAgainst(h)
	l := largeUnions{a: a, c: types.NewChecker(h), r: rand.New(rand.NewPCG(1, 1)), cases: []types.Type{a.Null()}, integers: []types.Type{a.IntLit(math.MinInt64), a.IntLit(math.MaxInt64)}, values: []types.Type{a.Null(), a.True(), a.False()}}
	for i := -largeValues; i <= largeValues; i++ {
		l.cases = append(l.cases, a.EnumCase(selfClass, strconv.Itoa(i)))
		l.integers = append(l.integers, a.IntLit(int64(i)))
		l.values = append(l.values, a.StringLit(strconv.Itoa(i)), a.EnumCase(selfClass, strconv.Itoa(i)))
	}
	l.values = append(l.values, l.integers...)
	return l
}

func (l largeUnions) value(of mixture) types.Type {
	switch of {
	case onlyIntegers:
		return l.integers[l.r.IntN(len(l.integers))]
	case onlyCases:
		return l.cases[l.r.IntN(len(l.cases))]
	}
	return l.values[l.r.IntN(len(l.values))]
}

func (l largeUnions) atoms(of mixture, most int) []types.Type {
	atoms := []types.Type{l.value(of)}
	if of == onlyCases {
		for range l.r.IntN(most) {
			atoms = append(atoms, l.value(of))
		}
		return atoms
	}
	for range l.r.IntN(most) {
		switch low := int64(l.r.IntN(2*largeValues) - largeValues); l.r.IntN(12) {
		case 0:
			atoms = append(atoms, l.a.IntRange(types.Range{Min: low, HasMin: true, Max: low + int64(l.r.IntN(8)), HasMax: true}))
		case 1:
			if l.r.IntN(8) == 0 {
				atoms = append(atoms, l.a.IntRange(types.Range{Min: largeValues - 2, HasMin: true}), l.a.IntRange(types.Range{Max: 2 - largeValues, HasMax: true}))
			}
		case 2:
			if of == anyAtoms && l.r.IntN(4) == 0 {
				atoms = append(atoms, l.a.String(types.NonEmpty), l.a.Float())
			}
		default:
			atoms = append(atoms, l.value(of))
		}
	}
	return atoms
}

// holds looks at the atoms one by one.
func (l largeUnions) holds(t, value types.Type) bool {
	for atom := range t.Atoms() {
		if l.c.Contains(atom, value) {
			return true
		}
	}
	return false
}

func TestLargeUnionsHoldWhatTheirAtomsDo(t *testing.T) {
	l := newLargeUnions(t)
	any := l.a.Mixed(types.MixedAny)
	for round := range mixture(largeRounds) {
		x := l.a.Union(l.atoms(round%anyAtoms, largeFrom)...)
		y := l.a.UnionExactly(l.atoms(round%mixtures, largeAtoms)...)
		left, shared, lacking := l.c.Subtract(l.a, x, y, nil), l.c.Intersect(l.a, x, y), l.c.Subtract(l.a, any, y, nil)
		for _, joined := range [...]types.Type{x, y, left, shared} {
			for at := 1; at < joined.NumAtoms(); at++ {
				if types.Compare(joined.Atom(at-1), joined.Atom(at)) >= 0 {
					t.Fatalf(errLargeOrder, joined, joined.Atom(at-1), joined.Atom(at))
				}
			}
		}
		apart := true
		for _, value := range l.values {
			inX, inY := l.holds(x, value), l.holds(y, value)
			apart = apart && (!inX || !inY)
			if got := l.c.Contains(y, value); got != inY {
				t.Errorf(errLargeHolds, y, value, got, inY)
			}
			if got := l.c.Disjoint(value, y); got == inY {
				t.Errorf(errLargeApart, value, y, got, !inY)
			}
			if got, want := l.holds(left, value), inX && !inY; got != want {
				t.Errorf(errLargeLeft, x, y, left, value, got, want)
			}
			if got, want := l.holds(shared, value), inX && inY; got != want {
				t.Errorf(errLargeShared, x, y, shared, value, got, want)
			}
			if got := l.holds(lacking, value); got == inY {
				t.Errorf(errLargeLeft, any, y, lacking, value, got, !inY)
			}
		}
		if got := l.c.Disjoint(x, y); got != apart || apart != types.Equal(shared, l.a.Never()) {
			t.Errorf(errLargeApart, x, y, got, apart)
		}
	}
}

func TestIntegersLeftJoinLikeOthers(t *testing.T) {
	l := newLargeUnions(t)
	span := func(low, high int64) types.Type {
		return l.a.IntRange(types.Range{Min: low, HasMin: true, Max: high, HasMax: true})
	}
	from, remove, single := []types.Type{span(-9, -3), span(-1, 0)}, []types.Type{l.a.IntLit(-5)}, []types.Type{}
	for i := range int64(manyShared) {
		from = append(from, span(4*i+2, 4*i+4))
		remove = append(remove, l.a.IntLit(4*i+4))
		if i == manyShared/2 {
			single = append(single, span(4*i+2, 4*i+3))
			continue
		}
		remove = append(remove, l.a.IntLit(4*i+3))
		single = append(single, l.a.IntLit(4*i+2))
	}
	beside := []types.Type{span(-9, -6), span(-4, -3), span(-1, 0)}
	want := l.a.Union(append(beside, single...)...)
	for _, other := range [...]types.Type{l.a.Null(), l.a.Float()} {
		if left := l.c.Subtract(l.a, l.a.UnionExactly(from...), l.a.UnionExactly(append(remove, other)...), nil); left != want {
			t.Errorf(errLargeWidened, left, want)
		}
	}
	if shared := l.c.Intersect(l.a, l.a.UnionExactly(from...), l.a.UnionExactly(append(beside, single...)...)); shared != want {
		t.Errorf(errLargeWidened, shared, want)
	}
	_, texts := numberedAtoms(l.a, manyShared)
	if shared := l.c.Intersect(l.a, texts, l.a.StringLit(selfClass)); shared != l.a.Never() {
		t.Errorf(errLargeWidened, shared, l.a.Never())
	}
	benevolent := l.a.Benevolent(span(0, 5), l.a.IntLit(9))
	for _, left := range [...]types.Type{l.c.Subtract(l.a, benevolent, l.a.IntLit(3), nil), l.c.Intersect(l.a, benevolent, span(2, 9))} {
		if !left.Benevolent() {
			t.Errorf(errLargeMeant, left)
		}
	}
}

// TestManyJoinAtOnceLikeOneByOne pads what a type lacks, and what joins it, for
// many are joined in another way than few.
func TestManyJoinAtOnceLikeOneByOne(t *testing.T) {
	h := loadHierarchy(t)
	a := types.NewArena()
	a.NormalizeAgainst(h)
	a.MarkJoinedMixed(true)
	c := types.NewChecker(h)
	_, texts := numberedAtoms(a, manyShared)
	cases := numberedCases(a, manyShared)
	few, fewTexts := numberedAtoms(a, fewShared)
	many, _ := numberedAtoms(a, manyShared)
	for _, row := range casefile.Fixed(t, atOnceCases, 4) {
		from, removed, joined := a.Union(h.convert(t, a, row[0]), h.convert(t, a, row[1])), h.convert(t, a, row[2]), h.convert(t, a, row[3])
		left := from
		for atom := range removed.Atoms() {
			left = c.Subtract(a, left, atom, h)
		}
		if got := c.Subtract(a, from, removed, h); got != left || got.KnownParts() != left.KnownParts() {
			t.Errorf(errLargeWidened, got, left)
		}
		for known := range left.KnownParts().Atoms() {
			if c.Contains(removed, known) {
				t.Errorf(errLargeKnown, left, known, removed)
			}
		}
		lacking := c.Subtract(a, from, a.UnionExactly(removed, texts, cases), h)
		ints := few
		if from.Kind() == types.KindMixed {
			ints = many
		}
		one, all := a.Union(lacking, joined), []types.Type{lacking}
		for atom := range a.UnionExactly(joined, ints, fewTexts, numberedCases(a, fewShared)).Atoms() {
			one, all = a.Union(one, atom), append(all, atom)
		}
		if got := a.Union(all...); !types.Equal(got, one) {
			t.Errorf(errLargeWidened, got, one)
		}
	}
}

func numberedCases(a *types.Arena, n int) types.Type {
	var cases []types.Type
	for i := range n {
		cases = append(cases, a.EnumCase(selfClass, strconv.Itoa(i)))
	}
	return a.UnionExactly(cases...)
}

// numberedAtoms gives so many integers with gaps between them, and as texts.
func numberedAtoms(a *types.Arena, n int) (ints, texts types.Type) {
	var numbers, names []types.Type
	for i := range n {
		numbers = append(numbers, a.IntLit(int64(2*i)))
		names = append(names, a.StringLit(strconv.Itoa(2*i)))
	}
	return a.UnionExactly(numbers...), a.UnionExactly(names...)
}

func TestConstantsRelateToLargeUnionsBySearch(t *testing.T) {
	relate := [...]func(c *types.Checker, a *types.Arena, ints, texts, value types.Type){
		func(c *types.Checker, _ *types.Arena, ints, _, value types.Type) { c.Contains(ints, value) },
		func(c *types.Checker, _ *types.Arena, _, texts, value types.Type) { c.Contains(texts, value) },
		func(c *types.Checker, a *types.Arena, ints, texts, value types.Type) {
			c.Disjoint(value, a.UnionExactly(ints, texts))
		},
		func(c *types.Checker, a *types.Arena, ints, texts, value types.Type) {
			c.Disjoint(value, c.Subtract(a, a.Mixed(types.MixedAny), a.UnionExactly(ints, texts), nil))
		},
		func(c *types.Checker, a *types.Arena, ints, _, value types.Type) {
			c.Intersect(a, c.Subtract(a, a.Int(), ints, nil), value)
		},
		func(c *types.Checker, a *types.Arena, ints, _, value types.Type) {
			gaps := c.Subtract(a, a.Int(), ints, nil)
			c.Intersect(a, gaps, c.Subtract(a, gaps, value, nil))
		},
	}
	for i, relate := range relate {
		steps := func(n int) int {
			a := types.NewArena()
			ints, texts := numberedAtoms(a, n)
			c := types.NewChecker(loadHierarchy(t))
			opened := c.Relate()
			defer opened.Done()
			for _, value := range [...]types.Type{a.IntLit(1), a.IntLit(int64(n)), a.StringLit(strconv.Itoa(1)), a.StringLit(strconv.Itoa(n))} {
				relate(c, a, ints, texts, value)
			}
			return opened.Steps()
		}
		if few, many := steps(stepAtoms), steps(linearGrowth*stepAtoms); many > few+stepSlack {
			t.Errorf(errLargeSteps, i, few, stepAtoms, many, linearGrowth*stepAtoms)
		}
	}
}

func TestCasesOfANullableEnumRelateAtOnce(t *testing.T) {
	relate := map[string]func(c *types.Checker, a *types.Arena, all, one types.Type){
		relatesJoined: func(_ *types.Checker, a *types.Arena, all, _ types.Type) {
			a.Union(slices.Collect(all.Atoms())...)
		},
		relatesAdded: func(c *types.Checker, a *types.Arena, all, one types.Type) {
			a.Union(c.Subtract(a, all, one, nil), one)
		},
		relatesLeft: func(c *types.Checker, a *types.Arena, all, one types.Type) {
			c.Contains(all, c.Subtract(a, all, one, nil))
		},
		relatesShared: func(c *types.Checker, a *types.Arena, all, one types.Type) {
			c.Intersect(a, all, c.Subtract(a, all, one, nil))
		},
	}
	for name, relate := range relate {
		for _, n := range [...]int{fewCases, linearGrowth * fewCases, stepAtoms} {
			a := types.NewArena()
			c := types.NewChecker(loadHierarchy(t))
			all, one := a.UnionExactly(numberedCases(a, n), a.Null()), a.EnumCase(selfClass, strconv.Itoa(1))
			relate(c, a, all, one)
			if pairs := c.PairsRelated() + a.PairsRelated(); pairs > stepSlack {
				t.Errorf(errCasePairs, name, n, pairs)
			}
		}
	}
}

func TestSharingExactlyIsRememberedApart(t *testing.T) {
	a := types.NewArena()
	a.NormalizeAgainst(loadHierarchy(t))
	a.SharedInScratch(a.Int(), a.Null(), false)
	x, y := sharedTexts(a, 1), sharedTexts(a, 2)
	opened := a.Relate()
	defer opened.Done()
	for opened.Steps() <= types.SharedAfter {
		a.SharedInScratch(a.Int(), a.String(0), false)
	}
	a.SharedInScratch(x, y, false)
	ints, _ := numberedAtoms(a, manyShared)
	more, _ := numberedAtoms(a, 2*manyShared)
	for _, shared := range [...]types.Type{a.SharedInScratch(x, y, true), a.SharedInScratch(ints, more, true)} {
		if shared.NumAtoms() != manyShared {
			t.Errorf(errSharedExactly, manyShared, shared.NumAtoms())
		}
	}
}

// sharedTexts gives texts of which the types of all parts hold the same ones,
// and one of their own.
func sharedTexts(a *types.Arena, part int) types.Type {
	texts := []types.Type{a.StringLit(strconv.Itoa(-part))}
	for i := range manyShared {
		texts = append(texts, a.StringLit(strconv.Itoa(i)))
	}
	return a.UnionExactly(texts...)
}
