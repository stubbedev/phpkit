package types_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/types"
)

const (
	grownWrites  = 400
	grownSeeds   = 22
	keptShapes   = 24
	writtenKeys  = 400
	grownValues  = 3
	heavyItems   = 10
	startItems   = 40
	lightItems   = 5440
	lightWrites  = 30
	writesInARow = 5
	errOverwrite = "a type became %s, was %s"
	errWrittenTo = "write %d to %d items is unlike the built shape, with the heavy item at %d"
	errWritten   = "write %d: got %s, want %s"
	errPassed    = "reading a shape of %d items passes %d, one of %d passes %d"
	errFoundItem = "write %d: item %s of %s is %s, %t, want %s, %t"
	lightPairs   = 8
	errLacking   = "shapes of %d items compare %d pairs"
	errSharing   = "%s and %s share a value"
)

// written is what WithItem gives, built item by item.
func written(a *types.Arena, shape, key, value types.Type) types.Type {
	item, place, list, ordered := a.ShapeItem(key, value, false), shape.Len(), !shape.Unsealed(), !shape.Unsealed()
	var items []types.Type
	for held := range shape.Elems() {
		if types.Equal(held.Key(), key) {
			ordered = !held.Optional() || len(items) == shape.Len()-1
			held, place = item, len(items)
		}
		items = append(items, held)
	}
	if place == shape.Len() {
		items = append(items, item)
	}
	ordered = ordered && shape.KeyOrderKnown()
	list = list && (shape.IsList() || ordered)
	for i, held := range items {
		surely := i >= place
		if !shape.IsList() {
			surely = i == len(items)-1
		}
		list = list && types.Equal(held.Key(), a.IntLit(int64(i))) && (surely || !held.Optional())
	}
	return a.Shape(types.ShapeSpec{Items: items, List: list, UnorderedKeys: !ordered, Unsealed: shape.Unsealed(), RestKey: shape.Key(), RestValue: shape.Value()})
}

func itemWith(shape, key types.Type) (types.Type, bool) {
	for item := range shape.Elems() {
		if types.Equal(item.Key(), key) {
			return item, true
		}
	}
	return types.Type{}, false
}

// madeType is a type and what it was when it was made.
type madeType struct {
	types.Type
	text string
}

func made(shapes ...types.Type) []madeType {
	var all []madeType
	for _, shape := range shapes {
		all = append(all, madeType{shape, shape.String()})
	}
	return all
}

func checkMade(t *testing.T, all []madeType) {
	t.Helper()
	for _, m := range all {
		if text := m.String(); text != m.text {
			t.Fatalf(errOverwrite, text, m.text)
		}
	}
}

func firstShapes(a *types.Arena) []madeType {
	many := nullItems(a, startItems)
	return made(
		a.Shape(types.ShapeSpec{UnorderedKeys: true, Items: many}),
		a.Shape(types.ShapeSpec{UnorderedKeys: true, Items: absentFrom(a, many, 0)}),
		a.Shape(types.ShapeSpec{Items: absentFrom(a, many, startItems/2)}),
		a.Shape(types.ShapeSpec{List: true, Items: absentFrom(a, many, startItems/2)}),
		a.Shape(types.ShapeSpec{List: true, Unsealed: true, RestKey: a.Int(), RestValue: a.Null(), Items: many}),
		a.Shape(types.ShapeSpec{Items: append(slices.Clone(many), a.ShapeItem(a.IntLit(1), a.True(), false))}),
		a.Shape(types.ShapeSpec{}),
		a.Shape(types.ShapeSpec{Unsealed: true, RestKey: a.String(types.NonEmpty), RestValue: a.Int()}),
		a.Shape(types.ShapeSpec{UnorderedKeys: true, Items: []types.Type{a.ShapeItem(a.IntLit(1), a.Null(), false), a.ShapeItem(a.IntLit(0), a.Null(), true)}}),
		a.Shape(types.ShapeSpec{UnorderedKeys: true, Items: []types.Type{a.ShapeItem(a.IntLit(0), a.Null(), true), a.ShapeItem(a.IntLit(1), a.Null(), true)}}),
		a.Shape(types.ShapeSpec{Items: []types.Type{a.ShapeItem(a.IntLit(1), a.Null(), false), a.ShapeItem(a.IntLit(1), a.True(), false)}}),
	)
}

// absentFrom gives items of which those from a place on may be absent.
func absentFrom(a *types.Arena, items []types.Type, place int) []types.Type {
	items = slices.Clone(items)
	for i, item := range items[place:] {
		items[place+i] = a.ShapeItem(item.Key(), item.Value(), true)
	}
	return items
}

func nullItems(a *types.Arena, count int) []types.Type {
	items := make([]types.Type, count)
	for i := range items {
		items[i] = a.ShapeItem(a.IntLit(int64(i)), a.Null(), false)
	}
	return items
}

