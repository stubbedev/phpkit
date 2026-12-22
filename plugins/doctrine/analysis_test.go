package doctrine_test

import (
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins/doctrine"
	"github.com/stubbedev/phpkit/token"
)

const (
	fixture    = "testdata/app"
	repoDir    = "src/Repository"
	serviceDir = "src/Service"
	goldenFile = "testdata/app.txt"
)

func discover(tb testing.TB) (*codex.Codebase, []codextest.File, *doctrine.App) {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	mapping, err := doctrine.Discover(p.Project)
	if err != nil {
		tb.Fatal(err)
	}
	cb, files := p.Load(tb, token.Latest, []string{repoDir, serviceDir})
	return cb, files, mapping
}

func configured(cb *codex.Codebase, mapping *doctrine.App) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extenders = []analyzer.Extender{mapping.Extend(cb)}
	return cfg
}

func TestExtensions(t *testing.T) {
	cb, files, mapping := discover(t)
	golden.Check(t, goldenFile, codextest.Report(analyzer.New(cb, configured(cb, mapping)), files, codextest.Base))
}

func BenchmarkAnalyze(b *testing.B) {
	cb, files, mapping := discover(b)
	codextest.BenchmarkAnalyze(b, cb, files, analyzer.Configure(analyzer.DefaultLevel), configured(cb, mapping))
}

func BenchmarkDiscover(b *testing.B) {
	p := codextest.Composer(b, fixture)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := doctrine.Discover(p.Project); err != nil {
			b.Fatal(err)
		}
	}
}
