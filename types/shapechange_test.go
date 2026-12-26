package types_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/types"
)

const (
	changedMost = 3
	restChanges = 5
	errChanged  = "from %s to %s the key %s changes: %t, visited: %t"
	errToldKeys = "from %s to %s only items change: %t"
)

// TestChangedKeysAreThoseWhoseItemsDiffer changes some items of shapes, and adds and
// removes some.
func TestChangedKeysAreThoseWhoseItemsDiffer(t *testing.T) {
	for seed := range uint64(addedSeeds) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			draw, a := rand.New(rand.NewPCG(seed, seed)), types.NewArena()
			for range addedShapes {
				x := addend(draw, a, 1+draw.IntN(addedKeys-1), 0)
				spec := x.Spec()
				for range draw.IntN(changedMost) {
					i := draw.IntN(len(spec.Items))
					spec.Items[i] = a.ShapeItem(spec.Items[i].Key(), a.Null(), draw.IntN(2) == 0)
				}
				if draw.IntN(2) == 0 {
					i := draw.IntN(len(spec.Items))
					spec.Items = slices.Delete(spec.Items, i, i+1)
				}
				if draw.IntN(2) == 0 {
					spec.Items = append(spec.Items, a.ShapeItem(a.IntLit(addedKeys+1), a.Null(), false))
				}
				switch draw.IntN(restChanges) {
				case 0:
					spec.Unsealed = !spec.Unsealed
				case 1:
					spec.Unsealed, spec.RestKey, spec.RestValue = true, a.Int(), a.Null()
				}
				y := a.Shape(spec)
				if draw.IntN(2) == 0 {
					x, y = y, x
				}
				visited := map[types.Type]bool{}
				ok := types.ChangedKeys(x, y, func(key types.Type) { visited[key] = true })
				if want := x.Unsealed() == y.Unsealed() && x.Key() == y.Key() && x.Value() == y.Value(); ok != want {
					t.Fatalf(errToldKeys, x, y, want)
				}
				if !ok {
					continue
				}
				for _, shape := range [...]types.Type{x, y} {
					for item := range shape.Elems() {
						was, _ := itemWith(x, item.Key())
						is, _ := itemWith(y, item.Key())
						if changes := was != is; changes && !visited[item.Key()] || !changes && x.Len() == y.Len() && visited[item.Key()] && onePlace(x, y) {
							t.Fatalf(errChanged, x, y, item.Key(), changes, visited[item.Key()])
						}
					}
				}
			}
		})
	}
}

// onePlace tells whether two shapes have the same keys in the same places.
func onePlace(x, y types.Type) bool {
	for i := range x.Len() {
		if x.At(i).Key() != y.At(i).Key() {
			return false
		}
	}
	return true
}
