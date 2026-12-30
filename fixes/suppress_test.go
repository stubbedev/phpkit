package fixes_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	suppressedFile = "testdata/suppressed.php"
	suppressedWant = "testdata/suppressed.txt"
	errSuppressed  = "%s stays with %q"
	errHasNew      = "%s comes with %q"
	errNoIssues    = "%s has no issues"
)

// TestSuppress puts the comment for each issue of a file and looks for it again.
func TestSuppress(t *testing.T) {
	src, err := os.ReadFile(suppressedFile)
	if err != nil {
		t.Fatal(err)
	}
	root, s := opened(t)
	path := filepath.Join(root, corpusFile)
	if _, err := s.Set(path, string(src)); err != nil {
		t.Fatal(err)
	}
	seen, before := issuesOf(t, s, path)
	issues := slices.Clone(seen.Issues())
	if len(issues) == 0 {
		t.Errorf(errNoIssues, suppressedFile)
	}
	var out strings.Builder
	for _, issue := range issues {
		fix, ok := fixes.Suppress(seen, issue)
		if !ok {
			out.WriteString(told(issue) + token.TextNewline)
			continue
		}
		out.WriteString(told(issue) + token.TextNewline + shownEdits(seen.Src, fix.Edits))
		changed, err := fix.Edits.Apply(seen.Src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Set(path, changed); err != nil {
			t.Fatal(err)
		}
		_, after := issuesOf(t, s, path)
		if after[told(issue)] >= before[told(issue)] {
			t.Errorf(errSuppressed, told(issue), fix.Edits[0].Text)
		}
		for other, n := range after {
			if n > before[other] {
				t.Errorf(errHasNew, other, fix.Edits[0].Text)
			}
		}
	}
	golden.Check(t, suppressedWant, out.String())
}

func shownEdits(src string, edits ast.TextEdits) string {
	var out strings.Builder
	lines := ast.NewLines(src)
	for _, edit := range edits {
		line, _ := lines.Position(edit.Span.Start)
		fmt.Fprintf(&out, lineEdit, line+1, edit.Span.Text(src), edit.Text)
	}
	return out.String()
}
