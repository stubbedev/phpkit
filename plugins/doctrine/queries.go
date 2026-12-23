package doctrine

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	methodCreateQueryBuilder = "createQueryBuilder"
	methodSelect             = "select"
	methodAddSelect          = "addSelect"
	methodFrom               = "from"
	methodIndexBy            = "indexBy"
	methodJoin               = "join"
	methodInnerJoin          = "innerJoin"
	methodLeftJoin           = "leftJoin"
	methodAdd                = "add"
	methodResetDQLPart       = "resetDQLPart"
	methodResetDQLParts      = "resetDQLParts"
	methodGetQuery           = "getQuery"
	methodGetResult          = "getResult"
	methodExecute            = "execute"
	methodGetOneOrNull       = "getOneOrNullResult"
	methodGetSingleResult    = "getSingleResult"
	methodGetArrayResult     = "getArrayResult"
	methodToIterable         = "toIterable"
	methodGetSingleScalar    = "getSingleScalarResult"
	methodGetScalarResult    = "getScalarResult"
	methodGetSingleColumn    = "getSingleColumnResult"
	methodSetHydrationMode   = "setHydrationMode"

	hydrateBefore        = -1
	hydrateOther         = 0
	hydrateObject        = 1
	hydrateArray         = 2
	repositoryIndexByArg = 1
	fromIndexByArg       = 2
	joinIndexByArg       = 4
	resultModeArg        = 0
	executeModeArg       = 1
	iterableModeArg      = 1
)

const (
	stateFrom = iota
	stateAlias
	stateSelection
	stateLen
)

func (r *resolver) builderUpdates() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(classQueryBuilder, methodSelect), Of: r.selectFields},
		{On: extension.Callees(classQueryBuilder, methodAddSelect), Of: r.addSelect},
		{On: extension.Callees(classQueryBuilder, methodFrom), Of: r.from},
		{On: extension.Callees(classQueryBuilder, methodIndexBy, methodAdd, methodResetDQLPart, methodResetDQLParts), Of: r.forget},
		{On: extension.Callees(classQueryBuilder, methodJoin, methodInnerJoin, methodLeftJoin), Of: r.join},
	}
}

func (r *resolver) queryReturns() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(classEntityRepository, methodCreateQueryBuilder), Of: r.repositoryBuilder},
		{On: extension.Callees(classEntityManager, methodCreateQueryBuilder), Of: r.emptyBuilder},
		{On: extension.Callees(classQueryBuilder, methodGetQuery), Of: r.query},
		{On: extension.Callees(classEntityManager, methodCreateQuery), Of: r.written},
		{On: extension.Callees(classAbstractQuery, methodGetResult), Of: r.result(resultModeArg, true, listed)},
		{On: extension.Callees(classAbstractQuery, methodExecute), Of: r.result(executeModeArg, false, listed)},
		{On: extension.Callees(classAbstractQuery, methodGetOneOrNull), Of: r.result(resultModeArg, false, rowOrNull)},
		{On: extension.Callees(classAbstractQuery, methodGetSingleResult), Of: r.result(resultModeArg, false, single)},
		{On: extension.Callees(classAbstractQuery, methodToIterable), Of: r.result(iterableModeArg, false, iterable)},
		{On: extension.Callees(classAbstractQuery, methodGetArrayResult), Of: r.arrayResult},
		{On: extension.Callees(classAbstractQuery, methodGetSingleScalar), Of: r.singleScalar},
		{On: extension.Callees(classAbstractQuery, methodGetSingleColumn), Of: r.singleColumn},
	}
}

// queryUpdates follow the hydration mode of a query: a call that asks for one
// leaves it to the later calls that do not.
func (r *resolver) queryUpdates() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(classAbstractQuery, methodGetResult), Of: hydrates(resultModeArg, hydrateObject)},
		{On: extension.Callees(classAbstractQuery, methodSetHydrationMode, methodGetOneOrNull, methodGetSingleResult), Of: hydrates(resultModeArg, hydrateBefore)},
		{On: extension.Callees(classAbstractQuery, methodExecute, methodToIterable), Of: hydrates(executeModeArg, hydrateBefore)},
		{On: extension.Callees(classAbstractQuery, methodGetArrayResult, methodGetScalarResult, methodGetSingleScalar, methodGetSingleColumn), Of: hydratesOtherwise},
	}
}

func hydrates(modeArg int, usual int64) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		mode := usual
		if given(c.Args, modeArg) {
			mode = hydrateOther
			if c.Args[modeArg].Kind() == types.KindIntLit {
				mode = c.Args[modeArg].IntValue()
			}
		}
		switch mode {
		case hydrateBefore:
			return types.Type{}, false
		case hydrateObject:
			result, ok := selected(c.Receiver)
			if !ok {
				return types.Type{}, false
			}
			return c.Arena.Named(c.Receiver.Class(), types.Exact, result), true
		}
		return hydratesOtherwise(c)
	}
}

