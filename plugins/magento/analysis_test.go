package magento_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/plugins/magento"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	fixture         = "testdata/app"
	analysedDir     = "app/code/Vendor/Shop/Service"
	typesGolden     = "testdata/app.txt"
	classesInput    = "testdata/classes.in"
	generatedGolden = "testdata/generated.txt"
	lineSource      = "// %s\n%s"
	lineDeclared    = "// %s declared in %s\n"
	lineMissing     = "// %s missing\n"
)

type workspace struct {
	project  codextest.Project
	builder  *codextest.Builder
	analysed []codextest.File
	app      *magento.App
}

func load(tb testing.TB) *workspace {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	w := &workspace{project: p, builder: codextest.NewBuilder(tb, p.Autoload, token.Latest)}
	analysed := filepath.Join(p.Root, filepath.FromSlash(analysedDir))
	w.analysed = w.builder.Read(p.Sources, func(path string) bool {
		_, ok := hostfs.Within(analysed, path)
		return ok
	})
	app, err := magento.Discover(p.FS, p.Autoload)
	if err != nil {
		tb.Fatal(err)
	}
	w.app = app
	w.builder.Codebase.SupplyClasses(app.Classes(w.builder.Index))
	return w
}

func configured(w *workspace) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = magento.Extensions(w.builder.Codebase, w.app)
	return cfg
}

func TestExtensions(t *testing.T) {
	w := load(t)
	golden.Check(t, typesGolden, codextest.Report(analyzer.New(w.builder.Codebase, configured(w)), w.analysed, codextest.Base))
}

func classNames(tb testing.TB) []string {
	tb.Helper()
	in, err := os.ReadFile(classesInput)
	if err != nil {
		tb.Fatal(err)
	}
	return strings.Fields(string(in))
}

func TestClasses(t *testing.T) {
	w := load(t)
	index := w.builder.Index
	var out strings.Builder
	for _, name := range classNames(t) {
		d, ok := index.Class(name)
		if !ok {
			fmt.Fprintf(&out, lineMissing, name)
			continue
		}
		rel := codextest.Rel(t, w.project.Root, d.Path)
		if src, ok := index.Supplied(d.Path); ok {
			fmt.Fprintf(&out, lineSource, rel, src)
			continue
		}
		fmt.Fprintf(&out, lineDeclared, name, rel)
	}
	golden.Check(t, generatedGolden, out.String())
}

func BenchmarkAnalyze(b *testing.B) {
	w := load(b)
	codextest.BenchmarkAnalyze(b, w.builder.Codebase, w.analysed, analyzer.Configure(analyzer.DefaultLevel), configured(w))
}

func BenchmarkDiscover(b *testing.B) {
	p := codextest.Composer(b, fixture)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := magento.Discover(p.FS, p.Autoload); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkClasses(b *testing.B) {
	w := load(b)
	names := classNames(b)
	index := project.New(w.project.Autoload, token.Latest)
	if err := index.Parse(w.project.FS, w.project.Sources); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		index.SupplyClasses(w.app.Classes(index))
		for _, name := range names {
			index.Class(name)
		}
	}
}
