package soundness

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/refactor"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	simplifiedGrammar = "testdata/simplified/grammar.txt"
	simplifiedRun     = "testdata/simplified/run.php"
	simplifiedFiles   = 100
	shownAround       = 120
	errPrintsElse     = "%s: prints something else once it is simplified: %s\n%s"
	errRuleUnused     = "no program has something for %s"
	stopped           = "fatal: stopped"
	errStopped        = "%d of %d programs are stopped before they end"
	logSimplified     = "%s: %d"
)

// TestSimplifiedPrograms runs programs made at random before and after all that the preset finds
// in them is made, and compares what they give, throw and warn of.
func TestSimplifiedPrograms(t *testing.T) {
	php, g := phpref.LocalPHP(t, token.PHP85), readGrammar(t, simplifiedGrammar)
	script, err := os.ReadFile(simplifiedRun)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	before, after := map[string]string{}, map[string]string{}
	for i := range simplifiedFiles {
		name := fmt.Sprintf(generatedName, i)
		made := g.program(*seed, uint64(i), profiles[i%len(profiles)].context...)
		before[name] = made.text(name)
		if err := os.WriteFile(filepath.Join(dir, name+token.TextSourceExtension), []byte(before[name]), fileMode); err != nil {
			t.Fatal(err)
		}
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: php.Version}, analyzer.Configure(analyzer.DefaultLevel))
	if err != nil {
		t.Fatal(err)
	}
	used := map[refactor.Rule]int{}
	for name := range before {
		after[name] = simplified(t, s, filepath.Join(dir, name+token.TextSourceExtension), used)
	}
	was, is := php.Run(t, string(script), before), php.Run(t, string(script), after)
	ended := len(before)
	for _, name := range slices.Sorted(maps.Keys(before)) {
		if was[name] == stopped {
			ended--
		}
		if was[name] != is[name] {
			t.Errorf(errPrintsElse, name, phpref.LineDiff(before[name], after[name], before[name]), apart(was[name], is[name]))
		}
	}
	if ended < len(before)*9/10 {
		t.Errorf(errStopped, len(before)-ended, len(before))
	}
	for _, r := range refactor.Rules() {
		if refactor.Simplify.Rules().Has(r) {
			t.Logf(logSimplified, r, used[r])
			if used[r] == 0 && r != refactor.SwitchToMatch {
				t.Errorf(errRuleUnused, r)
			}
		}
	}
}

// apart gives where two texts are no longer the same.
func apart(x, y string) string {
	at := 0
	for at < min(len(x), len(y)) && x[at] == y[at] {
		at++
	}
	from := max(0, at-shownAround)
	return x[from:min(len(x), at+shownAround)] + token.TextNewline + y[from:min(len(y), at+shownAround)]
}

func simplified(t *testing.T, s *session.Session, path string, used map[refactor.Rule]int) string {
	t.Helper()
	for {
		seen, err := s.InspectUses(path)
		if err != nil {
			t.Fatal(err)
		}
		found := refactor.Apart(refactor.In(s, path, seen, ast.Span{End: uint32(len(seen.Src))}, refactor.Simplify.Rules()))
		if len(found) == 0 {
			return seen.Src
		}
		var edits ast.TextEdits
		for _, r := range found {
			used[r.Rule]++
			edits = append(edits, r.Edits[path]...)
		}
		src, err := edits.Apply(seen.Src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Set(path, src); err != nil {
			t.Fatal(err)
		}
	}
}
