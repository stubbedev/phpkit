package types

import "slices"

const shapePlusLimit = 256

func KeyedShape(t Type) bool {
	return t.Kind() == KindShape && (!t.Unsealed() || !t.IsList())
}

func (c *Checker) ArrayPlus(a *Arena, l, r Type) (Type, bool) {
	if sum, ok := c.ShapePlus(a, l, r); ok {
		return sum, true
	}
	if l.IsNil() || r.IsNil() || !allAtoms(l, isArray) || !allAtoms(r, isArray) {
		return Type{}, false
	}
	return a.MixedArray(size(allAtoms(l, Type.NonEmpty) || allAtoms(r, Type.NonEmpty))), true
}

func isArray(t Type) bool { return arrayKinds.has(t.Kind()) }

func (c *Checker) ShapePlus(a *Arena, l, r Type) (Type, bool) {
	if l.IsNil() || r.IsNil() || !allAtoms(l, KeyedShape) || !allAtoms(r, KeyedShape) || l.NumAtoms()+r.NumAtoms() >= shapePlusLimit {
		return Type{}, false
	}
	mark := len(a.parts)
	defer a.drop(mark)
	for right := range r.Atoms() {
		for left := range l.Atoms() {
			a.parts = append(a.parts, c.shapePlus(a, left, right))
		}
	}
	return a.Union(a.parts[mark:]...), true
}

func (c *Checker) shapePlus(a *Arena, left, right Type) Type {
	items := slices.Collect(left.Elems())
	known := len(items)
	rightItems := slices.Collect(right.Elems())
	for i, item := range items {
		if !item.Optional() {
			continue
		}
		at := slices.IndexFunc(rightItems, func(other Type) bool { return Equal(other.Key(), item.Key()) })
		if at < 0 {
			items[i] = c.orRest(a, right, item)
			continue
		}
		other := rightItems[at]
		items[i] = a.ShapeItem(item.Key(), a.Union(item.Value(), other.Value()), other.Optional())
	}
	for _, other := range rightItems {
		if !slices.ContainsFunc(items[:known], func(item Type) bool { return Equal(item.Key(), other.Key()) }) {
			items = append(items, c.orRest(a, left, other))
		}
	}
	plus := ShapeSpec{Items: items, NonEmpty: left.NonEmpty() || right.NonEmpty(), Unsealed: left.Unsealed() || right.Unsealed()}
	switch {
	case !left.Unsealed():
		plus.RestKey, plus.RestValue = right.Key(), right.Value()
	case !right.Unsealed():
		plus.RestKey, plus.RestValue = left.Key(), left.Value()
	default:
		plus.RestKey, plus.RestValue = a.WithRest(left, right.Key(), right.Value())
	}
	return a.Shape(plus)
}

func (c *Checker) orRest(a *Arena, shape, item Type) Type {
	if !shape.Unsealed() || !shape.Key().IsNil() && !c.MayBeKey(shape.Key(), item.Key()) {
		return item
	}
	rest := shape.Value()
	if rest.IsNil() {
		rest = a.Mixed(MixedAny)
	}
	return a.ShapeItem(item.Key(), a.Union(rest, item.Value()), item.Optional())
}

func (a *Arena) WithRest(shape, key, value Type) (restKey, restValue Type) {
	if shape.Value().IsNil() || value.IsNil() {
		return Type{}, Type{}
	}
	return a.Union(shape.Key(), key), a.Union(shape.Value(), value)
}

func (c *Checker) MayBeKey(key, itemKey Type) bool {
	if key.IsNil() || !allAtoms(key, func(atom Type) bool { return atom.is(literalKeys) }) {
		return c.Contains(key, itemKey)
	}
	for atom := range key.Atoms() {
		if Equal(atom, itemKey) {
			return true
		}
	}
	return false
}
