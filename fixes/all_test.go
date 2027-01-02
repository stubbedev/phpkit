package fixes_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/session"
)

const (
	allFixed    = "testdata/allfixed.txt"
	linePass    = "%s: %d\n%s"
	errEndless  = "%s: there is still something to fix after %d times"
	errAllNew   = "%s: fixing all gives rise to %s\n%s"
	mostPasses  = 30
	errAllParse = "%s: %v\n%s"
)

func always(analyzer.Issue) bool { return true }

// fixedAll fixes a file until nothing is left to fix, and leaves it as it was.
func fixedAll(t *testing.T, s *session.Session, path, name string, use func(pass int, edits string)) {
	t.Helper()
	first, before := issuesOf(t, s, path)
	may := map[analyzer.Code]bool{}
	named := false
	for _, issue := range first.Issues() {
		for _, code := range followed(issue.Code) {
			may[code] = true
		}
		named = named || slices.Contains(naming, issue.Code)
	}
	seen := first
	for pass := 1; ; pass++ {
		edits := fixes.All(s, path, seen, always)
		if len(edits) == 0 {
			break
		}
		if pass > mostPasses {
			t.Errorf(errEndless, name, mostPasses)
			break
		}
		use(pass, shownEdits(seen.Src, edits))
		out, err := edits.Apply(seen.Src)
		if err != nil {
			t.Fatal(name, err)
		}
		if _, err := s.Set(path, out); err != nil {
			t.Fatal(err)
		}
		clean := seen.Tree.Clean()
		seen, _ = issuesOf(t, s, path)
		if err := seen.Tree.Err(name, seen.Src); err != nil && clean {
			t.Errorf(errAllParse, name, err, golden.Diff(out, first.Src))
			break
		}
	}
	_, after := issuesOf(t, s, path)
	for _, issue := range seen.Issues() {
		if other := told(issue); after[other] > before[other] && !may[issue.Code] && !named {
			t.Errorf(errAllNew, name, other, golden.Diff(seen.Src, first.Src))
		}
	}
	if _, err := s.Set(path, first.Src); err != nil {
		t.Fatal(err)
	}
}

func TestAll(t *testing.T) {
	root, s := opened(t)
	var out strings.Builder
	for _, path := range s.Files() {
		name := filepath.ToSlash(strings.TrimPrefix(path, root+string(filepath.Separator)))
		fixedAll(t, s, path, name, func(pass int, edits string) {
			fmt.Fprintf(&out, linePass, name, pass, edits)
		})
	}
	golden.Check(t, allFixed, out.String())
}
