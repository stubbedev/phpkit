package laravel_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/callingtest"
	"github.com/stubbedev/phpkit/plugins/laravel"
)

const (
	callsDir    = "testdata/calls"
	goldenOfApp = ".txt"
	// boltName stands for what Livewire has in the names of components, which a Go module may not.
	boltName = "~bolt~"
	bolt     = "\u26a1"
	dirMode  = 0o700
	fileMode = 0o600
)

func TestCalls(t *testing.T) {
	apps, err := os.ReadDir(callsDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range apps {
		if app.IsDir() {
			t.Run(app.Name(), func(t *testing.T) {
				dir := filepath.Join(callsDir, app.Name())
				callingtest.Check(t, written(t, dir), dir+goldenOfApp, laravel.Plugin())
			})
		}
	}
}

// written copies a project, and gives its files the names that they stand for.
func written(t *testing.T, app string) string {
	t.Helper()
	to := t.TempDir()
	err := filepath.WalkDir(app, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		within, err := filepath.Rel(app, path)
		if err != nil {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name := filepath.Join(to, strings.ReplaceAll(within, boltName, bolt))
		if err := os.MkdirAll(filepath.Dir(name), dirMode); err != nil {
			return err
		}
		return os.WriteFile(name, src, fileMode)
	})
	if err != nil {
		t.Fatal(err)
	}
	return to
}
