package yii_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins/yii"
	"github.com/stubbedev/phpkit/token"
)

const (
	goldenSuffix = ".txt"
	testdataDir  = "testdata"
	yii2App      = "yii2"
	yii2Analysed = "controllers"
	yii3App      = "yii3"
	yii3Analysed = "src/Web"
	plainApp     = "plain"
	errNotYii    = "discovering an app without Yii: %v"
)

var fixtures = [...]struct{ name, analysed string }{
	{yii2App, yii2Analysed},
	{yii3App, yii3Analysed},
}

func project(tb testing.TB, name string) codextest.Project {
	tb.Helper()
	return codextest.Composer(tb, filepath.Join(testdataDir, name))
}

func discover(tb testing.TB, name, analysed string) (*codex.Codebase, []codextest.File, *yii.App) {
	tb.Helper()
	p := project(tb, name)
	cb, files := p.Load(tb, token.Latest, []string{analysed})
	app, err := yii.Discover(p.FS, p.Autoload, p.Sources)
	if err != nil {
		tb.Fatal(err)
	}
	return cb, files, app
}

func configured(cb *codex.Codebase, app *yii.App) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Plugins = []analyzer.Plugin{yii.Plugin(cb, app)}
	return cfg
}

func TestExtensions(t *testing.T) {
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			cb, files, app := discover(t, fixture.name, fixture.analysed)
			report := codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base)
			golden.Check(t, filepath.Join(testdataDir, fixture.name+goldenSuffix), report)
		})
	}
}

func TestNotYii(t *testing.T) {
	p := project(t, plainApp)
	if _, err := yii.Discover(p.FS, p.Autoload, p.Sources); !errors.Is(err, yii.ErrNotYii) {
		t.Fatalf(errNotYii, err)
	}
}

func BenchmarkAnalyze(b *testing.B) {
	for _, fixture := range fixtures {
		cb, files, app := discover(b, fixture.name, fixture.analysed)
		b.Run(fixture.name, func(b *testing.B) {
			codextest.BenchmarkAnalyze(b, cb, files, analyzer.Configure(analyzer.DefaultLevel), configured(cb, app))
		})
	}
}

func BenchmarkDiscover(b *testing.B) {
	for _, fixture := range fixtures {
		p := project(b, fixture.name)
		b.Run(fixture.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := yii.Discover(p.FS, p.Autoload, p.Sources); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