// hydratesOtherwise marks a query that no longer gives objects by a second type
// argument.
func hydratesOtherwise(c analyzer.Call) (types.Type, bool) {
	result, ok := selected(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(c.Receiver.Class(), types.Exact, result, c.Arena.IntLit(hydrateOther)), true
}

type builder struct {
	class                  string
	from, alias, selection types.Type
}

func (b builder) build(dst *types.Arena) types.Type {
	return dst.Named(b.class, types.Exact, b.from, b.alias, b.selection)
}

func (b builder) dql() string {
	var dql strings.Builder
	dql.WriteString(dqlSelect)
	for item := range b.selection.Elems() {
		if dql.Len() > len(dqlSelect) {
			dql.WriteString(dqlListSeparator)
		}
		dql.WriteString(item.Value().Literal())
	}
	dql.WriteString(dqlFrom)
	dql.WriteString(b.from.Class())
	dql.WriteString(dqlSpace)
	dql.WriteString(b.alias.Literal())
	return dql.String()
}

func stateOf(t types.Type) (builder, bool) {
	if t.Kind() != types.KindNamed || t.Len() != stateLen {
		return builder{}, false
	}
	return builder{class: t.Class(), from: t.At(stateFrom), alias: t.At(stateAlias), selection: t.At(stateSelection)}, true
}

func (r *resolver) repositoryBuilder(c analyzer.Call) (types.Type, bool) {
	o, ok := r.owner(c.Receiver)
	if !ok || len(c.Args) == 0 || c.Args[0].Kind() != types.KindStringLit || given(c.Args, repositoryIndexByArg) || c.Returns.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	alias := c.Arena.Import(c.Args[0])
	b := builder{class: c.Returns.Class(), from: c.Arena.Named(o.model.class, types.Exact), alias: alias}
	return r.withSelection(c.Arena, b, types.Type{}, c.Args[:1]), true
}

func (r *resolver) emptyBuilder(c analyzer.Call) (types.Type, bool) {
	if c.Returns.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	null := c.Arena.Null()
	return builder{class: c.Returns.Class(), from: null, alias: null, selection: null}.build(c.Arena), true
}

func given(args []types.Type, at int) bool {
	return len(args) > at && args[at].Kind() != types.KindNull
}

func (r *resolver) selectFields(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return r.withSelection(c.Arena, b, types.Type{}, c.Args), true
}

func (r *resolver) addSelect(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return r.withSelection(c.Arena, b, b.selection, c.Args), true
}

func (r *resolver) withSelection(dst *types.Arena, b builder, prior types.Type, args []types.Type) types.Type {
	r.items = r.items[:0]
	if prior.Kind() == types.KindShape {
		for item := range prior.Elems() {
			r.items = append(r.items, dst.Import(item))
		}
	}
	for _, a := range args {
		if a.Kind() != types.KindStringLit {
			return dst.Named(b.class, types.Exact)
		}
		r.items = append(r.items, dst.ShapeItem(dst.IntLit(int64(len(r.items))), dst.Import(a), false))
	}
	b.selection = dst.Shape(types.ShapeSpec{Items: r.items, List: true})
	return b.build(dst)
}

func (r *resolver) from(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	plain := c.Arena.Named(b.class, types.Exact)
	if b.from.Kind() != types.KindNull || len(c.Args) <= stateAlias || c.Args[1].Kind() != types.KindStringLit || given(c.Args, fromIndexByArg) {
		return plain, true
	}
	class, ok := extension.Text(c.Args[0])
	if !ok {
		return plain, true
	}
	m, ok := r.entity(class)
	if !ok {
		return plain, true
	}
	b.from, b.alias = c.Arena.Named(m.class, types.Exact), c.Arena.Import(c.Args[1])
	return b.build(c.Arena), true
}

func (r *resolver) forget(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(b.class, types.Exact), true
}

func (r *resolver) join(c analyzer.Call) (types.Type, bool) {
	if !given(c.Args, joinIndexByArg) {
		return types.Type{}, false
	}
	return r.forget(c)
}

func (r *resolver) query(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok || b.from.Kind() != types.KindNamed || b.alias.Kind() != types.KindStringLit || b.selection.Kind() != types.KindShape {
		return types.Type{}, false
	}
	return r.queryOf(c, b.dql())
}

// written is the query that DQL in a literal asks for.
func (r *resolver) written(c analyzer.Call) (types.Type, bool) {
	i, ok := extension.Argument(c, dqlArg, paramDQL)
	if !ok || c.Args[i].Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	return r.queryOf(c, c.Args[i].Literal())
}

func (r *resolver) queryOf(c analyzer.Call, dql string) (types.Type, bool) {
	if c.Returns.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	row, ok := r.rowsOf(c.Arena, dql)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(c.Returns.Class(), types.Exact, row), true
}

// rowIn is the row of rows, which are an array where INDEX BY gives them keys.
func rowIn(rows types.Type) types.Type {
	if rows.Kind() == types.KindArray {
		return rows.Value()
	}
	return rows
}

// listed gives a row for each of rows, with the keys they have.
func listed(a *types.Arena, rows, row types.Type) types.Type {
	if rows.Kind() == types.KindArray {
		return a.Array(a.Import(rows.Key()), row, types.MaybeEmpty)
	}
	return listOf(a, row)
}

func rowOrNull(a *types.Arena, _, row types.Type) types.Type { return oneOrNull(a, row) }

func single(_ *types.Arena, _, row types.Type) types.Type { return row }

func iterable(a *types.Arena, _, row types.Type) types.Type {
	return a.Iterable(a.Mixed(types.MixedAny), row)
}

// result is what a method gives that hydrates as its argument says, and without
// one always objects or what the query was last told.
func (r *resolver) result(modeArg int, always bool, shape func(a *types.Arena, rows, row types.Type) types.Type) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		rows, ok := selected(c.Receiver)
		if !ok || !always && !given(c.Args, modeArg) && c.Receiver.Len() != 1 {
			return types.Type{}, false
		}
		row, ok := r.hydrated(c.Arena, c.Args, modeArg, rowIn(rows))
		if !ok {
			return types.Type{}, false
		}
		return shape(c.Arena, rows, row), true
	}
}

