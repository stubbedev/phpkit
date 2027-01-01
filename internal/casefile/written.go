package casefile

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	writtenFields = 5
	writtenMode   = 0o600
	writtenDirs   = 0o750
	errWrite      = "writing %s: %v"
)

// Written writes a project of numbered files and gives its folder. Each case has the path of a file,
// how many there are of it, what is in it, and how often what is repeated in that.
func Written(tb testing.TB, name string) string {
	tb.Helper()
	root := tb.TempDir()
	for _, c := range Fixed(tb, name, writtenFields) {
		for n := range Int(tb, c[1]) {
			path := filepath.Join(root, filepath.FromSlash(Numbered(c[0], n+1)))
			if err := os.MkdirAll(filepath.Dir(path), writtenDirs); err != nil {
				tb.Fatalf(errWrite, path, err)
			}
			if err := os.WriteFile(path, []byte(Repeated(Numbered(c[2], n+1), c[4], Int(tb, c[3]))), writtenMode); err != nil {
				tb.Fatalf(errWrite, path, err)
			}
		}
	}
	return root
}
