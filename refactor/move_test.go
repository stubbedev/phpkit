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

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/refactor"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	movesFile   = "testdata/moves.txt"
	movedFile   = "testdata/moved.txt"
	titleMoved  = "move to %s"
	lineMoved   = "%s to %s\n%s\n"
	functions   = "src/functions.php"
	errMoves    = "%s: %v"
	errNoError  = "moving %s to %s as %q gives %v, want %v"
	noNamespace = ""
)

func moves(t *testing.T) (all [][]string) {
	t.Helper()
	src, err := os.ReadFile(movesFile)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(src)) {
		all = append(all, strings.Fields(line))
	}
	return all
}

// TestMove moves files, and looks at what the analyzer finds then and at what the program does.
func TestMove(t *testing.T) {
	root, s := opened(t)
	before := inspected(t, s, try{}, told, s.Files()...)
	var all []try
	var out strings.Builder
	for _, m := range moves(t) {
		from, to := filepath.Join(root, m[0]), filepath.Join(root, m[1])
		found, err := refactor.Move(t.Context(), s, refactor.Moving{From: from, To: to, Namespace: m[2]})
		if err != nil {
			t.Errorf(errMoves, m[0], err)
			continue
		}
		one := try{Title: fmt.Sprintf(titleMoved, m[1]), name: m[0], sources: map[string]string{}, gone: from}
		for _, path := range slices.Sorted(maps.Keys(found.Edits)) {
			src, err := s.Source(path)
			if err != nil {
				t.Fatal(err)
			}
			changed, err := found.Edits[path].Apply(src)
			if err != nil {
				t.Errorf(errApply, m[0], one.Title, path, err, src)
			}
			one.diff += edited(strings.TrimPrefix(path, root), src, found.Edits[path])
			if path == from {
				path = found.Moves[from]
			}
			one.sources[path] = changed
		}
		newIssues(t, one, before, inspected(t, s, one, told, append(s.Files(), to)...))
		fmt.Fprintf(&out, lineMoved, m[0], m[1], one.diff)
		if m[0] != functions {
			all = append(all, one)
		}
	}
	golden.Check(t, movedFile, out.String())
	ran(t, root, all)
}

func TestMoveRefuses(t *testing.T) {
	root, s := opened(t)
	first := moves(t)[0]
	from := filepath.Join(root, first[0])
	taken := filepath.Join(root, moves(t)[2][0])
	for _, c := range []struct {
		to, namespace string
		want          error
	}{
		{from, noNamespace, refactor.ErrNamespace},
		{taken, moves(t)[1][2], session.ErrNameTaken},
		{filepath.Join(root, corpusFile+token.TextObjectOperator), first[2], session.ErrNoName},
	} {
		if _, err := refactor.Move(t.Context(), s, refactor.Moving{From: from, To: c.to, Namespace: c.namespace}); !errors.Is(err, c.want) {
			t.Errorf(errNoError, first[0], c.to, c.namespace, err, c.want)
		}
	}
}
