package laravel_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	fixture     = "testdata/app"
	partial     = "testdata/partial"
	partialFile = "testdata/partial.txt"
	framework   = "testdata/framework"
	realFile    = "testdata/framework.txt"
	unread      = "testdata/unread"
	unreadFile  = "testdata/unread.txt"
	chosen      = "testdata/chosen"
	chosenFile  = "testdata/chosen.txt"
	analysedDir = "app/Http"
	appDir      = "app"
	castingDir  = "app/Casting"
	goldenFile  = "testdata/app.txt"
	calleesFile = "testdata/callees.txt"
	unknownFile = "testdata/unknown.txt"
	calledFile  = "refusals.php"

	additionsDir  = "testdata/additions"
	additionsFile = "testdata/additions.txt"

	facadesFile = "testdata/facades.txt"
	castsFile   = "testdata/casts_declared.txt"
	parsedCasts = "testdata/casts_parsed.txt"

	concreteCases = "concretes.txt"
	castCases     = "cast_types.txt"
	casterCases   = "casters.txt"
	factoryCases  = "model_factories.txt"
	builderCases  = "model_builders.txt"
	partialBuilds = "partial_builders.txt"
	scopeCases    = "model_scopes.txt"
	partialScopes = "partial_scopes.txt"
	appModelCases = "app_models.txt"
	bindingsFile  = "testdata/bindings.txt"
	lineBinding   = "%s => %q settled=%t shared=%t extended=%t\n"
	lineContext   = "when %s needs %s give %q\n"
	textUnknown   = "none"
	errConcrete   = "the container builds %s as %q, want %q"
	errCastType   = "%s casts to %s, want %s"
	errCaster     = "%s has caster %s, want %s"
	errFactoryOf  = "%s has factory %s, want %s"
	errBuilderOf  = "%s has builder %s, want %s"
	errScopeOf    = "%s runs %s for %s, want %s"
	errAppModel   = "App.Model(%s) = %v, %v; want relation %v"
	errNamedRoot  = "facade %s has root %q by name, want %q"

	facadeRootSeparator = string(rune(token.CharSpace)) + token.TextDoubleArrow + string(rune(token.CharSpace))

	parallelAnalyzers = 4
	errParallelReport = "analyzer %d reported:\n%s\nwant:\n%s"
	errFacadeRoot     = "listed facade %s has no root"
	errFacadeClass    = "listed facade %s is not in the codebase"
	inheritedFacade   = `App\Facades\FrozenClock`
)

func discover(tb testing.TB, dir string) (*codex.Codebase, []codextest.File, *laravel.App) {
	tb.Helper()
	return discoverIn(tb, dir, analysedDir)
}

func discoverIn(tb testing.TB, dir, analysed string, options ...laravel.Option) (*codex.Codebase, []codextest.File, *laravel.App) {
	tb.Helper()
	p := codextest.Composer(tb, dir)
	cb, files := p.Load(tb, token.Latest, []string{analysed})
	app, err := laravel.Discover(p.Project, options...)
	if err != nil {
		tb.Fatal(err)
	}
	return cb, files, app
}

func configured(cb *codex.Codebase, app *laravel.App) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extenders = []analyzer.Extender{app.Extend(cb)}
	return cfg
}

func TestExtensions(t *testing.T) {
	cb, files, app := discover(t, fixture)
	golden.Check(t, goldenFile, codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base))
}

func TestUnknownBuilderMethods(t *testing.T) {
	cb, files, app := discoverIn(t, fixture, analysedDir, laravel.ReportUnknownBuilderMethods)
	golden.Check(t, unknownFile, codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base))
}

func TestMethodsThatMayBeAdded(t *testing.T) {
	var b strings.Builder
	for _, added := range codextest.Sources(t, additionsDir) {
		p := codextest.Composer(t, fixture)
		added, err := filepath.Abs(added)
		if err != nil {
			t.Fatal(err)
		}
		p.Sources = append(p.Sources, added)
		called := filepath.Join(p.Root, analysedDir, calledFile)
		cb, files := p.Load(t, token.Latest, nil, called)
		app, err := laravel.Discover(p.Project, laravel.ReportUnknownBuilderMethods)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(filepath.Base(added) + token.TextNewline)
		b.WriteString(codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base) + token.TextNewline)
	}
	golden.Check(t, additionsFile, b.String())
}

func TestModelCasts(t *testing.T) {
	for file, options := range map[string][]laravel.Option{castsFile: nil, parsedCasts: {laravel.ParseModelCastsMethod}} {
		cb, files, app := discoverIn(t, fixture, castingDir, options...)
		golden.Check(t, file, codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base))
	}
}

func TestPartialFramework(t *testing.T) {
	cb, files, app := discover(t, partial)
	golden.Check(t, partialFile, codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base))
}

func TestInstalledFramework(t *testing.T) {
	phpref.Corpus(t)
	for dir, file := range map[string]string{framework: realFile, unread: unreadFile, chosen: chosenFile} {
		cb, files, app := discoverIn(t, dir, appDir, laravel.ReportUnknownBuilderMethods)
		golden.Check(t, file, codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base))
	}
}

func TestCallees(t *testing.T) {
	cb, files, app := discover(t, fixture)
	golden.Check(t, calleesFile, codextest.CalleeReport(analyzer.New(cb, configured(cb, app)), files, codextest.Base))
}

