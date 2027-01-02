package laravel

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// findings are what one file tells Discover. They follow from the path and the
// text of the file and the version of PHP.
type findings struct {
	version       token.Version
	macros        []macro
	additions     []addition
	changesRows   bool
	bindings      []foundBinding
	constructed   []string
	contextuals   []ContextualBinding
	accessors     []foundAccessor
	models        []foundModel
	attributes    []foundAttribute
	directives    blade.Custom
	registrations []registration
	providers     []provider
	asked         bool
	migrates      bool
	ownQuery      bool
	// namesFactories tells that the factories of models have names by a rule of the application.
	namesFactories bool
	// dates are the classes that the application has its dates of, or the empty one where that is not known.
	dates []string
	arena *types.Arena
}

type foundBinding struct {
	abstract string
	bound    bound
	extends  bool
	replaces bool
}

type foundAccessor struct{ facade, accessor string }

type foundModel struct {
	class string
	model discovery.Model
}

type foundAttribute struct {
	class string
	have  []attribute
}

// find reads one file for Discover.
func find(f *phpfile.File, version token.Version) *findings {
	found := &findings{version: version}
	found.walk(f, f.Tree.Program().Node(), place{})
	if slices.ContainsFunc(found.bindings, foundBinding.unknown) {
		found.constructed = everyConstructed(f)
	}
	if !found.asked {
		found.providers = slices.DeleteFunc(found.providers, provider.alone)
	}
	if strings.Contains(f.Src, viewFinder) && !slices.ContainsFunc(f.Classes(), func(class string) bool { return strings.HasPrefix(class, ownNamespace) }) {
		found.registrations = append(found.registrations, registration{kind: registersLocation})
	}
	if addsByName(f) {
		found.additions = append(found.additions, addition{})
	}
	found.changesRows = changesRows(f)
	if found.arena != nil {
		found.arena.Freeze()
	}
	return found
}

func (found *findings) types() *types.Arena {
	if found.arena == nil {
		found.arena = types.NewArena()
	}
	return found.arena
}

func (found *findings) bind(abstract string, b bound) {
	b.concrete = strings.Clone(b.concrete)
	found.bindings = append(found.bindings, foundBinding{abstract: strings.Clone(abstract), bound: b})
}

// unknown tells that only the aliases of the container can name what the
// binding gives.
func (b foundBinding) unknown() bool {
	return !b.extends && !b.bound.named && b.bound.concrete == token.TextNone
}

func everyConstructed(f *phpfile.File) []string {
	var classes []string
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if n.Kind() == ast.KindNew {
			classes = append(classes, strings.Clone(constructed(f, ast.Narrow[ast.Expr](n))))
		}
		return true
	})
	slices.Sort(classes)
	return slices.Compact(classes)
}

// add takes in what a file told. Later declarations win.
func (app *App) add(found *findings) {
	app.macros = append(app.macros, found.macros...)
	app.additions = append(app.additions, found.additions...)
	app.ownQuery = app.ownQuery || found.ownQuery
	app.namesFactories = app.namesFactories || found.namesFactories
	app.dates = append(app.dates, found.dates...)
	app.changesRows = app.changesRows || found.changesRows
	app.contextuals = append(app.contextuals, found.contextuals...)
	for _, b := range found.bindings {
		app.bindFound(b, found.constructed)
	}
	for _, a := range found.accessors {
		app.accessors[a.facade] = a.accessor
	}
	for _, m := range found.models {
		app.models.Tell(m.class, m.model)
	}
	app.directives.Add(found.directives)
	app.registrations = append(app.registrations, found.registrations...)
	app.providers = append(app.providers, found.providers...)
	for _, a := range found.attributes {
		app.attributes.Tell(a.class, a.have)
	}
}

func (app *App) bindFound(b foundBinding, constructed []string) {
	aliased := app.bindings[b.abstract]
	switch {
	case b.extends:
		app.extended[b.abstract] = true
		if b.replaces {
			app.bind(b.abstract, bound{shared: app.bound[b.abstract].shared})
		}
		return
	case b.unknown() && len(aliased) > 0:
		b.bound.concrete = aliased[0]
		b.bound.settled = slices.ContainsFunc(constructed, func(class string) bool { return strings.EqualFold(class, aliased[0]) })
	}
	app.bind(b.abstract, b.bound)
}

// scan takes the findings of every source in order. Where the migrations of a
// file are depends on the environment, so a file that registers some is always
// read.
func (app *App) scan(files *hostfs.Reader, sources []string) error {
	var failed error
	reading := coding.Reading[findings]{By: name, Find: func(f *phpfile.File, _ *types.Arena) *findings { return find(f, app.version) }, Code: (*findings).code, Reads: Reads}
	reading.Take = func(path string, found *findings) phpfile.Sum {
		app.add(found)
		if found.migrates && !app.loading.packaged(path) {
			failed = cmp.Or(failed, app.loading.registeredIn(files, path))
		}
		return found.sum
	}
	return cmp.Or(reading.Over(files, sources), failed)
}
