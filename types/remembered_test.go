package types_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	rememberedSeeds = 4
	rememberedPairs = 300
	pairsPerArena   = 60
	nestedMost      = 6
	arenaModes      = 1 << 5
	neighbours      = 8
	mostInts        = 200
	errRemembered   = "pair %d of %s and %s gives %s, in an arena of its own %s"
	errCounted      = "%s holds %d items, want %d"
)

// joinedIn joins two types in one of the ways an arena can be set to.
func joinedIn(a *types.Arena, modes int, x, y func(a *types.Arena) types.Type) types.Type {
	a.KeepArraysApart(modes&1 != 0)
	a.KeepSignatures(modes&2 != 0)
	a.MarkJoinedMixed(modes&4 != 0)
	if modes&8 != 0 {
		return a.UnionExactly(x(a), y(a))
	}
	return a.Widen(x(a), y(a))
}

// manyInts gives more literals than a union keeps that is not joined exactly.
func manyInts(a *types.Arena, count int) types.Type {
	ints := make([]types.Type, count)
	for i := range ints {
		ints[i] = a.IntLit(int64(2 * i))
	}
	return a.UnionExactly(ints...)
}

// inArrays puts a type in arrays, the same ones for the same choices.
func inArrays(a *types.Arena, t types.Type, choices uint32) types.Type {
	for range choices % nestedMost {
		choices /= nestedMost
		size := types.Size(choices % 2)
		switch choices % 3 {
		case 0:
			t = a.List(t, size)
		case 1:
			t = a.Array(a.ArrayKey(), t, size)
		default:
			t = a.Shape(types.ShapeSpec{Items: []types.Type{a.ShapeItem(a.IntLit(int64(choices%2)), t, false)}})
		}
	}
	return t
}

func itemsIn(t types.Type) int {
	items := 0
	if t.IsNil() {
		return items
	}
	if t.Kind() == types.KindShape {
		items = t.Len()
	}
	for part := range t.Parts() {
		items += itemsIn(part)
	}
	return items
}

// TestRememberedJoinsAreLikeFirstOnes joins types in every way in an arena that joined
// the same ones in other ways before, and that is emptied in between.
func TestRememberedJoinsAreLikeFirstOnes(t *testing.T) {
	var joined []string
	for _, c := range slices.Concat(casefile.Fixed(t, containsCases, 3), casefile.Fixed(t, callableCases, 4)) {
		joined = append(joined, c[0], c[1])
	}
	for seed := range uint64(rememberedSeeds) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			draw, a, h := rand.New(rand.NewPCG(seed, seed)), types.NewArena(), &wideHierarchy{}
			for i := range rememberedPairs {
				if i%pairsPerArena == 0 {
					a.Reset()
					held := draw.IntN(startItems)
					if deep := deepList(a, a.Shape(types.ShapeSpec{Items: nullItems(a, held)}), types.MaybeEmpty, deeperLevels); a.ShapeItems(deep) != held {
						t.Fatalf(errCounted, deep, a.ShapeItems(deep), held)
					}
				}
				at, choices := draw.IntN(len(joined)), draw.Uint32()
				one, other := joined[at], joined[(at+draw.IntN(neighbours))%len(joined)]
				x := func(a *types.Arena) types.Type { return inArrays(a, mustConvert(t, a, one), choices) }
				y := func(a *types.Arena) types.Type { return inArrays(a, mustConvert(t, a, other), choices) }
				if i%pairsPerArena == 0 {
					x = func(a *types.Arena) types.Type { return inArrays(a, manyInts(a, mostInts), choices) }
					y = func(a *types.Arena) types.Type { return inArrays(a, manyInts(a, mostInts/2), choices) }
				}
				for _, modes := range draw.Perm(arenaModes) {
					apart := types.NewArena()
					if modes&16 != 0 && seed%2 == 0 {
						a.NormalizeAgainst(h)
						apart.NormalizeAgainst(h)
					} else {
						a.NormalizeAgainst(nil)
					}
					got, want := joinedIn(a, modes, x, y), joinedIn(apart, modes, x, y)
					if !types.Equal(got, want) || got.String() != want.String() {
						t.Fatalf(errRemembered, i, one, other, got, want)
					}
					if items := itemsIn(want); a.ShapeItems(got) != items {
						t.Fatalf(errCounted, got, a.ShapeItems(got), items)
					}
				}
			}
		})
	}
}
