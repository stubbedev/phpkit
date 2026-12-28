package difftest_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/codextest"
)

const (
	frameworksVendor = repoRoot + "/testdata/frameworks/vendor"
	crashesFile      = "testdata/crashes.txt"
	errNoCrashFile   = "%s names %s, which is not there"
	msgNoFrameworks  = "%s is not installed: run just corpus"
)

// TestNothingCrashes analyses code that no report is compared for, for what only
// real code brings together. A line names a directory and, of one too large to analyse
// whole, the files to analyse.
func TestNothingCrashes(t *testing.T) {
	if _, err := os.Stat(frameworksVendor); os.IsNotExist(err) {
		t.Skipf(msgNoFrameworks, frameworksVendor)
	}
	for line := range strings.Lines(readFile(t, crashesFile)) {
		names := strings.Fields(line)
		dir, chosen := names[0], names[1:]
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			b := codextest.NewBuilder(t, nil, corpusPHP)
			files := b.Read(codextest.Sources(t, filepath.Join(frameworksVendor, dir)), func(string) bool { return true })
			inspected := files
			if len(chosen) > 0 {
				inspected = named(t, files, filepath.Join(frameworksVendor, dir), chosen)
			}
			codextest.CrashNothing(t, b.Codebase, inspected, func() analyzer.Config { return configure(t, analyzer.MaxLevel, files) })
		})
	}
}

func named(t *testing.T, files []codextest.File, dir string, names []string) []codextest.File {
	t.Helper()
	found := make([]codextest.File, 0, len(names))
	for _, name := range names {
		path := filepath.Join(dir, name)
		i := slices.IndexFunc(files, func(f codextest.File) bool { return f.Path == path })
		if i < 0 {
			t.Fatalf(errNoCrashFile, crashesFile, path)
		}
		found = append(found, files[i])
	}
	return found
}
