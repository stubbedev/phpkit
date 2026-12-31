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
// may run an accessor, and so may one that makes arrays of them.
var (
	collectionReads   = []string{isEmptyMethod, isNotEmptyMethod, countMethod, firstMethod, lastMethod}
	collectionAsks    = []string{containsMethod, doesntContain, everyMethod, someMethod, sumMethod, maxMethod, minMethod, avgMethod, averageMethod}
	collectionSome    = []string{filterMethod, rejectMethod, takeMethod, skipMethod, sliceMethod}
	collectionMatches = []string{whereMethod}
	collectionSame    = []string{allMethod, valuesMethod, reverseMethod}
	collectionSorts   = []string{sortByMethod, sortByDesc}
	collectionMany    = []string{mapMethod, keysMethod}
	collectionReadsOf = []string{keyByMethod, toArrayMethod, pluckMethod, uniqueMethod}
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

func collectionHoldings() []analyzer.HolderExtension {
	always := func(h analyzer.Holding) func(analyzer.Call) analyzer.Holding {
		return func(analyzer.Call) analyzer.Holding { return h }
	}
	return []analyzer.HolderExtension{
		extension.Holding{On: ofCollections(collectionReads), In: rowCollection, Of: always(analyzer.HoldingUntold)},
		extension.Holding{On: ofCollections(collectionAsks), In: rowCollection, Of: always(analyzer.HoldingUntold), Running: true},
		extension.Holding{On: ofCollections(collectionSome), In: rowCollection, Of: always(analyzer.HoldsSome)},
		extension.Holding{On: ofCollections(collectionMatches), In: rowCollection, Of: always(analyzer.HoldsSome), Running: true},
		extension.Holding{On: ofCollections(collectionSame), In: rowCollection, Of: always(analyzer.HoldsSame)},
		extension.Holding{On: ofCollections(collectionSorts), In: rowCollection, Of: always(analyzer.HoldsSame), Running: true},
		extension.Holding{On: ofCollections(collectionMany), In: rowCollection, Of: always(analyzer.HoldsAsMany)},
		extension.Holding{On: ofCollections(collectionReadsOf), In: rowCollection, Of: always(analyzer.HoldsAsMany), Running: true},
		extension.Holding{On: ofCollections([]string{chunkMethod}), In: rowCollection, Of: chunksHeld},
	}
}

// chunksHeld tells of the chunks of a collection, of which there are none for a size below one.
func chunksHeld(c analyzer.Call) analyzer.Holding {
	if len(c.Args) == 0 || c.Names[0] != token.TextNone || c.Args[0].Kind() != types.KindIntLit || c.Args[0].IntValue() < 1 {
		return analyzer.HoldsPartsOrNone
	}
	return analyzer.HoldsParts
}

func chunkPassings() []analyzer.PassingExtension {
	var on []analyzer.Callee
	for _, class := range chunkingClasses {
		on = append(on, extension.Callees(class, chunkMethod, chunkByIDMethod, chunkByIDDesc, orderedChunkByID)...)
	}
	return []analyzer.PassingExtension{extension.Passing{On: on, Of: func(_ analyzer.Call, lambda string) (int, bool) { return 0, lambda == callbackParam }}}
}

func queryGivings() []analyzer.GivingExtension {
	onQueries := func(names ...string) []analyzer.Callee {
		return slices.Concat(extension.Callees(classEloquentBuilder, names...), extension.Callees(classQueryBuilder, names...))
	}
	return []analyzer.GivingExtension{
		extension.Giving{On: extension.Callees(classModel, queryMethod, newQueryMethod), New: true},
		extension.Giving{On: onQueries(queryChains...)},
		extension.Giving{On: onQueries(getMethod), New: true},
	}
}
