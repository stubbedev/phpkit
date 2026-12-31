package laravel

import (
	"bytes"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	mergeCastsMethod  = "mergeCasts"
	withCastsMethod   = "withCasts"
	afterQueryMethod  = "afterQuery"
	retrievedEvent    = "retrieved"
	modelRetrieved    = modelEventStart + retrievedEvent
	castsWritten      = token.TextObjectOperator + castsProperty
	columnPunctuation = "-*{}\\."
	castsProperty     = castsMethod
)

// attributeReadNames are the methods of a model that lead from a row to the value of an attribute.
const attributeReadNames = "getAttribute getAttributes getAttributeValue getAttributeFromArray transformModelValue " +
	"castAttribute mutateAttribute mutateAttributeMarkedAttribute hasCast hasAttribute hasAttributeMutator hasAttributeGetMutator " +
	"hasGetMutator hasAnyGetMutator mergeAttributesFromClassCasts newFromBuilder newInstance setRawAttributes syncOriginal " +
	"getRelationValue getRelationshipFromMethod getCasts getDates offsetExists offsetGet newCollection"

// rowChanges are the methods by which an application changes the rows of a query as they are read,
// or how their attributes read, at run time.
var rowChanges = [...]string{mergeCastsMethod, withCastsMethod, afterQueryMethod, retrievedEvent}

var attributeReads = append(strings.Fields(attributeReadNames), token.TextGet, token.TextIssetMethod)

func mentionsRowChanges(src []byte) bool {
	return bytes.Contains(src, []byte(castsWritten)) || listensToAny(src) || slices.ContainsFunc(rowChanges[:], func(method string) bool { return bytes.Contains(src, []byte(method)) })
}

// listensToAny tells whether a source may listen to events by a pattern.
func listensToAny(src []byte) bool {
	return bytes.Contains(src, []byte(eventListens)) && bytes.Contains(src, []byte(calling.Any))
}

// hearsRetrieval tells whether a listener to an event of this name may be handed models as they
// are read.
func hearsRetrieval(event string) bool {
	start, _, pattern := strings.Cut(event, calling.Any)
	if !pattern {
		return strings.HasPrefix(event, modelRetrieved)
	}
	return strings.HasPrefix(modelRetrieved, start) || strings.HasPrefix(start, modelRetrieved)
}

func changesRow(name string) bool {
	return slices.ContainsFunc(rowChanges[:], func(method string) bool { return strings.EqualFold(method, name) })
}

// changesRows tells whether a file of the application may change the rows of queries as they are read.
func changesRows(f *phpfile.File) bool {
	if !mentionsRowChanges([]byte(f.Src)) || slices.ContainsFunc(f.Classes(), func(class string) bool { return extension.HasPrefixFold(class, frameworkNamespace) }) {
		return false
	}
	changes, listens := false, listensToAny([]byte(f.Src))
	written := func(target ast.Expr) { changes = changes || writesCasts(f, target) }
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindStaticCall:
			changes = changes || changesRow(f.Identifier(ast.Narrow[ast.StaticCall](n).Name()))
		case ast.KindMethodCall:
			changes = changes || changesRow(f.Identifier(ast.Narrow[ast.MethodCall](n).Name()))
		case ast.KindMethod:
			changes = changes || changesRow(ast.Narrow[ast.Method](n).Name().Span().Text(f.Src))
		case ast.KindLiteral:
			text, _ := f.Literal(ast.Narrow[ast.Expr](n))
			changes = changes || changesRow(text) || hearsRetrieval(text) && (listens || strings.HasPrefix(text, modelEventStart))
		}
		codex.WriteTargets(n, written)
		return !changes
	})
	return changes
}

func writesCasts(f *phpfile.File, target ast.Expr) bool {
	for target.Kind() == ast.KindArrayDimFetch {
		target = ast.Narrow[ast.ArrayDimFetch](target).Array()
	}
	fetch, ok := ast.As[ast.PropertyFetch](target)
	return ok && f.Identifier(fetch.Name()) == castsProperty
}

// readsArray tells whether the key may read as an array on a row that a query just gave: a
// stdClass, whose columns the database gives as scalars, or any model of the application.
func (r *resolver) readsArray(key string) bool {
	return r.arrays.Get(key, func() bool {
		return key == token.TextNone || strings.ContainsAny(key, columnPunctuation) || r.app.changesRows || slices.ContainsFunc(r.allModels(), func(model codex.Class) bool {
			return !r.readsScalar(model, key)
		})
	})
}

func (r *resolver) readsScalar(k codex.Class, key string) bool {
	if ownsAny([]codex.Class{k}, attributeReads) {
		return false
	}
	if _, declared := k.Property(key); declared {
		return false
	}
	words := strings.ReplaceAll(key, wordSeparator, token.TextNone)
	if look, ok := k.Method(accessorPrefix + words + accessorSuffix); ok && !settledScalar(look.Native(r.arena)) {
		return false
	}
	if look, ok := k.Method(words); ok {
		if native := look.Native(r.arena); native.Kind() == types.KindNamed && r.cb.Extends(native.Class(), classAttribute) {
			return false
		}
	}
	declared, ok := r.eloquent.source(k, discovery.FieldCasts)
	if !ok {
		return false
	}
	cast, presence := r.cast(k, eloquentModel{casts: declared.Casts, unreadCasts: declared.UnreadCasts}, key)
	switch presence {
	case discovery.Missing:
		return true
	case discovery.Present:
		return scalarCast(cast)
	}
	return false
}

func settledScalar(native types.Type) bool {
	if native.IsNil() {
		return false
	}
	for atom := range native.Atoms() {
		switch atom.Kind() {
		case types.KindInt, types.KindFloat, types.KindString, types.KindBool, types.KindTrue, types.KindFalse, types.KindNull:
		default:
			return false
		}
	}
	return true
}

var scalarCasts = [...]string{
	castInt, castInteger, castTimestamp, castReal, castFloat, castDouble, castDecimal, castString, castBool, castBoolean,
	castDate, castDatetime, castImmutableDate, castImmutableDatetime,
}

func scalarCast(cast string) bool { return slices.Contains(scalarCasts[:], castName(cast)) }
