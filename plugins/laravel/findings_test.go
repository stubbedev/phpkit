package laravel_test

import (
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/discovertest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/token"
)

const errKeptDiffers = "%s: with what was kept of its files:\n%s\nwant:\n%s"

// TestKeptFindings discovers applications with what was found in their files before.
func TestKeptFindings(t *testing.T) {
	phpref.Corpus(t)
	for dir, analysed := range map[string]string{fixture: appDir, partial: analysedDir, framework: appDir, unread: appDir, namedApp: appDir} {
		p := codextest.Composer(t, dir)
		cb, files := p.Load(t, token.Latest, []string{analysed})
		report := func(plugin plugins.Plugin) string {
			facts, err := plugin.Discover(p.Project)
			if err != nil {
				t.Fatal(err)
			}
			cfg := analyzer.Configure(analyzer.MaxLevel)
			cfg.Extenders = []analyzer.Extender{facts.Extend(cb)}
			return codextest.Report(analyzer.New(cb, cfg), files, codextest.Base)
		}
		if got, want := report(discovertest.Again(laravel.Plugin())), report(laravel.Plugin()); got != want {
			t.Errorf(errKeptDiffers, dir, got, want)
		}
	}
}
