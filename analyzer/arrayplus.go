package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/types"
)

const shapePlusLimit = 256

func isSealedShape(t types.Type) bool { return t.Kind() == types.KindShape && !t.Unsealed() }

func (a *Analyzer) arrayPlus(l, r types.Type) types.Type {
	ar := a.arena
	if a.allOf(l, isSealedShape) && a.allOf(r, isSealedShape) && l.NumAtoms()+r.NumAtoms() < shapePlusLimit {
		mark := len(a.typeBuf)
		defer func() { a.typeBuf = a.typeBuf[:mark] }()
		for right := range r.Atoms() {
			for left := range l.Atoms() {
				a.typeBuf = append(a.typeBuf, a.shapePlus(left, right))
			}
		}
		return ar.Union(a.typeBuf[mark:]...)
	}
	kl, vl := a.keyValue(l)
	kr, vr := a.keyValue(r)
	size := types.MaybeEmpty
	if a.allOf(l, nonEmptyArray) || a.allOf(r, nonEmptyArray) {
		size = types.NonEmptySize
	}
	if a.allOf(l, types.Type.IsList) && a.allOf(r, types.Type.IsList) {
		return ar.List(ar.Union(vl, vr), size)
	}
	return ar.Array(ar.Union(kl, kr), ar.Union(vl, vr), size)
}

func (a *Analyzer) shapePlus(left, right types.Type) types.Type {
	ar := a.arena
	spec := left.Spec()
	items := slices.Clone(spec.Items)
	rightItems := slices.Collect(right.Elems())
	for i, item := range items {
		if !item.Optional() {
			continue
		}
		at := slices.IndexFunc(rightItems, func(other types.Type) bool { return types.Equal(other.Key(), item.Key()) })
		if at < 0 {
			continue
		}
		other := rightItems[at]
		items[i] = ar.ShapeItem(item.Key(), ar.Union(item.Value(), other.Value()), other.Optional())
	}
	for _, other := range rightItems {
		if !slices.ContainsFunc(spec.Items, func(item types.Type) bool { return types.Equal(item.Key(), other.Key()) }) {
			items = append(items, other)
		}
	}
	return ar.Shape(types.ShapeSpec{Items: items, NonEmpty: left.NonEmpty() || right.NonEmpty()})
}
