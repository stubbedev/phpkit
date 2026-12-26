package types_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/types"
)

const (
	addedSeeds      = 8
	addedShapes     = 300
	addedKeys       = 60
	addedDraws      = 4
	addedMost       = 3
	errNoSum        = "%s and %s have no sum"
	errSummed       = "%s + %s is %s, which has no place for %s"
	errMoved        = "%s with %s, its last key, is %s, in no known order"
	errArrayWritten = "%s with %s is %s, which has no place for %s"
	errAddedTo      = "%s + %s is %s, with %s of the key %s for %s"
	errUnplaced     = "%s + %s is %s, in no known order"
)

// addend draws a shape with values from a first one on. Some shapes have few optional
// items, some no known order, and some null at any other text.
func addend(draw *rand.Rand, a *types.Arena, items, first int) types.Type {
	optional, keys := draw.IntN(2) == 0, draw.Perm(addedKeys)[:items]
	spec := types.ShapeSpec{UnorderedKeys: draw.IntN(addedMost) == 0, Items: make([]types.Type, items)}
	for i, key := range keys {
		spec.Items[i] = a.ShapeItem(addedKey(a, key), a.IntLit(int64(first+key)), optional && draw.IntN(1+items) == 0)
	}
	if draw.IntN(addedMost) == 0 {
		spec.Unsealed, spec.RestKey, spec.RestValue = true, a.String(0), a.Null()
	}
	return a.Shape(spec)
}

func addedKey(a *types.Arena, key int) types.Type {
	if key%2 == 0 {
		return a.StringLit(selfClass, strconv.Itoa(key))
	}
	return a.IntLit(int64(key))
}

// arrayOf draws an array that a shape describes.
func arrayOf(draw *rand.Rand, a *types.Arena, shape types.Type) []types.Type {
	var there []types.Type
	for item := range shape.Elems() {
		if !item.Optional() || draw.IntN(2) == 0 {
			there = append(there, a.ShapeItem(item.Key(), item.Value(), false))
		}
	}
	if shape.Unsealed() {
		for key := range addedKeys {
			literal := addedKey(a, key)
			if _, held := itemWith(shape, literal); !held && literal.Kind() == types.KindStringLit && draw.IntN(addedMost) == 0 {
				there = append(there, a.ShapeItem(literal, a.Null(), false))
			}
		}
	}
	if !shape.KeyOrderKnown() {
		draw.Shuffle(len(there), func(i, j int) { there[i], there[j] = there[j], there[i] })
	}
	return there
}

// TestSumsOfShapesHoldTheSumsOfTheirArrays adds shapes, and arrays that they describe as
// PHP does: what the left one has comes first and stays, the rest goes behind it.
func TestSumsOfShapesHoldTheSumsOfTheirArrays(t *testing.T) {
	for seed := range uint64(addedSeeds) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			draw, a, c := rand.New(rand.NewPCG(seed, seed)), types.NewArena(), types.NewChecker(nil)
			for range addedShapes {
				left := addend(draw, a, draw.IntN(addedKeys), 0)
				right := addend(draw, a, 1+draw.IntN(addedMost), addedKeys)
				if draw.IntN(addedMost) == 0 {
					left, right = right, left
				}
				sum, ok := c.ShapePlus(a, left, right)
				if !ok {
					t.Fatalf(errNoSum, left, right)
				}
				sealed, filled := !left.Unsealed() && !right.Unsealed(), false
				for item := range sum.Elems() {
					ours, held := itemWith(left, item.Key())
					theirs, given := itemWith(right, item.Key())
					want := ours
					switch {
					case !held:
						want = theirs
					case given && ours.Optional():
						want, filled = a.ShapeItem(ours.Key(), a.Union(ours.Value(), theirs.Value()), theirs.Optional()), true
					}
					if sealed && item != want {
						t.Fatalf(errAddedTo, left, right, sum, item.Value(), item.Key(), want.Value())
					}
				}
				if sealed && !filled && left.KeyOrderKnown() && right.KeyOrderKnown() && !sum.KeyOrderKnown() {
					t.Fatalf(errUnplaced, left, right, sum)
				}
				for range addedDraws {
					added := arrayOf(draw, a, left)
					first := a.Shape(types.ShapeSpec{Items: added})
					for _, item := range arrayOf(draw, a, right) {
						if _, held := itemWith(first, item.Key()); !held {
							added = append(added, item)
						}
					}
					if array := a.Shape(types.ShapeSpec{Items: added}); !c.Contains(sum, array) {
						t.Fatalf(errSummed, left, right, sum, array)
					}
				}
			}
		})
	}
}

// TestWrittenShapesHoldTheirWrittenArrays writes to shapes, and to arrays that they
// describe as PHP does: what is there keeps its place, the rest goes behind all others.
func TestWrittenShapesHoldTheirWrittenArrays(t *testing.T) {
	for seed := range uint64(addedSeeds) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			draw, a, c := rand.New(rand.NewPCG(seed, seed)), types.NewArena(), types.NewChecker(nil)
			for range addedShapes {
				shape, key, value := addend(draw, a, draw.IntN(addedKeys), 0), addedKey(a, draw.IntN(addedKeys)), a.IntLit(addedKeys)
				last := shape.Len() - 1
				if last >= 0 && draw.IntN(2) == 0 {
					key = shape.At(draw.IntN(last + 1)).Key()
				}
				if draw.IntN(addedMost) == 0 && last >= 0 {
					key = shape.At(last).Key()
				}
				got := a.WithItem(shape, key, value)
				if last >= 0 && shape.At(last).Key() == key && shape.KeyOrderKnown() && !got.KeyOrderKnown() {
					t.Fatalf(errMoved, shape, key, got)
				}
				for range addedDraws {
					item, array := a.ShapeItem(key, value, false), arrayOf(draw, a, shape)
					if at := slices.IndexFunc(array, func(held types.Type) bool { return held.Key() == key }); at >= 0 {
						array[at] = item
					} else {
						array = append(array, item)
					}
					if after := a.Shape(types.ShapeSpec{Items: array}); !c.Contains(got, after) {
						t.Fatalf(errArrayWritten, shape, item, got, after)
					}
				}
			}
		})
	}
}
