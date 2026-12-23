package wordpress

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	wpListFilter = "wp_list_filter"
	wpListPluck  = "wp_list_pluck"
	indexKeyArg  = 2
)

func listReturns() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(token.TextNone, wpListFilter), Of: listFilterType},
		{On: extension.Callees(token.TextNone, wpListPluck), Of: listPluckType},
	}
}

// rows are the keys and items of a list that may not be empty for sure.
func rows(c analyzer.Call) (key, row types.Type, ok bool) {
	list := extension.Arg(c, firstArg)
	if list.IsNil() {
		return types.Type{}, types.Type{}, false
	}
	for atom := range list.Atoms() {
		switch atom.Kind() {
		case types.KindArray, types.KindList, types.KindShape:
		default:
			return types.Type{}, types.Type{}, false
		}
	}
	key, row = c.Iterated(list)
	return key, row, row.Kind() != types.KindNever
}

func listFilterType(c analyzer.Call) (types.Type, bool) {
	key, row, ok := rows(c)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Array(key, row, types.MaybeEmpty), true
}

func listPluckType(c analyzer.Call) (types.Type, bool) {
	key, row, ok := rows(c)
	field, literal := extension.Text(extension.Arg(c, valueArg))
	if !ok || !literal {
		return types.Type{}, false
	}
	a := c.Arena
	value, certain, ok := c.Column(row, field)
	switch {
	case !ok:
		return types.Type{}, false
	case !certain:
		value = a.Union(value, a.Null())
	}
	if index := extension.Arg(c, indexKeyArg); !index.IsNil() && index.Kind() != types.KindNull {
		key = a.ArrayKey()
	}
	return a.Array(key, value, types.MaybeEmpty), true
}
