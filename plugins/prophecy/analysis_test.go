package prophecy_test

import (
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins/prophecy"
	"github.com/stubbedev/phpkit/token"
)

const (
	fixture     = "testdata/project"
	analysedDir = "tests"
	goldenFile  = "testdata/project.txt"
)

func load(tb testing.TB) (*codex.Codebase, []codextest.File) {
	tb.Helper()
	return codextest.Composer(tb, fixture).Load(tb, token.Latest, []string{analysedDir})
}

func configured(cb *codex.Codebase) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extenders = []analyzer.Extender{prophecy.Extend(cb)}
	return cfg
}

func TestExtensions(t *testing.T) {
	cb, files := load(t)
	golden.Check(t, goldenFile, codextest.Report(analyzer.New(cb, configured(cb)), files, codextest.Base))
}

func BenchmarkAnalyze(b *testing.B) {
	cb, files := load(b)
	codextest.BenchmarkAnalyze(b, cb, files, analyzer.Configure(analyzer.DefaultLevel), configured(cb))
}
