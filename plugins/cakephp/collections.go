package cakephp

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

const (
	mapMethod       = "map"
	appendMethod    = "append"
	prependMethod   = "prepend"
	insertMethod    = "insert"
	throughMethod   = "through"
	paramCallback   = "callback"
	paramItems      = "items"
	collectionArgs  = 2
	collectionKey   = 0
	collectionValue = 1
)

// collectionReturns are the methods whose documented return keeps the value type
// of the collection although the method changes the values.
func (r *resolver) collectionReturns() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(classCollection, mapMethod), Of: mapped},
		{On: extension.Callees(classCollection, appendMethod, prependMethod), Of: extended},
		{On: extension.Callees(classCollection, insertMethod), Of: inserted},
		{On: extension.Callees(classCollection, throughMethod), Of: r.through},
	}
}

func holding(c analyzer.Call, value func(old types.Type) types.Type) (types.Type, bool) {
	if c.Returns.Kind() != types.KindNamed || c.Returns.Len() != collectionArgs {
		return types.Type{}, false
	}
	return c.Arena.Named(c.Returns.Class(), types.Exact, c.Returns.At(0), value(c.Returns.At(collectionValue))), true
}

func returned(c analyzer.Call) types.Type {
	callback := extension.ArgNamed(c, 0, paramCallback)
	if callback.Kind() != types.KindCallable || callback.Return().IsNil() {
		return c.Arena.Mixed(types.MixedAny)
	}
	return callback.Return()
}

func mapped(c analyzer.Call) (types.Type, bool) {
	return holding(c, func(types.Type) types.Type { return returned(c) })
}

func extended(c analyzer.Call) (types.Type, bool) {
	if c.Returns.Kind() != types.KindNamed || c.Returns.Len() != collectionArgs {
		return types.Type{}, false
	}
	a := c.Arena
	key, value := entriesOf(a, extension.ArgNamed(c, 0, paramItems))
	return a.Named(c.Returns.Class(), types.Exact, a.Union(c.Returns.At(collectionKey), key), a.Union(c.Returns.At(collectionValue), value)), true
}

func entriesOf(a *types.Arena, items types.Type) (key, value types.Type) {
	switch items.Kind() {
	case types.KindArray, types.KindList:
		if value := items.Value(); !value.IsNil() {
			return a.ArrayKey(), value
		}
	case types.KindShape:
		if items.Unsealed() {
			return a.ArrayKey(), a.Mixed(types.MixedAny)
		}
		values := make([]types.Type, 0, items.Len())
		for item := range items.Elems() {
			values = append(values, item.Value())
		}
		return a.ArrayKey(), a.Union(values...)
	case types.KindNamed:
		if items.Len() == collectionArgs {
			return items.At(collectionKey), items.At(collectionValue)
		}
	}
	return a.Mixed(types.MixedAny), a.Mixed(types.MixedAny)
}

func inserted(c analyzer.Call) (types.Type, bool) {
	return holding(c, func(old types.Type) types.Type {
		return c.Arena.Map(old, func(atom types.Type) (types.Type, bool) {
			switch atom.Kind() {
			case types.KindArray, types.KindList, types.KindShape:
				return c.Arena.MixedArray(types.MaybeEmpty), true
			}
			return types.Type{}, false
		})
	})
}

func (r *resolver) through(c analyzer.Call) (types.Type, bool) {
	if result := returned(c); result.Kind() == types.KindNamed {
		if k, ok := r.cb.Class(result.Class()); ok && k.Extends(classCollection) {
			return c.Arena.Import(result), true
		}
	}
	mixed := c.Arena.Mixed(types.MixedAny)
	return c.Arena.Named(classCollection, types.Exact, mixed, mixed), true
}
