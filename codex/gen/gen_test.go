package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	generatedGlob = "*" + gzExtension
	versionedGlob = "*/" + generatedGlob
	nestedGlob    = "*/" + versionedGlob
	errNoFiles    = "no generated stubs in %s"
	errAt         = "%s at %d: %s"
)

func TestGeneratedStubsParseAndScanCleanly(t *testing.T) {
	for _, dir := range [...]string{defaultFunctions, defaultExtensions} {
		var paths []string
		for _, pattern := range [...]string{generatedGlob, versionedGlob, nestedGlob} {
			matched, err := filepath.Glob(filepath.Join(token.TextParentDir, dir, pattern))
			if err != nil {
				t.Fatal(err)
			}
			paths = append(paths, matched...)
		}
		if len(paths) == 0 {
			t.Fatalf(errNoFiles, dir)
		}
		for _, path := range paths {
			t.Run(path, func(t *testing.T) {
				src := decompress(t, path)
				f, syntax, err := scan(path, src)
				if err != nil {
					t.Fatal(err)
				}
				for _, e := range syntax {
					t.Errorf(errAt, path, e.Start, e.Message)
				}
				for issue := range f.Issues() {
					t.Errorf(errAt, path, issue.Span().Start, issue.Message())
				}
			})
		}
	}
}

func decompress(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	src, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}
