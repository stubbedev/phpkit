package laravel

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	isEmptyMethod         = "isEmpty"
	isNotEmptyMethod      = "isNotEmpty"
	allMethod             = "all"
	valuesMethod          = "values"
	groupByMethod         = "groupBy"
	keysMethod            = "keys"
	keyByMethod           = "keyBy"
	toArrayMethod         = "toArray"
	reverseMethod         = "reverse"
	takeMethod            = "take"
	skipMethod            = "skip"
	sliceMethod           = "slice"
	orderedChunkByID      = "orderedChunkById"
	callbackParam         = "callback"
	whereMethod           = "where"
	orWhereMethod         = "orWhere"
	whereInMethod         = "whereIn"
	whereNotInMethod      = "whereNotIn"
	whereNullMethod       = "whereNull"
	whereNotNullMethod    = "whereNotNull"
	whereBetweenMethod    = "whereBetween"
	whereKeyMethod        = "whereKey"
	whereHasMethod        = "whereHas"
	whereDoesntHaveMethod = "whereDoesntHave"
	hasMethod             = "has"
	withoutMethod         = "without"
	withCountMethod       = "withCount"
	orderByMethod         = "orderBy"
	orderByDescMethod     = "orderByDesc"
	latestMethod          = "latest"
	oldestMethod          = "oldest"
	addSelectMethod       = "addSelect"
	joinMethod            = "join"
	leftJoinMethod        = "leftJoin"
	limitMethod           = "limit"
	offsetMethod          = "offset"
	forPageMethod         = "forPage"
	distinctMethod        = "distinct"
)

var rowCollection = analyzer.Holder{Class: classCollection, Empty: isEmptyMethod, Filled: isNotEmptyMethod}

// The methods of a collection by what they give. Those that are asked for an attribute of the items
// may run an accessor, and so may one that makes arrays of them. The other ones that ask may compare
// an item with what they are passed.
var (
	collectionReads   = []string{isEmptyMethod, isNotEmptyMethod, countMethod, firstMethod, lastMethod}
	collectionAsks    = []string{containsMethod, doesntContain, everyMethod, someMethod}
	collectionTotals  = []string{sumMethod, maxMethod, minMethod, avgMethod, averageMethod}
	collectionSome    = []string{filterMethod, rejectMethod, takeMethod, skipMethod, sliceMethod}
	collectionMatches = []string{whereMethod}
	collectionSame    = []string{allMethod, valuesMethod, reverseMethod}
	collectionSorts   = []string{sortByMethod, sortByDesc}
	collectionMany    = []string{keysMethod}
	collectionGiven   = []string{mapMethod}
	collectionReadsOf = []string{keyByMethod, pluckMethod, uniqueMethod}
	collectionArrays  = []string{toArrayMethod}
)

// chunkingClasses are those that have methods of their own which go through a query in chunks.
var chunkingClasses = []string{classEloquentBuilder, classQueryBuilder, classBelongsToMany, classHasManyThrough}

// queryChains are the methods of a query that give the query itself.
var queryChains = []string{
	whereMethod, orWhereMethod, whereInMethod, whereNotInMethod, whereNullMethod, whereNotNullMethod, whereBetweenMethod, whereKeyMethod, whereHasMethod, whereDoesntHaveMethod, hasMethod, withMethod, withoutMethod, withCountMethod,
	orderByMethod, orderByDescMethod, latestMethod, oldestMethod, selectMethod, addSelectMethod, joinMethod, leftJoinMethod, limitMethod, offsetMethod, takeMethod, skipMethod, forPageMethod, distinctMethod,
}

func ofCollections(names []string) []analyzer.Callee {
	return slices.Concat(extension.Callees(classCollection, names...), extension.Callees(classEloquentCollect, names...))
}

