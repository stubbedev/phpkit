package types_test

import (
	"testing"

	"github.com/stubbedev/phpkit/types"
)

const (
	fewLevels     = 9
	manyLevels    = 22
	relatedLevels = 5
	mostReads     = 1 << 13

	walking         = "walking"
	walkingValues   = "walking the values of"
	mapping         = "mapping"
	importing       = "importing"
	widening        = "widening"
	containing      = "comparing"
	intersecting    = "intersecting"
	describing      = "describing"
	sharedPasses    = 1024
	reusedAllocs    = 0
	listedLevels    = 16
	errKeptAllocs   = "relating two types again took %v allocations, want %d"
	errListedAllocs = "relating a list of %d levels with shapes took %v allocations, want %d"
	errRelatedAgain = "relating two types took %d steps, relating them %d times took %d, want at most %d"
	errSharedGrowth = "%s a type of %d levels took %d steps, one of %d levels %d, want at most %d"
)

type wideHierarchy struct{ countingHierarchy }

func (h *wideHierarchy) Extends(string, string) bool {
	h.compared++
	return true
}

func nested(a *types.Arena, held types.Type, levels int, beside ...types.Type) types.Type {
	for range levels {
		items := make([]types.Type, 0, 2+len(beside))
		for i, value := range append([]types.Type{held, held}, beside...) {
			items = append(items, a.ShapeItem(a.IntLit(int64(i)), value, false))
		}
		held = a.Shape(types.ShapeSpec{Items: items})
	}
	return held
}

func TestTypesHeldTwiceAtEveryLevelAreReadOnce(t *testing.T) {
	reads := map[string]func(h *wideHierarchy, a *types.Arena, levels int){
		walking: func(h *wideHierarchy, a *types.Arena, levels int) {
			nested(a, a.Named(selfClass, types.Exact), levels).Walk(func(types.Type) bool { h.compared++; return true })
		},
		walkingValues: func(h *wideHierarchy, a *types.Arena, levels int) {
			nested(a, a.Named(selfClass, types.Exact), levels).WalkValues(func(types.Type) bool { h.compared++; return true })
		},
		mapping: func(h *wideHierarchy, a *types.Arena, levels int) {
			a.Map(nested(a, a.Named(selfClass, types.Exact), levels), func(types.Type) (types.Type, bool) {
				h.compared++
				return types.Type{}, false
			})
		},
		importing: func(_ *wideHierarchy, a *types.Arena, levels int) {
			apart := types.NewArena()
			apart.KeepArraysApart(true)
			self, parent := apart.Named(selfClass, types.Exact), apart.Named(parentClass, types.Exact)
			a.Import(nested(apart, apart.Union(apart.Array(apart.String(0), self, types.MaybeEmpty), apart.List(parent, types.MaybeEmpty)), levels))
		},
		widening: func(_ *wideHierarchy, a *types.Arena, levels int) {
			self, parent := a.Named(selfClass, types.Exact), a.Named(parentClass, types.Exact)
			a.Widen(nested(a, self, levels, self, parent))
		},
		containing: func(h *wideHierarchy, a *types.Arena, levels int) {
			types.NewChecker(h).Contains(nested(a, a.Named(selfClass, types.Exact), levels), nested(a, a.Named(parentClass, types.Exact), levels))
		},
		intersecting: func(h *wideHierarchy, a *types.Arena, levels int) {
			types.NewChecker(h).Intersect(a, nested(a, a.Named(selfClass, types.Exact), levels), nested(a, a.Named(parentClass, types.Exact), levels))
		},
		describing: func(h *wideHierarchy, a *types.Arena, levels int) {
			h.compared += len(nested(a, a.Named(selfClass, types.Exact), levels).Describe())
		},
	}
	for name, read := range reads {
		steps := func(levels int) int {
			h := &wideHierarchy{}
			a := types.NewArena()
			a.NormalizeAgainst(h)
			read(h, a, levels)
			return h.compared
		}
		if few, many := steps(fewLevels), steps(manyLevels); few == 0 || few > mostReads || many > mostReads {
			t.Errorf(errSharedGrowth, name, fewLevels, few, manyLevels, many, mostReads)
		}
	}
}

func relatedValues(a *types.Arena, class string) types.Type {
	values := make([]types.Type, relatedLevels)
	for i := range values {
		values[i] = nested(a, a.Array(a.IntLit(int64(i)), a.Named(class, types.Exact), types.MaybeEmpty), relatedLevels)
	}
	return nested(a, a.Named(class, types.Exact), relatedLevels, values...)
}

func TestTypesRelatedAgainAreComparedOnce(t *testing.T) {
	h := &wideHierarchy{}
	a, c := types.NewArena(), types.NewChecker(h)
	container, input := relatedValues(a, selfClass), relatedValues(a, parentClass)
	steps := func(passes int) int {
		defer c.Relate().Done()
		h.compared = 0
		for range passes {
			c.Contains(container, input)
		}
		return h.compared
	}
	if once, again := steps(1), steps(sharedPasses); once == 0 || again > mostReads {
		t.Errorf(errRelatedAgain, once, sharedPasses, again, mostReads)
	}
}

func TestRelationsReuseWhatTheyKeptBefore(t *testing.T) {
	a, c := types.NewArena(), types.NewChecker(&wideHierarchy{})
	container, input := relatedValues(a, selfClass), relatedValues(a, parentClass)
	allocs := testing.AllocsPerRun(sharedPasses, func() { c.Contains(container, input) })
	if allocs > reusedAllocs {
		t.Errorf(errKeptAllocs, allocs, reusedAllocs)
	}
}

func TestListsAreRelatedWithShapesItemByItem(t *testing.T) {
	a, c := types.NewArena(), types.NewChecker(&wideHierarchy{})
	listed := a.Named(selfClass, types.Exact)
	shaped := listed
	for range listedLevels {
		shaped = a.Shape(types.ShapeSpec{List: true, Items: []types.Type{
			a.ShapeItem(a.IntLit(0), shaped, false), a.ShapeItem(a.IntLit(1), listed, false),
		}})
		listed = a.List(listed, types.MaybeEmpty)
	}
	if allocs := testing.AllocsPerRun(1, func() { c.Contains(listed, shaped) }); allocs > reusedAllocs {
		t.Errorf(errListedAllocs, listedLevels, allocs, reusedAllocs)
	}
}
