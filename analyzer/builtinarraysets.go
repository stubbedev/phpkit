package analyzer

import (
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// scannedItems is up to how many items of another array are looked at for each of the first one.
const scannedItems = 8

type comparedArrays struct {
	keys, values, intersects bool
}

func (o comparedArrays) returns(c Call) (types.Type, bool) {
	if shape, ok := o.shape(c); ok {
		return shape, true
	}
	return arrayKeptFirst(c)
}

func (o comparedArrays) shape(c Call) (types.Type, bool) {
	if len(c.Args) < 2 || spreads(c.args) {
		return types.Type{}, false
	}
	given := c.Args[0]
	if given.Kind() != types.KindShape || given.Unsealed() {
		return types.Type{}, false
	}
	for i := range c.Args[1:] {
		if t, ok := c.arg(i + 1); !ok || !c.from.allOf(t, isArray) {
			return types.Type{}, false
		}
	}
	a := c.from
	others := make([]comparedItems, len(c.Args)-1)
	for i, other := range c.Args[1:] {
		others[i] = o.itemsOf(other)
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	changed := false
	for item := range given.Elems() {
		kept := o.keeps(c, others, item)
		if kept == trinaryNo {
			changed = true
			continue
		}
		if kept == trinaryMaybe && !item.Optional() {
			changed = true
			item = c.Arena.ShapeItem(item.Key(), item.Value(), true)
		}
		a.typeBuf = append(a.typeBuf, item)
	}
	if !changed {
		return given, true
	}
	return c.Arena.Shape(types.ShapeSpec{Items: a.typeBuf[mark:], UnorderedKeys: !given.KeyOrderKnown()}), true
}

func (o comparedArrays) keeps(c Call, others []comparedItems, item types.Type) trinary {
	kept := trinaryYes
	for i := range others {
		held := others[i].holds(c, item)
		if !o.intersects {
			held = held.not()
		}
		kept = min(kept, held)
	}
	return kept
}

// comparedItems finds the items of an array that may be the same as another one by the text of what
// is compared first. The others are those of which that is not one known text.
type comparedItems struct {
	comparedArrays
	array  types.Type
	texts  map[string][]types.Type
	others []types.Type
}

func (o comparedArrays) itemsOf(array types.Type) comparedItems {
	in := comparedItems{comparedArrays: o, array: array}
	if array.Kind() != types.KindShape || array.Len() <= scannedItems {
		return in
	}
	in.texts = make(map[string][]types.Type, array.Len())
	for candidate := range array.Elems() {
		if text, ok := literalText(o.first(candidate)); ok {
			in.texts[text] = append(in.texts[text], candidate)
		} else {
			in.others = append(in.others, candidate)
		}
	}
	return in
}

// first gives what of an item is compared first.
func (o comparedArrays) first(item types.Type) types.Type {
	if o.keys {
		return item.Key()
	}
	return item.Value()
}

func (in *comparedItems) holds(c Call, item types.Type) trinary {
	if in.array.Kind() != types.KindShape {
		key, value := c.from.keyValue(in.array)
		return min(in.same(item, key, value), trinaryMaybe)
	}
	var held trinary
	if text, ok := literalText(in.first(item)); ok && in.texts != nil {
		held = max(in.among(slices.Values(in.texts[text]), item), in.among(slices.Values(in.others), item))
	} else {
		held = in.among(in.array.Elems(), item)
	}
	if !in.array.Unsealed() {
		return held
	}
	return max(held, min(in.same(item, in.array.Key(), in.array.Value()), trinaryMaybe))
}

func (in *comparedItems) among(candidates iter.Seq[types.Type], item types.Type) trinary {
	held := trinaryNo
	for candidate := range candidates {
		same := in.same(item, candidate.Key(), candidate.Value())
		if candidate.Optional() {
			same = min(same, trinaryMaybe)
		}
		if held = max(held, same); held == trinaryYes {
			break
		}
	}
	return held
}

func (o comparedArrays) same(item, key, value types.Type) trinary {
	same := trinaryYes
	if o.keys {
		same = sameText(item.Key(), key)
	}
	if o.values {
		same = min(same, sameText(item.Value(), value))
	}
	return same
}

func sameText(x, y types.Type) trinary {
	if x.IsNil() || y.IsNil() {
		return trinaryMaybe
	}
	equal, differ := false, false
	for left := range x.Atoms() {
		for right := range y.Atoms() {
			l, okLeft := literalText(left)
			r, okRight := literalText(right)
			if !okLeft || !okRight {
				return trinaryMaybe
			}
			equal = equal || l == r
			differ = differ || l != r
		}
	}
	switch {
	case !equal:
		return trinaryNo
	case differ:
		return trinaryMaybe
	}
	return trinaryYes
}

func literalText(t types.Type) (string, bool) {
	value, ok := t.ScalarValue()
	if !ok || isFloat(t) && t.FloatValue() == 0 {
		return token.TextNone, false
	}
	return value.StringCast()
}
