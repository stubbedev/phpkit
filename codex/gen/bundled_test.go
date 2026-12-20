package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	bundledCases = "bundled.txt"
	testdataDir  = "testdata"
	errBundled   = "%v: checkBundled error = %v"
)

func TestCheckBundled(t *testing.T) {
	for _, c := range casefile.Fixed(t, bundledCases, 4) {
		lock, err := os.ReadFile(filepath.Join(testdataDir, c[0]))
		if err != nil {
			t.Fatal(err)
		}
		err = checkBundled(lock, pinned{storm, c[1]}, pinned{php8, c[2]})
		if got := err != nil; got != casefile.Bool(t, c[3]) {
			t.Errorf(errBundled, c, err)
		}
	}
}
