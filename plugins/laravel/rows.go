package laravel

import (
	"bytes"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	mergeCastsMethod  = "mergeCasts"
	withCastsMethod   = "withCasts"
	afterQueryMethod  = "afterQuery"
	retrievedEvent    = "retrieved"
	setModelMethod    = "setModel"
	modelRetrieved    = modelEventStart + retrievedEvent
	castsWritten      = token.TextObjectOperator + castsProperty
	columnPunctuation = "-*{}\\."
	castsProperty     = castsMethod
	bootHook          = "boot"
	bootingHook       = "booting"
	bootedHook        = "booted"
)

// runElsewhere are the methods of a model that the framework never calls to make or to read a row
// otherwise than it would without them.
var runElsewhere = [...]string{token.TextConstructor, bootHook, bootingHook, bootedHook, castsMethod, tableGetter}

// collectionListing are the methods by which a collection is made an array.
var collectionListing = []string{toArrayMethod, mapMethod, allMethod, token.TextConstructor}

// attributeReadNames are the methods of a model that lead from a row to the value of an attribute.
const attributeReadNames = "getAttribute getAttributes getAttributeValue getAttributeFromArray transformModelValue " +
	"castAttribute mutateAttribute mutateAttributeMarkedAttribute hasCast hasAttribute hasAttributeMutator hasAttributeGetMutator " +
	"hasGetMutator hasAnyGetMutator mergeAttributesFromClassCasts newFromBuilder newInstance setRawAttributes syncOriginal " +
	"getRelationValue getRelationshipFromMethod getCasts getDates offsetExists offsetGet newCollection"

// rowChanges are the methods by which an application changes the rows of a query as they are read,
// how their attributes read, or the model that they are of, at run time.
var rowChanges = [...]string{mergeCastsMethod, withCastsMethod, afterQueryMethod, retrievedEvent, setModelMethod}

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

// rowsOfModel names the class of the rows of a query that a model begins, unless a method of the
// application may make others of them.
func (r *resolver) rowsOfModel(c analyzer.Call) string {
	if !r.everyRow(c.Callee.Class, func(codex.Class, codex.Class) bool { return true }) {
		return token.TextNone
	}
	return c.Callee.Class
}

// rowsOfQuery names the class of the rows of a query that a method of the framework goes on with.
func rowsOfQuery(c analyzer.Call) string {
	if !strings.EqualFold(c.Callee.Class, classEloquentBuilder) {
		return token.TextNone
	}
	return c.Items
}

// readsArray tells whether the key may read as an array on a row that a query just gave: a
// stdClass, whose columns the database gives as scalars, or a model of a class, or any of the
// application where that is not known.
func (r *resolver) readsArray(of, key string) bool {
	return r.arrays.Get(of, key, func() bool {
		rows, all := r.rowClasses(of)
		return key == token.TextNone || strings.ContainsAny(key, columnPunctuation) || r.app.changesRows || !all || slices.ContainsFunc(rows, func(model codex.Class) bool {
			return !r.readsScalar(model, key)
		})
	})
}

// rowClasses gives the models that a row may be, and whether these are all: those of a class, or
// any where it is not known.
func (r *resolver) rowClasses(of string) ([]codex.Class, bool) {
	if of == token.TextNone {
		return r.cb.Subtypes(classModel)
	}
	k, ok := r.cb.Class(of)
	if !ok || !k.Extends(classModel) {
		return nil, false
	}
	below, all := r.cb.Subtypes(of)
	return append([]codex.Class{k}, below...), all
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
	if look, ok := k.Method(words); ok && r.givesAttribute(look) {
		return false
	}
	return r.castOnly(k, key, scalarCast)
}

// castOnly tells whether a model surely casts a column to nothing but what the kind allows.
func (r *resolver) castOnly(k codex.Class, key string, allowed func(cast string) bool) bool {
	declared, ok := r.eloquent.source(k, discovery.FieldCasts)
	if !ok {
		return false
	}
	cast, presence := r.cast(k, eloquentModel{casts: declared.Casts, unreadCasts: declared.UnreadCasts}, key)
	return presence == discovery.Missing || presence == discovery.Present && allowed(cast)
}

func (r *resolver) givesAttribute(look codex.Lookup) bool {
	native := look.Native(r.arena)
	if native.IsNil() {
		return false
	}
	for atom := range native.Atoms() {
		if atom.Kind() == types.KindNamed && r.cb.Extends(atom.Class(), classAttribute) {
			return true
		}
	}
	return false
}

// readsPlainly tells whether a method of a collection that is asked for columns of its items runs
// no code of the application on rows that a query just gave.
func (r *resolver) readsPlainly(c analyzer.Call) bool {
	return len(c.Args) > 0 && c.Args[0].Kind() == types.KindStringLit && !slices.ContainsFunc(c.Args, func(arg types.Type) bool { return !r.plainArgument(c.Items, arg) })
}

