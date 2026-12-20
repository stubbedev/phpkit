package types

import (
	"cmp"
	"slices"
)

func ordersKeys(shape Type) bool { return shape.KeyOrderKnown() && shape.Len() > 1 && !shape.IsList() }

func sharesKeyOrder(x, y Type) bool {
	if !x.KeyOrderKnown() || !y.KeyOrderKnown() {
		return false
	}
	last := -1
	for item := range x.Elems() {
		at, ok := keyPosition(y, item.Key())
		if !ok {
			continue
		}
		if at < last {
			return false
		}
		last = at
	}
	return true
}

func keyPosition(shape, key Type) (int, bool) {
	for at := range shape.Len() {
		if Equal(shape.At(at).Key(), key) {
			return at, true
		}
	}
	return 0, false
}

func listsKeys(shape Type, items []Type) bool {
	return !slices.ContainsFunc(items, func(item Type) bool {
		_, ok := keyPosition(shape, item.Key())
		return !ok
	})
}

func interleavedKeys(x, y Type) []Type {
	keys := make([]Type, 0, x.Len()+y.Len())
	for i, j := 0, 0; i < x.Len() || j < y.Len(); {
		if i < x.Len() {
			if key := x.At(i).Key(); !holdsKey(y, key) {
				keys, i = append(keys, key), i+1
				continue
			}
		}
		if j < y.Len() {
			if key := y.At(j).Key(); !holdsKey(x, key) {
				keys, j = append(keys, key), j+1
				continue
			}
		}
		keys, i, j = append(keys, x.At(i).Key()), i+1, j+1
	}
	return keys
}

func holdsKey(shape, key Type) bool {
	_, ok := keyPosition(shape, key)
	return ok
}

func inKeyOrder(items, keys []Type) {
	slices.SortStableFunc(items, func(p, q Type) int {
		return cmp.Compare(slices.IndexFunc(keys, func(k Type) bool { return Equal(k, p.Key()) }), slices.IndexFunc(keys, func(k Type) bool { return Equal(k, q.Key()) }))
	})
}

func shapeKeys(shape Type) []Type {
	keys := make([]Type, 0, shape.Len())
	for item := range shape.Elems() {
		keys = append(keys, item.Key())
	}
	return keys
}
