package session_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/golden"
)

const (
	relatedProject = "testdata/related"
	relatedFile    = "src/uses.php"
	relatedGolden  = "testdata/related.txt"
	relatedIssue   = "%s: %s\n"
	relatedPlace   = "\t%s: %s\n"
)

func TestRelated(t *testing.T) {
	root, s := openAt(t, relatedProject, analyzer.Configure(analyzer.MaxLevel))
	path := filepath.Join(root.Dir, relatedFile)
	seen, err := s.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, issue := range seen.Issues() {
		fmt.Fprintf(&out, relatedIssue, issue.Focus().Text(seen.Src), issue.Message())
		for _, at := range s.Related(path, seen, issue) {
			src, err := os.ReadFile(at.Path)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&out, relatedPlace, filepath.Base(at.Path), at.Span.Text(string(src)))
		}
	}
	golden.Check(t, relatedGolden, out.String())
}
