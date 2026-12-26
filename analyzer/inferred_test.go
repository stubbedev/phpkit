package analyzer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"weak"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	undeclaredProject = "undeclared"
	// undeclaredReferences returns references, which a run that notes values cannot.
	undeclaredReferences = "undeclaredreferences"
	undeclaredChange     = "undeclaredchange"
	undeclaredEdited     = "edited"
	undeclaredCaller     = "caller.php"
	undeclaredBetween    = "between.php"
	undeclaredGiven      = "given.php"
	lineAssigned         = "%s:%d %s => %s"
	errOrderShows        = "%s depends on what else is analysed:\n%s"
)

func inferring(load func(string) analyzer.Input) analyzer.Config {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.Features |= analyzer.FeatureInferUndeclared
	cfg.Load = load
	return cfg
}

func assignedLines(a *analyzer.Analyzer, f codextest.File) []string {
	result := a.Inspect(f.Input(), types.NewArena())
	positions := ast.NewLines(f.Src)
	var lines []string
	for id := range f.Tree.NumNodes() {
		n := f.Tree.Node(ast.NodeID(id))
		if typ := result.TypeOf(n.ID()); n.Kind() == ast.KindAssign && !typ.IsNil() {
			line, _ := positions.Position(n.Span().Start)
			lines = append(lines, fmt.Sprintf(lineAssigned, filepath.Base(f.Path), line+1, n.Span().Text(f.Src), typ))
		}
	}
	return append(lines, issueLines(a, []codextest.File{f})...)
}

func TestUndeclared(t *testing.T) {
	for _, project := range [...]string{undeclaredProject, undeclaredReferences} {
		t.Run(project, func(t *testing.T) {
			cb, files := codextest.Load(t, filepath.Join(testdata, project))
			a := analyzer.New(cb, inferring(codextest.Loader(t, files)))
			var lines []string
			for _, f := range files {
				lines = append(lines, assignedLines(a, f)...)
			}
			golden.Check(t, filepath.Join(testdata, project+goldenExt), strings.Join(lines, token.TextNewline))
		})
	}
}

func TestUndeclaredWithoutLoad(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, undeclaredProject))
	shared, own := analyzer.New(cb, inferring(codextest.Loader(t, files))), analyzer.New(cb, inferring(nil))
	for _, f := range files {
		want, got := strings.Join(assignedLines(shared, f), token.TextNewline), strings.Join(assignedLines(own, f), token.TextNewline)
		if got != want {
			t.Errorf(errOrderShows, f.Path, golden.Diff(got, want))
		}
	}
}

// TestUndeclaredFromAnywhere has every file ask first for what all of them ask.
func TestUndeclaredFromAnywhere(t *testing.T) {
	alone := func(at int) (*codex.Codebase, []codextest.File, analyzer.Config) {
		cb, files := codextest.Load(t, filepath.Join(testdata, undeclaredProject))
		cfg := inferring(codextest.Loader(t, files))
		analyzer.New(cb, cfg).File(files[at].Input())
		return cb, files, cfg
	}
	cb, files, cfg := alone(0)
	a := analyzer.New(cb, cfg)
	want := make([]string, len(files))
	for i, f := range files {
		want[i] = strings.Join(assignedLines(a, f), token.TextNewline)
	}
	for first := range files {
		cb, files, cfg := alone(first)
		var asking sync.WaitGroup
		for i, f := range slices.Backward(files) {
			asking.Go(func() {
				if got := strings.Join(assignedLines(analyzer.New(cb, cfg), f), token.TextNewline); got != want[i] {
					t.Errorf(errOrderShows, f.Path, golden.Diff(got, want[i]))
				}
			})
		}
		asking.Wait()
	}
}

func TestTreesInferredFromAreLetGo(t *testing.T) {
	var a *analyzer.Analyzer
	var paths []string
	var trees []weak.Pointer[ast.File]
	t.Run(undeclaredProject, func(t *testing.T) {
		cb, files := codextest.Load(t, filepath.Join(testdata, undeclaredProject))
		a = analyzer.New(cb, inferring(nil))
		for _, f := range files {
			a.File(f.Input())
			paths, trees = append(paths, f.Path), append(trees, weak.Make(f.Tree))
		}
	})
	for i, tree := range trees {
		if isHeld(tree) {
			t.Errorf(errTree, paths[i])
		}
	}
	runtime.KeepAlive(a)
}

func TestUndeclaredChange(t *testing.T) {
	b := codextest.NewBuilder(t, nil, token.Latest)
	project := filepath.Join(testdata, undeclaredChange)
	inputs := map[string]analyzer.Input{}
	add := func(dir, name string) codextest.File {
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		f := b.Add(filepath.Join(project, name), string(src))
		inputs[f.Path] = f.Input()
		return f
	}
	add(project, undeclaredGiven)
	add(project, undeclaredBetween)
	caller := add(project, undeclaredCaller)
	a := analyzer.New(b.Codebase, inferring(func(path string) analyzer.Input { return inputs[path] }))
	lines := assignedLines(a, caller)
	add(filepath.Join(project, undeclaredEdited), undeclaredGiven)
	lines = append(lines, assignedLines(a, caller)...)
	golden.Check(t, filepath.Join(testdata, undeclaredChange+goldenExt), strings.Join(lines, token.TextNewline))
}