func (r *resolver) collectionHoldings() []analyzer.HolderExtension {
	always := func(h analyzer.Holding) func(analyzer.Call) analyzer.Holding {
		return func(analyzer.Call) analyzer.Holding { return h }
	}
	return []analyzer.HolderExtension{
		extension.Holding{On: ofCollections(collectionReads), In: rowCollection, Of: always(analyzer.HoldingUntold)},
		extension.Holding{On: ofCollections(collectionAsks), In: rowCollection, Of: always(analyzer.HoldingUntold), Running: true},
		extension.Holding{On: ofCollections(collectionTotals), In: rowCollection, Of: always(analyzer.HoldingUntold), Running: true, Plain: r.readsPlainly},
		extension.Holding{On: ofCollections(collectionSome), In: rowCollection, Of: always(analyzer.HoldsSome)},
		extension.Holding{On: ofCollections(collectionMatches), In: rowCollection, Of: always(analyzer.HoldsSome), Running: true, Plain: r.readsPlainly},
		extension.Holding{On: ofCollections(collectionSame), In: rowCollection, Of: always(analyzer.HoldsSame)},
		extension.Holding{On: ofCollections(collectionSorts), In: rowCollection, Of: always(analyzer.HoldsSame), Running: true, Plain: r.readsPlainly},
		extension.Holding{On: ofCollections(collectionMany), In: rowCollection, Of: always(analyzer.HoldsAsMany)},
		extension.Holding{On: ofCollections(collectionGiven), In: rowCollection, Of: always(analyzer.HoldsGiven)},
		extension.Holding{On: ofCollections(collectionReadsOf), In: rowCollection, Of: always(analyzer.HoldsAsMany), Running: true, Plain: r.readsPlainly},
		extension.Holding{On: ofCollections(collectionArrays), In: rowCollection, Of: always(analyzer.HoldsAsMany), Running: true, Plain: r.listsPlainly},
		extension.Holding{On: ofCollections([]string{chunkMethod}), In: rowCollection, Of: chunksHeld},
		extension.Holding{On: ofCollections([]string{groupByMethod}), In: rowCollection, Of: r.groupsHeld, Running: true, Plain: r.readsPlainly},
	}
}

// chunksHeld tells of the chunks of a collection, of which there are none for a size below one.
func chunksHeld(c analyzer.Call) analyzer.Holding {
	if len(c.Args) == 0 || c.Names[0] != token.TextNone || c.Args[0].Kind() != types.KindIntLit || c.Args[0].IntValue() < 1 {
		return analyzer.HoldsPartsOrNone
	}
	return analyzer.HoldsParts
}

// groupsHeld tells of the groups of a collection. An item for which the key is an empty array is in
// none of them. The new items that are known of here are the rows of a query.
func (r *resolver) groupsHeld(c analyzer.Call) analyzer.Holding {
	if len(c.Args) == 0 || c.Names[0] != token.TextNone {
		return analyzer.HoldsSome
	}
	by := c.Args[0]
	if by.Kind() != types.KindStringLit {
		if by.Kind() == types.KindCallable && by.Form() == types.Closure || by.Kind() == types.KindString {
			return analyzer.HoldsPartsOrNone
		}
		return analyzer.HoldsSome
	}
	if r.readsArray(c.Items, by.Literal()) {
		return analyzer.HoldsPartsOrNone
	}
	return analyzer.HoldsPartsOfNew
}

func chunkPassings() []analyzer.PassingExtension {
	var on []analyzer.Callee
	for _, class := range chunkingClasses {
		on = append(on, extension.Callees(class, chunkMethod, chunkByIDMethod, chunkByIDDesc, orderedChunkByID)...)
	}
	return []analyzer.PassingExtension{extension.Passing{On: on, Of: func(_ analyzer.Call, lambda string) (int, bool) { return 0, lambda == callbackParam }}}
}

func (r *resolver) queryGivings() []analyzer.GivingExtension {
	onQueries := func(names ...string) []analyzer.Callee {
		return slices.Concat(extension.Callees(classEloquentBuilder, names...), extension.Callees(classQueryBuilder, names...))
	}
	return []analyzer.GivingExtension{
		extension.Giving{On: extension.Callees(classModel, queryMethod, newQueryMethod), New: true, Of: r.rowsOfModel},
		extension.Giving{On: onQueries(queryChains...), Of: rowsOfQuery},
		extension.Giving{On: onQueries(getMethod), New: true, Of: rowsOfQuery},
	}
}