func TestFacades(t *testing.T) {
	cb, _, app := discover(t, fixture)
	var b strings.Builder
	for _, facade := range append(app.Facades(), inheritedFacade) {
		k, ok := cb.Class(facade)
		if !ok {
			t.Fatalf(errFacadeClass, facade)
		}
		root, ok := app.FacadeRoot(k)
		if !ok {
			t.Fatalf(errFacadeRoot, facade)
		}
		if named, listed := app.FacadeRootNamed(facade); listed && named != root {
			t.Errorf(errNamedRoot, facade, named, root)
		}
		b.WriteString(facade + facadeRootSeparator + root + token.TextNewline)
	}
	golden.Check(t, facadesFile, b.String())
}

func TestConcrete(t *testing.T) {
	_, _, app := discover(t, fixture)
	for _, c := range casefile.Fixed(t, concreteCases, 2) {
		got, ok := app.Concrete(c[0])
		if !ok {
			got = textUnknown
		}
		if got != c[1] {
			t.Errorf(errConcrete, c[0], got, c[1])
		}
	}
}

func TestCastTypeWithoutAColumn(t *testing.T) {
	cb, _, _ := discover(t, fixture)
	for _, c := range casefile.Fixed(t, castCases, 2) {
		if got := laravel.CastType(types.NewArena(), cb, c[0], discovery.Column{}).String(); got != c[1] {
			t.Errorf(errCastType, c[0], got, c[1])
		}
	}
}

func TestCaster(t *testing.T) {
	cb, _, _ := discover(t, fixture)
	for _, c := range casefile.Fixed(t, casterCases, 2) {
		got := textUnknown
		if caster, ok := laravel.Caster(types.NewArena(), cb, c[0]); ok {
			got = caster.String()
		}
		if got != c[1] {
			t.Errorf(errCaster, c[0], got, c[1])
		}
	}
}

func TestFactoryOf(t *testing.T) {
	cb, _, app := discover(t, fixture)
	for _, c := range casefile.Fixed(t, factoryCases, 2) {
		got, ok := app.FactoryOf(cb, c[0])
		if !ok {
			got = textUnknown
		}
		if got != c[1] {
			t.Errorf(errFactoryOf, c[0], got, c[1])
		}
	}
}

func TestBuilderOf(t *testing.T) {
	for dir, cases := range map[string]string{fixture: builderCases, partial: partialBuilds} {
		cb, _, _ := discover(t, dir)
		for _, c := range casefile.Fixed(t, cases, 2) {
			got, ok := laravel.BuilderOf(cb, c[0])
			if !ok {
				got = textUnknown
			}
			if got != c[1] {
				t.Errorf(errBuilderOf, c[0], got, c[1])
			}
		}
	}
}

func TestScopeOf(t *testing.T) {
	for dir, cases := range map[string]string{fixture: scopeCases, partial: partialScopes} {
		cb, _, _ := discover(t, dir)
		for _, c := range casefile.Fixed(t, cases, 3) {
			got, ok := laravel.ScopeOf(cb, c[0], c[1])
			if !ok {
				got = textUnknown
			}
			if got != c[2] {
				t.Errorf(errScopeOf, c[0], got, c[1], c[2])
			}
		}
	}
}

func TestAppModel(t *testing.T) {
	cb, _, app := discover(t, fixture)
	for _, c := range casefile.Read(t, appModelCases) {
		m, ok := app.Model(cb, c[0])
		if len(c) == 2 {
			if ok {
				t.Errorf(errAppModel, c[0], m, ok, c[1:])
			}
			continue
		}
		if !ok || !slices.ContainsFunc(m.Relations, func(r discovery.Relation) bool {
			return r.Method == c[1] && r.Kind.String() == c[2] && r.Related == c[3]
		}) {
			t.Errorf(errAppModel, c[0], m.Relations, ok, c[1:])
		}
	}
}

func TestBindings(t *testing.T) {
	_, _, app := discover(t, fixture)
	var b strings.Builder
	for _, binding := range app.Bindings() {
		fmt.Fprintf(&b, lineBinding, binding.Abstract, binding.Concrete, binding.Settled, binding.Shared, binding.Extended)
	}
	for _, c := range app.ContextualBindings() {
		fmt.Fprintf(&b, lineContext, c.When, c.Needs, c.Give)
	}
	golden.Check(t, bindingsFile, b.String())
}

func BenchmarkAnalyze(b *testing.B) {
	cb, files, app := discover(b, fixture)
	codextest.BenchmarkAnalyze(b, cb, files, analyzer.Configure(analyzer.DefaultLevel), configured(cb, app))
}

func BenchmarkDiscover(b *testing.B) {
	p := codextest.Composer(b, fixture)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := laravel.Discover(p.Project); err != nil {
			b.Fatal(err)
		}
	}
}

func TestParallelAnalyzers(t *testing.T) {
	cb, files, app := discover(t, fixture)
	cfg := configured(cb, app)
	var wg sync.WaitGroup
	got := make([]string, parallelAnalyzers)
	for i := range got {
		wg.Go(func() { got[i] = codextest.Report(analyzer.New(cb, cfg), files, codextest.Base) })
	}
	wg.Wait()
	want := codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base)
	for i, report := range got {
		if report != want {
			t.Errorf(errParallelReport, i, report, want)
		}
	}
}
