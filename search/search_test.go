package search_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/search"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir   = "testdata/project"
	foundGolden  = "testdata/found.txt"
	queries      = "queries.txt"
	withoutFile  = "Kept.php"
	lineQuery    = "%q\n"
	lineFound    = "  %s: %s %s in %s\n"
	errCancelled = "%d are found after the end"
)

func TestDeclarations(t *testing.T) {
	dir, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}, analyzer.Configure(analyzer.MaxLevel))
	if err != nil {
		t.Fatal(err)
	}
	members := func(path string) bool { return filepath.Base(path) != withoutFile }
	var out strings.Builder
	s.Read(func(in session.Declarations) {
		for _, typed := range casefile.Strings(t, queries) {
			fmt.Fprintf(&out, lineQuery, typed)
			for _, f := range search.Declarations(t.Context(), in, search.For(typed), members) {
				fmt.Fprintf(&out, lineFound, f.Fit, f.Kind, analyzer.Callee{Class: f.Class, Name: f.Name}, filepath.Base(f.Path))
			}
		}
		ended, end := context.WithCancel(t.Context())
		end()
		if found := search.Declarations(ended, in, search.For(token.TextNone), members); len(found) > 0 {
			t.Errorf(errCancelled, len(found))
		}
	})
	golden.Check(t, foundGolden, out.String())
}
