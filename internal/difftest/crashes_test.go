package difftest_test

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/codextest"
)

const (
	frameworksVendor = repoRoot + "/testdata/frameworks/vendor"
	crashesFile      = "testdata/crashes.txt"
	agreeingRules    = "agreeing"
	provingRules     = "proving"
	msgNoFrameworks  = "%s is not installed: run just corpus"
	errCrash         = "%s crashes the analyzer: %v\n%s"
)

// crashConfigurations take the ways through the analyzer that differ: the rules
// that keep to PHPStan and Psalm, and those that believe only what is proven.
var crashConfigurations = map[string]func(*analyzer.Config){
	agreeingRules: func(cfg *analyzer.Config) {
		cfg.Features |= analyzer.BleedingEdge | analyzer.FeatureInferUndeclared
		cfg.EnableStrictRules()
		cfg.EnablePsalmRules()
	},
	provingRules: func(cfg *analyzer.Config) {
		cfg.EnableProofRules()
		cfg.Features |= analyzer.FeatureInferUndeclared
	},
}

// TestNothingCrashes analyses code that no report is compared for, for what only
// real code brings together.
func TestNothingCrashes(t *testing.T) {
	if _, err := os.Stat(frameworksVendor); os.IsNotExist(err) {
		t.Skipf(msgNoFrameworks, frameworksVendor)
	}
	for vendor := range strings.FieldsSeq(readFile(t, crashesFile)) {
		t.Run(vendor, func(t *testing.T) {
			t.Parallel()
			b := codextest.NewBuilder(t, nil, corpusPHP)
			files := b.Read(codextest.Sources(t, filepath.Join(frameworksVendor, vendor)), func(string) bool { return true })
			for name, enable := range crashConfigurations {
				t.Run(name, func(t *testing.T) {
					cfg := configure(t, analyzer.MaxLevel, files)
					enable(&cfg)
					a := analyzer.New(b.Codebase, cfg)
					for _, f := range files {
						if !analysedWhole(t, a, f) {
							a = analyzer.New(b.Codebase, cfg)
						}
					}
				})
			}
		})
	}
}

func analysedWhole(t *testing.T, a *analyzer.Analyzer, f codextest.File) (whole bool) {
	t.Helper()
	defer func() {
		if cause := recover(); cause != nil {
			t.Errorf(errCrash, f.Path, cause, debug.Stack())
		}
	}()
	a.File(f.Input())
	return true
}
