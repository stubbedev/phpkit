package refactor_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/countingtest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/refactor"
	"github.com/stubbedev/phpkit/token"
)

const (
	newFileCases   = "new_files.txt"
	followCases    = "followed.txt"
	missedGolden   = "testdata/missed.txt"
	errNewFile     = "%s: %q, want %q"
	errFollowed    = "%s to %s: %q, want %q"
	lineFollowed   = "%s %s %s"
	lineMissed     = "without %s: %s %s in %d places\n"
	followedFields = 2
)

func rulesOf(t *testing.T, root string) composer.RootRules {
	t.Helper()
	_, rules, err := composer.LocateRules(composertest.Host(t, hostfs.OS()), root)
	if err != nil {
		t.Fatal(err)
	}
	return rules
}

func TestNewFile(t *testing.T) {
	root, _ := opened(t)
	rules := rulesOf(t, root)
	for _, c := range casefile.Fixed(t, newFileCases, 2) {
		if got, ok := refactor.NewFile(rules, filepath.Join(root, c[0]), token.Latest); got != c[1] || ok != (got != token.TextNone) {
			t.Errorf(errNewFile, c[0], got, c[1])
		}
	}
}

func TestFollow(t *testing.T) {
	root, s := opened(t)
	rules := rulesOf(t, root)
	for _, c := range casefile.Read(t, followCases) {
		from, to, want := c[0], c[1], c[followedFields:]
		var got []string
		for _, m := range refactor.Follow(rules, s.Files(), []refactor.Renamed{{From: filepath.Join(root, from), To: filepath.Join(root, to)}}) {
			got = append(got, fmt.Sprintf(lineFollowed, below(root, m.From), below(root, m.To), m.Namespace))
		}
		if strings.Join(got, token.TextNewline) != strings.Join(want, token.TextNewline) {
			t.Errorf(errFollowed, from, to, got, want)
		}
	}
}

func TestMissed(t *testing.T) {
	root, s := opened(t)
	var out strings.Builder
	for _, path := range s.Files() {
		missed, err := refactor.Missed(t.Context(), s, func(gone string) bool { return gone == path })
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range missed {
			fmt.Fprintf(&out, lineMissed, below(root, path), one.Kind, one.Name, one.Places)
		}
	}
	golden.Check(t, missedGolden, out.String())
}

// TestMissedSearchesOnce deletes all that is declared at once.
func TestMissedSearchesOnce(t *testing.T) {
	var analyses countingtest.Analyses
	root, s := opened(t, analyses.Plugin())
	missed, err := refactor.Missed(t.Context(), s, func(path string) bool {
		return slices.Contains(s.Files(), path) && path != filepath.Join(root, mainScript)
	})
	if err != nil || len(missed) == 0 {
		t.Fatal(missed, err)
	}
	analyses.AtMost(t, 1)
}
