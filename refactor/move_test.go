package refactor_test

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/countingtest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/refactor"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	movesFile   = "testdata/moves.txt"
	movedFile   = "testdata/moved.txt"
	lineMoved   = "%s to %s\n"
	lineDiff    = "%s%s\n"
	functions   = "src/functions.php"
	errMoves    = "%s: %v"
	errNoError  = "moving %v gives %v, want %v"
	noNamespace = ""
)

// moves reads the files that move at once, one of them on each line, with an empty line behind
// those that move together.
func moves(t *testing.T, root string) (all [][]refactor.Moving) {
	t.Helper()
	src, err := os.ReadFile(movesFile)
	if err != nil {
		t.Fatal(err)
	}
	all = append(all, nil)
	for line := range strings.Lines(string(src)) {
		words := strings.Fields(line)
		if len(words) == 0 {
			all = append(all, nil)
			continue
		}
		last := len(all) - 1
		all[last] = append(all[last], refactor.Moving{From: filepath.Join(root, words[0]), To: filepath.Join(root, words[1]), Namespace: words[2]})
	}
	return all
}

// TestMove moves files, and looks at what the analyzer finds then and at what the program does.
// below gives a path as it is under the root, with slashes on every system.
func below(root, path string) string { return filepath.ToSlash(strings.TrimPrefix(path, root)) }

func TestMove(t *testing.T) {
	root, s := opened(t)
	before := inspected(t, s, try{}, told, s.Files()...)
	var all []try
	var out strings.Builder
	for _, files := range moves(t, root) {
		one := try{sources: map[string]string{}}
		runs := true
		for _, m := range files {
			one.Title += fmt.Sprintf(lineMoved, below(root, m.From), below(root, m.To))
			one.gone = append(one.gone, m.From)
			runs = runs && m.From != filepath.Join(root, functions)
		}
		found, err := refactor.Move(t.Context(), s, files)
		if err != nil {
			t.Errorf(errMoves, one.Title, err)
			continue
		}
		for from, to := range found.Moves {
			src, err := s.Source(from)
			if err != nil {
				t.Fatal(err)
			}
			one.sources[to] = src
		}
		for _, path := range slices.Sorted(maps.Keys(found.Edits)) {
			src, err := s.Source(path)
			if err != nil {
				t.Fatal(err)
			}
			changed, err := found.Edits[path].Apply(src)
			if err != nil {
				t.Errorf(errApply, path, one.Title, token.TextNone, err, src)
			}
			one.diff += edited(below(root, path), src, found.Edits[path])
			if to, moved := found.Moves[path]; moved {
				path = to
			}
			one.sources[path] = changed
		}
		fmt.Fprintf(&out, lineDiff, one.Title, one.diff)
		looked := append(s.Files(), slices.Collect(maps.Values(found.Moves))...)
		newIssues(t, one, before, inspected(t, s, one, told, looked...))
		if runs {
			all = append(all, one)
		}
	}
	golden.Check(t, movedFile, out.String())
	ran(t, root, all)
}

func TestMoveAnalysesEachFileOnce(t *testing.T) {
	var analyses countingtest.Analyses
	root, s := opened(t, analyses.Plugin())
	for _, files := range moves(t, root) {
		if _, err := refactor.Move(t.Context(), s, files); err != nil {
			t.Fatal(err)
		}
		analyses.AtMost(t, 1)
	}
}

func TestMoveRefuses(t *testing.T) {
	root, s := opened(t)
	all := moves(t, root)
	user, level := all[0][0], all[2][0]
	for _, c := range []struct {
		files []refactor.Moving
		want  error
	}{
		{[]refactor.Moving{{From: user.From, To: user.From, Namespace: noNamespace}}, refactor.ErrNamespace},
		{[]refactor.Moving{{From: user.From, To: level.From, Namespace: all[1][0].Namespace}}, session.ErrNameTaken},
		{[]refactor.Moving{user, {From: level.From, To: user.To, Namespace: user.Namespace}}, session.ErrNameTaken},
		{[]refactor.Moving{{From: user.From, To: filepath.Join(root, corpusFile+token.TextObjectOperator), Namespace: user.Namespace}}, session.ErrNoName},
	} {
		if _, err := refactor.Move(t.Context(), s, c.files); !errors.Is(err, c.want) {
			t.Errorf(errNoError, c.files, err, c.want)
		}
	}
}
