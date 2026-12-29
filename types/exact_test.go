package types_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	manyLacked = 100
	manyItems  = 5000
	apartKeys  = 5
	apartDraws = 20000

	errLost       = "without %s and %s is left %s, which holds no %s"
	errShared     = "%s and %s are disjoint: %t, but share %s"
	errApart      = "without %s is left %s, which shares nothing with %s"
	errLostJoined = "%s joined with %s is %s, which holds no %s"
	errLackedKeys = "%s copied as %s: holds %s: %t, want true"
	errIdentity   = "%s and %s are not the same type"
	errLacked     = "mixed without %d integers holds %d: %t, want %t"
)

// valueTypes gives the types from the tables of containers and inputs and of
// unions that some value has.
func valueTypes(t *testing.T, h *hierarchy, a *types.Arena) []types.Type {
	var held []types.Type
	for _, row := range slices.Concat(casefile.Fixed(t, containsCases, 3), casefile.Fixed(t, unionCases, 2)) {
		for atom := range a.Union(h.convert(t, a, row[0]), h.convert(t, a, row[1])).Atoms() {
			unknown := types.HasTemplate(atom) || atom.Kind() == types.KindMixed || atom.Kind() == types.KindNever
			if !unknown && !slices.Contains(held, atom) {
				held = append(held, atom)
			}
		}
	}
	return held
}

func TestWhatATypeLacksIsExact(t *testing.T) {
	h := loadHierarchy(t)
	a := types.NewArena()
	a.NormalizeAgainst(h)
	checker := types.NewChecker(h)
	held := valueTypes(t, h, a)
	r := rand.New(rand.NewPCG(0, 0))
	apart := map[[2]types.Type]bool{}
	for _, x := range held {
		for _, y := range held {
			disjoint := checker.Disjoint(x, y)
			if shared := checker.Intersect(a, x, y); disjoint != (shared.Kind() == types.KindNever) {
				t.Errorf(errShared, x, y, disjoint, shared)
			}
			apart[[2]types.Type{x, y}] = disjoint
		}
	}
	for i, x := range held {
		for _, y := range held[:i+1] {
			whole := a.Mixed(types.MixedAny)
			if checker.Contains(a.Object(), x) && checker.Contains(a.Object(), y) {
				whole = a.Object()
			}
			left := checker.Subtract(a, checker.Subtract(a, whole, x, h), y, h)
			joined := held[r.IntN(len(held))]
			both := a.Union(left, joined)
			if !checker.Contains(both, joined) {
				t.Errorf(errLostJoined, left, joined, both, joined)
			}
			for _, value := range held {
				if !apart[[2]types.Type{value, x}] || !apart[[2]types.Type{value, y}] || !checker.Contains(whole, value) {
					continue
				}
				if !checker.Contains(left, value) {
					t.Errorf(errLost, x, y, left, value)
				}
				if !checker.Contains(both, value) {
					t.Errorf(errLostJoined, left, joined, both, value)
				}
			}
		}
	}
}

// drawnShape draws a shape that may be open, lack items or their order, and hold
// what no value is.
func drawnShape(draw *rand.Rand, a *types.Arena, held []types.Type) types.Type {
	value := func() types.Type { return held[draw.IntN(len(held))] }
	maybe := func() bool { return draw.IntN(3) == 0 }
	spec := types.ShapeSpec{UnorderedKeys: maybe(), NonEmpty: maybe(), List: maybe()}
	keys := draw.Perm(apartKeys)[:draw.IntN(apartKeys)]
	if spec.List {
		slices.Sort(keys)
	}
	for i, key := range keys {
		if spec.List {
			key = 2*i + 1
		}
		spec.Items = append(spec.Items, a.ShapeItem(addedKey(a, key), value(), maybe()))
	}
	if maybe() {
		spec.Unsealed, spec.RestValue = true, value()
		if !spec.List && maybe() {
			spec.RestKey = a.String(0)
		}
	}
	return a.Shape(spec)
}

func TestShapesAreDisjointWhenTheyShareNever(t *testing.T) {
	h := loadHierarchy(t)
	a := types.NewArena()
	a.NormalizeAgainst(h)
	checker, draw := types.NewChecker(h), rand.New(rand.NewPCG(0, 0))
	held := append(valueTypes(t, h, a), a.Never(), a.Mixed(types.MixedAny))
	seen := map[bool]int{}
	for i := range apartDraws {
		few := held
		if i%2 == 0 {
			few = []types.Type{held[draw.IntN(len(held))], held[draw.IntN(len(held))], a.Null(), a.Union(a.Null(), a.True())}
		}
		x, y := drawnShape(draw, a, few), drawnShape(draw, a, few)
		if i%4 == 0 {
			few = []types.Type{x, y, a.Null()}
			x, y = drawnShape(draw, a, few), drawnShape(draw, a, few)
		}
		disjoint, shared := checker.Disjoint(x, y), checker.Intersect(a, x, y)
		if disjoint != (shared.Kind() == types.KindNever) {
			t.Errorf(errShared, x, y, disjoint, shared)
		}
		seen[disjoint]++
	}
	if min(seen[true], seen[false]) < apartDraws/16 {
		t.Error(seen)
	}
}

