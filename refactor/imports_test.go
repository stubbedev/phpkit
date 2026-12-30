package refactor_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/refactor"
)

const (
	importsDir     = "testdata/imports"
	organized      = "testdata/organized.txt"
	brokenFile     = "broken.php"
	lineOrganized  = "%s\n%s\n"
	errParses      = "%s has edits though PHP cannot parse it: %v"
	errUnorganized = "%s has more edits once it is organized: %v, %v"
	errIssues      = "%s: organizing the imports gives rise to %s"
)

func TestOrganizeImports(t *testing.T) {
	root, s := opened(t)
	entries, err := os.ReadDir(importsDir)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, entry := range entries {
		src, err := os.ReadFile(filepath.Join(importsDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, entry.Name())
		if _, err := s.Set(path, string(src)); err != nil {
			t.Fatal(err)
		}
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		edits, err := refactor.OrganizeImports(path, seen)
		if entry.Name() == brokenFile {
			if err == nil {
				t.Errorf(errParses, entry.Name(), edits)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		before := told(seen.Issues())
		fmt.Fprintf(&out, lineOrganized, entry.Name(), edited(entry.Name(), seen.Src, edits))
		after, err := edits.Apply(seen.Src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Set(path, after); err != nil {
			t.Fatal(err)
		}
		again, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		for issue, count := range told(again.Issues()) {
			if count > before[issue] {
				t.Errorf(errIssues, entry.Name(), issue)
			}
		}
		if more, err := refactor.OrganizeImports(path, again); err != nil || len(more) > 0 {
			t.Errorf(errUnorganized, entry.Name(), more, err)
		}
	}
	golden.Check(t, organized, out.String())
}