// selected is what a query selects, hydrated as objects.
func selected(query types.Type) (types.Type, bool) {
	if query.IsNil() || query.Kind() != types.KindNamed || query.Len() == 0 {
		return types.Type{}, false
	}
	return query.At(0), true
}

func (r *resolver) hydrated(dst *types.Arena, args []types.Type, at int, result types.Type) (types.Type, bool) {
	if !given(args, at) {
		return dst.Import(result), true
	}
	mode := args[at]
	if mode.Kind() != types.KindIntLit {
		return types.Type{}, false
	}
	switch mode.IntValue() {
	case hydrateObject:
		return dst.Import(result), true
	case hydrateArray:
		return r.arrayRow(dst, result), true
	}
	return types.Type{}, false
}

// arrayRow is the row with an array for each entity.
func (r *resolver) arrayRow(dst *types.Arena, row types.Type) types.Type {
	if row.Kind() != types.KindShape {
		return entityRow(dst)
	}
	r.items = r.items[:0]
	for item := range row.Elems() {
		r.items = append(r.items, dst.ShapeItem(dst.Import(item.Key()), r.arrayValue(dst, item.Value()), false))
	}
	return dst.Shape(types.ShapeSpec{Items: r.items, UnorderedKeys: true})
}

func (r *resolver) arrayValue(dst *types.Arena, value types.Type) types.Type {
	if value.Kind() == types.KindNamed {
		if _, ok := r.entity(value.Class()); ok {
			return entityRow(dst)
		}
	}
	return dst.Import(value)
}

func entityRow(dst *types.Arena) types.Type {
	return dst.Array(dst.String(0), dst.Mixed(types.MixedAny), types.MaybeEmpty)
}

func (r *resolver) arrayResult(c analyzer.Call) (types.Type, bool) {
	rows, ok := selected(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return listed(c.Arena, rows, r.arrayRow(c.Arena, rowIn(rows))), true
}

func (r *resolver) singleScalar(c analyzer.Call) (types.Type, bool) {
	if t, ok := r.onlyColumn(c); ok {
		return t, true
	}
	return c.Arena.Import(r.scalar), true
}

func (r *resolver) singleColumn(c analyzer.Call) (types.Type, bool) {
	t, ok := r.onlyColumn(c)
	if !ok {
		return types.Type{}, false
	}
	return listOf(c.Arena, t), true
}

// onlyColumn is the value of the one column a query selects, as the database
// gives it: scalar results are not converted.
func (r *resolver) onlyColumn(c analyzer.Call) (types.Type, bool) {
	rows, ok := selected(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	result := rowIn(rows)
	if result.Kind() != types.KindShape || result.Len() != 1 {
		return types.Type{}, false
	}
	var raw []types.Type
	for atom := range result.At(0).Value().Atoms() {
		t, ok := r.stored(c.Arena, atom)
		if !ok {
			return types.Type{}, false
		}
		raw = append(raw, t)
	}
	return c.Arena.Union(raw...), true
}

// stored is what the drivers give for a column whose field has the type. They
// disagree on booleans and on numbers with decimals.
func (r *resolver) stored(dst *types.Arena, field types.Type) (types.Type, bool) {
	switch field.Kind() {
	case types.KindNull, types.KindInt, types.KindIntLit:
		return dst.Import(field), true
	case types.KindBool, types.KindTrue, types.KindFalse:
		return dst.Union(dst.Bool(), dst.IntRange(types.Range{Min: 0, Max: 1, HasMin: true, HasMax: true})), true
	case types.KindFloat:
		return dst.Union(dst.Int(), dst.Float(), dst.String(types.Numeric)), true
	case types.KindString:
		if field.StringFlags()&types.Numeric != 0 {
			return dst.Union(dst.Int(), dst.Float(), dst.String(types.Numeric)), true
		}
		return dst.String(0), true
	case types.KindNamed:
		k, ok := r.cb.Class(field.Class())
		if !ok {
			return types.Type{}, false
		}
		if k.Decl().Kind() == symbols.Enum && !k.Decl().Backing().IsNil() {
			return dst.Import(k.Decl().Backing()), true
		}
		return dst.String(0), k.Extends(token.TextDateTimeInterface) || k.Extends(token.TextDateInterval)
	}
	return types.Type{}, false
}
