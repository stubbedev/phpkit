package symfony_test

import (
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/token"
)

const (
	fixture        = "testdata/app"
	containerXML   = "testdata/container.xml"
	analysedDir    = "src"
	compiledGolden = "testdata/compiled.txt"
	varyingGolden  = "testdata/varying.txt"
	yamlGolden     = "testdata/yaml.txt"
	plainGolden    = "testdata/plain.txt"
	benchCompiled  = "compiled"
	benchYAML      = "yaml"
)

type fixtureApp struct {
	cb      *codex.Codebase
	files   []codextest.File
	project plugins.Project
}

func load(tb testing.TB) fixtureApp {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	cb, files := p.Load(tb, token.Latest, []string{analysedDir})
	return fixtureApp{cb, files, p.Project}
}

func compiled(tb testing.TB) symfony.Option {
	tb.Helper()
	path, err := filepath.Abs(containerXML)
	if err != nil {
		tb.Fatal(err)
	}
	return symfony.Container(path)
}

func discover(tb testing.TB, p plugins.Project, options ...symfony.Option) *symfony.App {
	tb.Helper()
	app, err := symfony.Discover(p, options...)
	if err != nil {
		tb.Fatal(err)
	}
	return app
}

func configured(cb *codex.Codebase, app *symfony.App) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extenders = []analyzer.Extender{app.Extend(cb)}
	return cfg
}

func TestExtensions(t *testing.T) {
	fx := load(t)
	cases := []struct {
		golden string
		cfg    analyzer.Config
	}{
		{compiledGolden, configured(fx.cb, discover(t, fx.project, compiled(t)))},
		{varyingGolden, configured(fx.cb, discover(t, fx.project, compiled(t), symfony.VaryingContainer()))},
		{yamlGolden, configured(fx.cb, discover(t, fx.project))},
		{plainGolden, analyzer.Configure(analyzer.DefaultLevel)},
	}
	for _, c := range cases {
		t.Run(c.golden, func(t *testing.T) {
			golden.Check(t, c.golden, codextest.Report(analyzer.New(fx.cb, c.cfg), fx.files, codextest.Base))
		})
	}
}

func BenchmarkAnalyze(b *testing.B) {
	fx := load(b)
	codextest.BenchmarkAnalyze(b, fx.cb, fx.files, analyzer.Configure(analyzer.DefaultLevel), configured(fx.cb, discover(b, fx.project, compiled(b))))
}

func BenchmarkDiscover(b *testing.B) {
	fx := load(b)
	for name, options := range map[string][]symfony.Option{benchCompiled: {compiled(b)}, benchYAML: nil} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				discover(b, fx.project, options...)
			}
		})
	}
}
