package wordpress_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/wordpress"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	testdata      = "testdata"
	goldenSuffix  = ".txt"
	pluginFixture = "plugin"
	coreFixture   = "core"
	pluginsDir    = "wp-content/plugins"
	errStubIssue  = "%s: %s at %v"
	lineGlobal    = "$%s => %s %t"
	globalsInput  = "globals.in"
	globalsGolden = "globals.txt"
)

type fixture struct {
	name     string
	analysed string
}

var fixtures = []fixture{
	{pluginFixture, token.TextNone},
	{coreFixture, pluginsDir},
}

type loaded struct {
	root  string
	cb    *codex.Codebase
	files []codextest.File
	site  *wordpress.App
}

func (fx fixture) root(tb testing.TB) string {
	tb.Helper()
	root, err := filepath.Abs(filepath.Join(testdata, fx.name))
	if err != nil {
		tb.Fatal(err)
	}
	return root
}

func located(sources []string) plugins.Project {
	return plugins.Project{Host: composer.Host{FS: hostfs.OS()}, Sources: sources}
}

func load(tb testing.TB, fx fixture) loaded {
	tb.Helper()
	root := fx.root(tb)
	paths := codextest.Sources(tb, root)
	site, err := wordpress.Discover(located(paths))
	if err != nil {
		tb.Fatal(err)
	}
	stubs, err := site.Stubs(wordpress.Core)
	if err != nil {
		tb.Fatal(err)
	}
	b := codextest.NewBuilder(tb, nil, token.Latest)
	b.Index.SetLoadOrder(site.LoadOrder())
	for _, s := range stubs {
		b.Declare(s.Path, s.Src)
	}
	paths = slices.DeleteFunc(paths, func(p string) bool { return slices.Contains(site.Excludes(), p) })
	analysed := filepath.Join(root, fx.analysed)
	files := b.Read(paths, func(p string) bool { return strings.HasPrefix(p, analysed) })
	return loaded{root: root, cb: b.Codebase, files: files, site: site}
}

func configured(l loaded) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extenders = []analyzer.Extender{l.site.Extend(l.cb)}
	return cfg
}

func TestExtensions(t *testing.T) {
	for _, fx := range fixtures {
		t.Run(fx.name, func(t *testing.T) {
			l := load(t, fx)
			got := codextest.Report(analyzer.New(l.cb, configured(l)), l.files, codextest.Relative(t, l.root))
			golden.Check(t, filepath.Join(testdata, fx.name+goldenSuffix), got)
		})
	}
}

func TestGlobals(t *testing.T) {
	in, err := os.ReadFile(filepath.Join(testdata, globalsInput))
	if err != nil {
		t.Fatal(err)
	}
	l := load(t, fixtures[0])
	globals := l.site.Extend(l.cb)(l.cb).Globals
	arena := types.NewArena()
	var lines []string
	for name := range strings.Lines(string(in)) {
		name = strings.TrimSpace(name)
		var typ types.Type
		ok := false
		for _, g := range globals {
			if typ, ok = g.Global(arena, name); ok {
				break
			}
		}
		lines = append(lines, fmt.Sprintf(lineGlobal, name, typ, ok))
	}
	golden.Check(t, filepath.Join(testdata, globalsGolden), strings.Join(lines, token.TextNewline))
}

func TestStubsScanCleanly(t *testing.T) {
	site, err := wordpress.Discover(located(nil))
	if err != nil {
		t.Fatal(err)
	}
	stubs, err := site.Stubs(wordpress.Core | wordpress.WooCommerce | wordpress.WPCLI)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range stubs {
		err := parser.Inspect(s.Src, token.Latest, func(tree *ast.File) {
			for _, e := range tree.Errors {
				t.Errorf(errStubIssue, s.Path, e.Message, e.Span)
			}
			resolved := names.Resolve(tree, s.Src)
			for issue := range codex.Scan(s.Path, tree, s.Src, resolved, symbols.Build(tree, s.Src, resolved)).Issues() {
				t.Errorf(errStubIssue, s.Path, issue.Message(), issue.Span())
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func BenchmarkAnalyze(b *testing.B) {
	for _, fx := range fixtures {
		l := load(b, fx)
		b.Run(fx.name, func(b *testing.B) {
			codextest.BenchmarkAnalyze(b, l.cb, l.files, analyzer.Configure(analyzer.DefaultLevel), configured(l))
		})
	}
}

func BenchmarkDiscover(b *testing.B) {
	for _, fx := range fixtures {
		paths := codextest.Sources(b, fx.root(b))
		b.Run(fx.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := wordpress.Discover(located(paths)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkStubs(b *testing.B) {
	site, err := wordpress.Discover(located(nil))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := site.Stubs(wordpress.Core); err != nil {
			b.Fatal(err)
		}
	}
}
