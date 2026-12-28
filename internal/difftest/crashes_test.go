package difftest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/codextest"
)

const (
	frameworksVendor = repoRoot + "/testdata/frameworks/vendor"
	crashesFile      = "testdata/crashes.txt"
	msgNoFrameworks  = "%s is not installed: run just corpus"
)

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
			codextest.CrashNothing(t, b.Codebase, files, func() analyzer.Config { return configure(t, analyzer.MaxLevel, files) })
		})
	}
}