func TestLackedGenericsStayApart(t *testing.T) {
	h := loadHierarchy(t)
	checker := types.NewChecker(h)
	for _, row := range casefile.Fixed(t, unionCases, 2) {
		unjoined, a := types.NewArena(), types.NewArena()
		a.NormalizeAgainst(h)
		left, lacked, joined := a.Object(), mustConvert(t, unjoined, row[0]), h.convert(t, a, row[1])
		for x := range lacked.Atoms() {
			left = checker.Subtract(a, left, x, h)
		}
		if joined.NumAtoms() < lacked.NumAtoms() && checker.Disjoint(left, joined) {
			t.Errorf(errApart, lacked, left, joined)
		}
	}
}

func TestManyLackedLiteralsStayLiterals(t *testing.T) {
	a := types.NewArena()
	checker := types.NewChecker(hierarchy{})
	left := a.Mixed(types.MixedAny)
	for i := range int64(manyLacked) {
		left = checker.Subtract(a, left, a.IntLit(2*i), nil)
	}
	other := types.NewArena()
	for _, m := range []types.Type{left, other.Import(left), other.Normalize(left), a.Union(left, a.IntLit(-1))} {
		for i := range int64(2 * manyLacked) {
			if got, want := checker.Contains(m, a.IntLit(i)), i%2 == 1; got != want {
				t.Errorf(errLacked, manyLacked, i, got, want)
			}
		}
	}
}

// large puts a type into a shape of so many items that copying it looks up what
// was copied before.
func large(a *types.Arena, held ...types.Type) types.Type {
	items := make([]types.Type, 0, manyItems+len(held))
	for i := range int64(manyItems) {
		items = append(items, a.ShapeItem(a.IntLit(i), a.IntLit(i), false))
	}
	for i, t := range held {
		items = append(items, a.ShapeItem(a.IntLit(manyItems+int64(i)), t, false))
	}
	return a.Shape(types.ShapeSpec{Items: items})
}

func TestLackedArraysStayApartWhenCopied(t *testing.T) {
	apart := types.NewArena()
	apart.KeepArraysApart(true)
	checker := types.NewChecker(hierarchy{})
	listed := apart.List(apart.Int(), types.MaybeEmpty)
	keyed := apart.Array(apart.String(0), apart.Int(), types.MaybeEmpty)
	either := apart.Union(listed, keyed)
	left := checker.Subtract(apart, apart.Mixed(types.MixedAny), apart.List(either, types.MaybeEmpty), nil)
	a := types.NewArena()
	mix := a.Shape(types.ShapeSpec{Items: []types.Type{a.ShapeItem(a.IntLit(0), a.Int(), false), a.ShapeItem(a.StringLit(boundTemplate), a.Int(), false)}})
	value := a.Shape(types.ShapeSpec{Items: []types.Type{a.ShapeItem(a.IntLit(0), mix, false)}})
	last := func(t types.Type) types.Type { return t.At(t.Len() - 1).Value() }
	for _, copied := range []types.Type{a.Import(left), last(a.Import(large(apart, either, left)))} {
		if got := checker.Contains(copied, value); !got {
			t.Errorf(errLackedKeys, left, copied, value, got)
		}
	}
}

func TestLackedLiteralsStayLiteralsBesideTheSameValue(t *testing.T) {
	a := types.NewArena()
	checker := types.NewChecker(hierarchy{})
	left := a.Mixed(types.MixedAny)
	for i := range int64(manyLacked) {
		left = checker.Subtract(a, left, a.IntLit(2*i), nil)
	}
	normal := a.Normalize(large(a, left.Subtracted(), left))
	if got := normal.At(normal.Len() - 1).Value(); got != left {
		t.Errorf(errIdentity, got, left)
	}
}

func TestLackingTypesAreSameHoweverBuilt(t *testing.T) {
	a := types.NewArena()
	checker := types.NewChecker(hierarchy{})
	lacking := func(lacked ...types.Type) types.Type {
		left := a.Mixed(types.MixedAny)
		for _, x := range lacked {
			left = checker.Subtract(a, left, x, nil)
		}
		return left
	}
	listed, keyed, one := a.List(a.Int(), types.MaybeEmpty), a.Array(a.String(0), a.Int(), types.MaybeEmpty), a.IntLit(1)
	if got, want := a.Union(lacking(listed, keyed, one), one), lacking(listed, keyed); got != want {
		t.Errorf(errIdentity, got, want)
	}
}
