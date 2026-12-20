package codex_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	incrementalDir    = "testdata/incremental"
	incrementalSteps  = "incremental/steps.txt"
	incrementalGolden = "testdata/incremental.txt"
	opSet             = "set"
	opRemove          = "remove"
	lineStep          = "%s %s: %s"
	lineMissing       = "missing %s"
	errStep           = "step %q: unknown operation"
	errStateDiffers   = "after %s %s, %s differs from a fresh codebase:\n%s"
)

type workspace struct {
	index *project.Index
	cb    *codex.Codebase
}

func newWorkspace() workspace {
	index := project.New(nil, token.Latest)
	return workspace{index, codex.New(index, token.Latest)}
}

func (w workspace) set(tb testing.TB, path, src string, declared map[string]bool) []string {
	tb.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(tb, tree, err)
	resolved := names.Resolve(tree, src)
	table := symbols.Build(tree, src, resolved)
	for c := range table.Classes() {
		declared[c.Name()] = true
	}
	for a := range table.Aliases() {
		declared[a.Name()] = true
	}
	w.index.Set(path, table)
	return w.cb.Set(path, codex.Scan(path, tree, src, resolved, table))
}

func (w workspace) remove(path string) []string {
	w.index.Remove(path)
	return w.cb.Remove(path)
}

func (w workspace) describe(name string) []string {
	k, ok := w.cb.Class(name)
	if !ok {
		return []string{fmt.Sprintf(lineMissing, name)}
	}
	return describeClass(k)
}

func TestIncrementalInvalidation(t *testing.T) {
	dir, err := filepath.Abs(incrementalDir)
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}
	incremental, sources, declared := newWorkspace(), map[string]string{}, map[string]bool{}
	var lines []string
	for _, step := range casefile.Read(t, incrementalSteps) {
		op, path := step[0], filepath.Join(dir, step[1])
		for name := range declared {
			incremental.cb.Class(name)
		}
		var changed []string
		switch op {
		case opSet:
			sources[path] = read(step[2])
			changed = incremental.set(t, path, sources[path], declared)
		case opRemove:
			delete(sources, path)
			changed = incremental.remove(path)
		default:
			t.Fatalf(errStep, step)
		}
		slices.Sort(changed)
		lines = append(lines, fmt.Sprintf(lineStep, op, step[1], strings.Join(changed, listSep)))
		fresh := newWorkspace()
		for _, p := range slices.Sorted(maps.Keys(sources)) {
			fresh.set(t, p, sources[p], declared)
		}
		for _, name := range slices.Sorted(maps.Keys(declared)) {
			if got, want := incremental.describe(name), fresh.describe(name); !slices.Equal(got, want) {
				t.Errorf(errStateDiffers, op, step[1], name, golden.Diff(strings.Join(got, token.TextNewline), strings.Join(want, token.TextNewline)))
			}
		}
	}
	golden.Check(t, incrementalGolden, strings.Join(lines, token.TextNewline)+token.TextNewline)
}
