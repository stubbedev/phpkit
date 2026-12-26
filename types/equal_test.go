package types_test

import (
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	equalCases   = "equal.txt"
	chainLevels  = 100
	errEqual     = "%s equals %s: got %t in one arena, %t across two"
	errAlike     = "%s and %s are not equal"
	errToldByIDs = "arrays of %d and %d levels are compared level by level"
)

func equalPairs(t *testing.T, a *types.Arena) [][2]types.Type {
	var pairs [][2]types.Type
	for _, c := range casefile.Fixed(t, equalCases, 2) {
		pairs = append(pairs, [2]types.Type{mustConvert(t, a, c[0]), mustConvert(t, a, c[1])})
	}
	return pairs
}

func originPairs(t *testing.T, a *types.Arena) [][2]types.Type {
	var pairs [][2]types.Type
	for _, c := range casefile.Fixed(t, originCases, 3) {
		plain := mustConvert(t, a, c[0])
		pairs = append(pairs, [2]types.Type{plain, withOrigin(a, plain, types.CallableOrigin{Class: c[1], Function: c[2]})})
	}
	return pairs
}

func TestTypesEqualWithDifferentIDs(t *testing.T) {
	a := types.NewArena()
	for _, pair := range slices.Concat(equalPairs(t, a), originPairs(t, a)) {
		if x, y := a.List(pair[0], types.MaybeEmpty), a.List(pair[1], types.MaybeEmpty); !types.Equal(x, y) {
			t.Errorf(errAlike, x, y)
		}
	}
}

func TestEqualTellsTheSameInOneArenaAndAcrossTwo(t *testing.T) {
	a, apart := types.NewArena(), types.NewArena()
	var all []types.Type
	for _, c := range slices.Concat(casefile.Fixed(t, describeCases, 3), casefile.Fixed(t, containsCases, 3), casefile.Fixed(t, callableCases, 4)) {
		held := mustConvert(t, a, c[0])
		all = append(all, held, a.List(held, types.MaybeEmpty))
	}
	for _, x := range all {
		for _, y := range all {
			if together, across := types.Equal(x, y), types.Equal(x, apart.Import(y)); together != across {
				t.Errorf(errEqual, x, y, together, across)
			}
		}
	}
}

func TestDeepArraysAreToldApartByTheirIDs(t *testing.T) {
	a := types.NewArena()
	held := a.Int()
	for range chainLevels {
		held = a.List(held, types.MaybeEmpty)
	}
	if deeper := a.List(held, types.MaybeEmpty); !types.IDsTell(held, deeper) || types.Equal(held, deeper) {
		t.Errorf(errToldByIDs, chainLevels, chainLevels+1)
	}
}