func (r *resolver) plainArgument(of string, arg types.Type) bool {
	if arg.Kind() == types.KindStringLit {
		for step := range strings.SplitSeq(arg.Literal(), pathSeparator) {
			if step != calling.Any && !r.readPlainly(of, step) {
				return false
			}
		}
		return true
	}
	return arg.Kind() == types.KindIntLit || settledScalar(arg) && !holdsText(arg)
}

func holdsText(t types.Type) bool {
	for atom := range t.Atoms() {
		if atom.Kind() == types.KindString {
			return true
		}
	}
	return false
}

func (r *resolver) readPlainly(of, key string) bool {
	return r.plainly.Get(of, key, func() bool {
		return key != token.TextNone && !strings.ContainsAny(key, columnPunctuation) && !r.app.changesRows && !r.maybeAddedTo(key, classModel) &&
			r.everyRow(of, func(model, base codex.Class) bool {
				words := strings.ReplaceAll(key, wordSeparator, token.TextNone)
				_, computed := model.Method(accessorPrefix + words + accessorSuffix)
				_, declared := model.Property(key)
				return !computed && !declared && !addsMethod(model, base, key) && !addsMethod(model, base, words) && r.castOnly(model, key, r.plainCast)
			})
	})
}

// listsPlainly tells whether an array is made of rows that a query just gave, and of what they are
// related to, without any code of the application that is handed one.
func (r *resolver) listsPlainly(c analyzer.Call) bool {
	return r.listed.Get(c.Items, func() bool {
		if r.app.changesRows {
			return false
		}
		if c.Items != token.TextNone && !r.addsRelations() && r.everyRow(c.Items, func(model, base codex.Class) bool { return !mayRelate(model, base) && r.listedPlainly(model, base) }) {
			return true
		}
		collections, all := r.cb.Subtypes(classEloquentCollect)
		return all && !ownsAny(collections, collectionListing) && r.everyRow(token.TextNone, r.listedPlainly)
	})
}

// addsRelations tells whether the application may give a model a relation at run time.
func (r *resolver) addsRelations() bool {
	return slices.ContainsFunc(r.app.additions, func(a addition) bool {
		return a.relates && (a.maker != token.TextNone || r.addsTo(a.class, []string{classModel}))
	})
}

// mayRelate tells whether a model has a method that may be a relation.
func mayRelate(model, base codex.Class) bool {
	for look := range model.MembersOf(symbols.Method) {
		if _, shared := base.Method(look.Name()); !shared && look.Member().Flags()&symbols.Static == 0 {
			return true
		}
	}
	return false
}

func (r *resolver) listedPlainly(model, _ codex.Class) bool {
	for look := range model.MembersOf(symbols.Method) {
		name := look.Name()
		if r.givesAttribute(look) || len(name) > len(accessorPrefix)+len(accessorSuffix) && extension.HasPrefixFold(name, accessorPrefix) &&
			strings.EqualFold(name[len(name)-len(accessorSuffix):], accessorSuffix) && !frameworkDeclared(look) {
			return false
		}
	}
	declared, ok := r.eloquent.source(model, discovery.FieldCasts)
	if !ok || len(declared.UnreadCasts) > 0 || !r.plainCasts(declared.Casts) {
		return false
	}
	look, ok := model.Method(castsMethod)
	if !ok || frameworkDeclared(look) {
		return true
	}
	casts := r.returnedCasts(look)
	return casts.Read() && len(casts.Unread) == 0 && r.plainCasts(casts.Casts)
}

func (r *resolver) plainCasts(casts map[string]string) bool {
	for _, cast := range casts {
		if !r.plainCast(cast) {
			return false
		}
	}
	return true
}

// plainCast tells whether a cast hands the model to no code of the application.
func (r *resolver) plainCast(cast string) bool {
	if _, known := castTypes[castName(cast)]; known {
		return true
	}
	k, ok := r.cb.Class(cast)
	return ok && k.Decl().Kind() == symbols.Enum
}

// everyRow tells whether something holds for all models that a row may be, of which none replaces a
// method of the framework that may run as a row is read.
func (r *resolver) everyRow(of string, holds func(model, base codex.Class) bool) bool {
	base, known := r.cb.Class(classModel)
	models, all := r.rowClasses(of)
	return known && all && !slices.ContainsFunc(models, func(model codex.Class) bool { return replacesReading(model, base) || !holds(model, base) })
}

func replacesReading(model, base codex.Class) bool {
	for look := range model.MembersOf(symbols.Method) {
		if _, replaced := base.Method(look.Name()); replaced && !frameworkDeclared(look) && !slices.ContainsFunc(runElsewhere[:], func(name string) bool { return strings.EqualFold(name, look.Name()) }) {
			return true
		}
	}
	return false
}

// addsMethod tells whether a model has a method that the framework takes for a relation.
func addsMethod(model, base codex.Class, name string) bool {
	_, has := model.Method(name)
	_, shared := base.Method(name)
	return has && !shared
}

func frameworkDeclared(look codex.Lookup) bool {
	return extension.HasPrefixFold(look.Declaring().Name(), frameworkNamespace)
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
