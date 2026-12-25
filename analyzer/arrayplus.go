package analyzer

import "github.com/stubbedev/phpkit/types"

func itemized(t types.Type) bool { return types.KeyedShape(t) && t.Len() > 0 }

func (a *Analyzer) arrayPlus(l, r types.Type) types.Type {
	ar := a.arena
	if a.features&FeatureSealShapes != 0 && a.allOf(l, itemized) && !a.allOf(r, types.KeyedShape) {
		rest := types.ShapeSpec{Unsealed: true}
		rest.RestKey, rest.RestValue = a.keyValue(r)
		r = ar.Shape(rest)
	}
	if plus, ok := a.check.ShapePlus(ar, l, r); ok {
		return plus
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

func addable(atom types.Type) bool {
	return isArray(atom) || isNumber(atom) || isBoolean(atom) || isString(atom)
}

func (a *Analyzer) partlyArrayPlus(l, r types.Type) types.Type {
	if a.allOf(l, isArray) || a.allOf(r, isArray) {
		size := types.MaybeEmpty
		if a.allOf(l, nonEmptyArray) || a.allOf(r, nonEmptyArray) {
			size = types.NonEmptySize
		}
		return a.arena.MixedArray(size)
	}
	if !a.allOf(l, addable) || !a.allOf(r, addable) {
		return a.arena.Mixed(types.MixedAny)
	}
	return a.arena.Union(l, r)
}

func (a *Analyzer) mixedArrayPlus(other types.Type) types.Type {
	switch {
	case a.allOf(other, isArray):
		return a.arena.MixedArray(sizeOf(a.allOf(other, nonEmptyArray)))
	case a.allOf(other, addable):
		return other
	}
	return types.Type{}
}