// TestWrittenShapesAreLikeBuiltOnes writes items to shapes that were written to
// before, also to older ones, while other types are made in between.
func TestWrittenShapesAreLikeBuiltOnes(t *testing.T) {
	for seed := range uint64(grownSeeds) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			draw, a := rand.New(rand.NewPCG(seed, seed)), types.NewArena()
			var shapes, beside []madeType
			for i := range grownWrites {
				if i%(grownWrites/2) == 0 {
					checkMade(t, beside)
					a.Reset()
					beside, shapes = nil, firstShapes(a)
					first := int(seed) % len(shapes)
					shapes = slices.Concat(shapes[first+1:], shapes[:first+1])
				}
				at := draw.IntN(len(shapes))
				if draw.IntN(writesInARow*(1+int(seed))) > 0 {
					at = len(shapes) - 1
				}
				shape := shapes[at].Type
				checkMade(t, shapes[at:at+1])
				key, value := a.IntLit(int64(shape.Len())), a.IntLit(int64(draw.IntN(grownValues)))
				if seed%2 == 0 || draw.IntN(writtenKeys) == 0 {
					key = a.StringLit(selfClass, strconv.Itoa(draw.IntN(writtenKeys)))
				}
				if draw.IntN(writtenKeys) == 0 {
					value = a.Template(selfClass, selfClass, types.Type{})
				}
				if draw.IntN(grownValues) == 0 {
					beside = append(beside, made(a.Union(a.IntLit(int64(i)), a.StringLit(strconv.Itoa(i))))...)
				}
				if shape.Len() > 0 && draw.IntN(writesInARow) == 0 {
					held := shape.At(draw.IntN(shape.Len()))
					key, value = held.Key(), held.Value()
				}
				for _, sought := range [...]types.Type{key, a.IntLit(int64(draw.IntN(writtenKeys)))} {
					item, ok := a.ItemOf(shape, sought)
					if held, holds := itemWith(shape, sought); item != held || ok != holds {
						t.Fatalf(errFoundItem, i, sought, shape, item, ok, held, holds)
					}
				}
				var got, want types.Type
				if draw.IntN(writesInARow*(1+int(seed))) > 0 {
					got = a.WithItem(shape, key, value)
					want = written(a, shape, key, value)
				} else {
					want = written(a, shape, key, value)
					got = a.WithItem(shape, key, value)
				}
				if got != want {
					t.Fatalf(errWritten, i, got, want)
				}
				shapes = append(shapes, made(got)...)
				if len(shapes) > keptShapes {
					shapes = append(shapes[:draw.IntN(keptShapes)], made(got)...)
				}
			}
			checkMade(t, beside)
		})
	}
}

// TestHeavyShapesAreWrittenLikeBuiltOnes writes light items to shapes that become too
// heavy, with an item of more weight than its share among those before or after.
func TestHeavyShapesAreWrittenLikeBuiltOnes(t *testing.T) {
	a := types.NewArena()
	light, heavy := a.Shape(types.ShapeSpec{Items: nullItems(a, lightItems)}), a.Shape(types.ShapeSpec{Items: nullItems(a, heavyItems)})
	for _, heavyAt := range [...]int{-1, 0, lightWrites / 2, lightWrites - 1, lightWrites} {
		shape := light
		if heavyAt < 0 {
			shape = a.WithItem(light, a.IntLit(0), heavy)
		}
		for i := range lightWrites {
			key, value := a.StringLit(selfClass, strconv.Itoa(i)), a.Null()
			if i == heavyAt {
				value = heavy
			}
			got := a.WithItem(shape, key, value)
			if got != written(a, shape, key, value) {
				t.Fatalf(errWrittenTo, i, shape.Len(), heavyAt)
			}
			shape = got
		}
	}
}

// passedReading counts the items gone through to read each item of a shape.
func passedReading(items int) int {
	a := types.NewArena()
	shape := a.Shape(types.ShapeSpec{Items: nullItems(a, items)})
	for i := range items {
		a.ItemOf(shape, a.IntLit(int64(i)))
	}
	return a.PartsPassed()
}

func TestReadingAShapeGrowsLinearly(t *testing.T) {
	once, twice := passedReading(lightItems), passedReading(2*lightItems)
	if once == 0 || twice > linearGrowth*once {
		t.Errorf(errPassed, lightItems, once, 2*lightItems, twice)
	}
}

// TestItemsThatMayLackAreNotCompared has two shapes that share an item at once. Of the others
// only the ones that a shape needs can still keep them apart.
func TestItemsThatMayLackAreNotCompared(t *testing.T) {
	a, c := types.NewArena(), types.NewChecker(loadHierarchy(t))
	shape := func(needs int, value types.Type) types.Type {
		items := make([]types.Type, writtenKeys)
		for i := range items {
			held := a.String(0)
			if i == needs {
				held = value
			}
			items[i] = a.ShapeItem(a.IntLit(int64(-i)), held, i != needs)
		}
		return a.Shape(types.ShapeSpec{Items: items})
	}
	first, last := shape(1, a.String(0)), shape(writtenKeys-1, a.String(0))
	if c.Disjoint(first, last) || c.PairsRelated() > lightPairs {
		t.Errorf(errLacking, writtenKeys, c.PairsRelated())
	}
	if other := shape(writtenKeys-1, a.Null()); !c.Disjoint(first, other) || !c.Disjoint(other, first) {
		t.Errorf(errSharing, first, other)
	}
}
