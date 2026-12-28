package analyzer_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
)

const (
	asWritten = "written"
	asHanded  = "handed"
)

// TestFixturesCrashNothing takes the fixtures through the rules that they are not written for,
// and what their methods do through functions that are in no class.
func TestFixturesCrashNothing(t *testing.T) {
	entries, err := os.ReadDir(testdata)
	if err != nil {
		t.Fatal(err)
	}
	edits := map[string]func(src string) string{
		asWritten: nil,
		asHanded:  func(src string) string { return codextest.Handed(t, src, token.Latest) },
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		for name, edit := range edits {
			t.Run(filepath.Join(entry.Name(), name), func(t *testing.T) {
				t.Parallel()
				b := codextest.NewBuilder(t, nil, token.Latest)
				b.Edit = edit
				files := b.Read(codextest.Sources(t, filepath.Join(testdata, entry.Name())), func(string) bool { return true })
				codextest.CrashNothing(t, b.Codebase, files, func() analyzer.Config {
					cfg := analyzer.Configure(analyzer.MaxLevel)
					cfg.Load = codextest.Loader(t, files)
					return cfg
				})
			})
		}
	}
}
