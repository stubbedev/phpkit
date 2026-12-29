package analyzer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"weak"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	errHeldForOthers  = "%s: an analyzer that inferred still has %v by the view of who asked before"
	undeclaredProject = "undeclared"
	filesBetweenFirst = 4
	// undeclaredGroups has a file for each function of a group that asks for it first.
	undeclaredGroups = "undeclaredgroups"
	// undeclaredReferences returns references, which a run that notes values cannot.
	undeclaredReferences = "undeclaredreferences"
	// undeclaredIncludes asks for what other files return and set.
	undeclaredIncludes  = "undeclaredincludes"
	endingIncludes      = "endingincludes"
	undeclaredChange    = "undeclaredchange"
	undeclaredEdited    = "edited"
	undeclaredCaller    = "caller.php"
	undeclaredBetween   = "between.php"
	undeclaredGiven     = "given.php"
	readingsProject     = "readings"
	unloadedProject     = "unloaded"
	undeclaredSupplied  = "undeclaredsupplied"
	undeclaredAccepted  = "undeclaredaccepted"
	undeclaredUnions    = "declaredunions.php"
	provenUnions        = "provenunions.txt"
	lineUndeclaredLevel = "level %d"
	suppliedFile        = "supplied/Filler.php"
	suppliedClass       = `Undeclared\Supplied\Filler`
	errLoaded           = "%s is loaded, but no body of it can be inferred from"
	lineRead            = "%s: %d bodies of %d bytes, read %d times and %d bytes"
	readingLimits       = "readings/limits.txt"
	errUnlimited        = "%s has no limit for %s"
	errRead             = "%s: inference reads %d bytes for %d bytes of bodies, more than %d times as much"
	lineAssigned        = "%s:%d %s => %s"
	inferredAmongRules  = "inferredamongrules.txt"
	lineConfiguration   = "%s:"
	lineLeftOut         = "- %s"
	lineFound           = "+ %s"
	errOrderShows       = "%s depends on what else is analysed:\n%s"
)

func inferring(load func(string) analyzer.Input) analyzer.Config {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.Load = load
	return cfg
}

// TestInferenceAmongRules shows what inference finds and leaves out in the cases of every
// configuration that Configure gives it to, which are those without the proof rules.
func TestInferenceAmongRules(t *testing.T) {
	var lines []string
	for _, c := range casefile.Fixed(t, configsFile, configFields) {
		if strings.Contains(c[2], proofRules) {
			continue
		}
		cb, files := codextest.Load(t, projectOf(c[0]))
		cfg := configured(t, c[1], c[2], c[3])
		cfg.Load = codextest.Loader(t, files)
		declared := issueLines(t, analyzer.New(cb, cfg), files)
		cfg.Features |= analyzer.FeatureInferUndeclared
		inferred := issueLines(t, analyzer.New(cb, cfg), files)
		lines = append(lines, fmt.Sprintf(lineConfiguration, c[0]))
		lines = appendMissing(lines, lineLeftOut, declared, inferred)
		lines = appendMissing(lines, lineFound, inferred, declared)
	}
	golden.Check(t, filepath.Join(testdata, inferredAmongRules), strings.Join(lines, token.TextNewline))
}

func appendMissing(lines []string, format string, from, in []string) []string {
	has := make(map[string]bool, len(in))
	for _, line := range in {
		has[line] = true
	}
	for _, line := range from {
		if !has[line] {
			lines = append(lines, fmt.Sprintf(format, line))
		}
	}
	return lines
}

func assignedLines(tb testing.TB, a *analyzer.Analyzer, f codextest.File) []string {
	tb.Helper()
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
	return append(lines, issueLines(tb, a, []codextest.File{f})...)
}

func TestUndeclared(t *testing.T) {
	for _, project := range [...]string{undeclaredProject, undeclaredReferences, undeclaredGroups, undeclaredIncludes} {
		t.Run(project, func(t *testing.T) {
			cb, files := codextest.Load(t, filepath.Join(testdata, project))
			a := analyzer.New(cb, inferring(codextest.Loader(t, files)))
			var lines []string
			for _, f := range files {
				lines = append(lines, assignedLines(t, a, f)...)
			}
			golden.Check(t, filepath.Join(testdata, project+goldenExt), strings.Join(lines, token.TextNewline))
		})
	}
}

// The analyzers that infer are lent to whoever asks, each of which has a view of the codebase
// that notes what it asks for.
func TestInferringLeavesNothingToTheNextAnalyzer(t *testing.T) {
	for _, project := range [...]string{undeclaredProject, undeclaredReferences, undeclaredGroups, undeclaredIncludes} {
		t.Run(project, func(t *testing.T) {
			cb, files := codextest.Load(t, filepath.Join(testdata, project))
			for _, f := range files {
				a := analyzer.New(cb, inferring(codextest.Loader(t, files)))
				a.File(f.Input())
				if held := a.HeldForOthers(f.Input()); len(held) > 0 {
					t.Errorf(errHeldForOthers, f.Path, held)
				}
			}
		})
	}
}

// Nothing runs after an included file that always exits, but nothing is reported either, for
// elsewhere it may be another file.
func TestEndingIncludes(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, endingIncludes))
	a := analyzer.New(cb, inferring(codextest.Loader(t, files)))
	lines := append(issueLines(t, a, files), codextest.UnreachedReport(a, files, codextest.Base))
	golden.Check(t, filepath.Join(testdata, endingIncludes+goldenExt), strings.Join(lines, token.TextNewline))
}

// A call that takes an unknown value tells what it is. What the call before was not
// reported for is not reported for the next one.
func TestUndeclaredAccepted(t *testing.T) {
	project := filepath.Join(testdata, undeclaredAccepted)
	cb, files := codextest.Load(t, project)
	var lines []string
	for level := analyzer.MaxLevel - 3; level <= analyzer.MaxLevel; level++ {
		cfg := inferring(codextest.Loader(t, files))
		cfg.Strict = analyzer.Configure(level).Strict
		lines = append(append(lines, fmt.Sprintf(lineUndeclaredLevel, level)), issueLines(t, analyzer.New(cb, cfg), files)...)
	}
	golden.Check(t, project+goldenExt, strings.Join(lines, token.TextNewline))
}

// The proof rules take no union as fitting because one of its members does.
func TestInferredUnionsAreStrictForProof(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, undeclaredProject))
	files = slices.DeleteFunc(files, func(f codextest.File) bool { return filepath.Base(f.Path) != undeclaredUnions })
	cfg := inferring(codextest.Loader(t, files))
	cfg.EnableProofRules()
	cfg.Features |= analyzer.FeatureInferUndeclared
	golden.Check(t, filepath.Join(testdata, provenUnions), strings.Join(issueLines(t, analyzer.New(cb, cfg), files), token.TextNewline))
}

// What a class takes by reference counts before anything asked for the class.
func TestUndeclaredSupplied(t *testing.T) {
	project := filepath.Join(testdata, undeclaredSupplied)
	src, err := os.ReadFile(filepath.Join(project, suppliedFile))
	if err != nil {
		t.Fatal(err)
	}
	cb, files := codextest.Load(t, project)
	cb.SupplyClasses(func(name string) (string, string, bool) {
		return suppliedFile, string(src), name == suppliedClass
	})
	golden.Check(t, project+goldenExt, strings.Join(assignedLines(t, analyzer.New(cb, inferring(nil)), files[0]), token.TextNewline))
}

// TestInferenceReadsBodiesFewTimes shows how often inference reads the bodies of a
// file that is analysed on its own, and what that gives.
func TestInferenceReadsBodiesFewTimes(t *testing.T) {
	limits := map[string]int{}
	for _, c := range casefile.Fixed(t, readingLimits, 2) {
		times, err := strconv.Atoi(c[1])
		if err != nil {
			t.Fatal(err)
		}
		limits[c[0]] = times
	}
	cb, files := codextest.Load(t, filepath.Join(testdata, readingsProject))
	var lines []string
	for _, f := range files {
		name := filepath.Base(f.Path)
		limit, ok := limits[name]
		if !ok {
			t.Fatalf(errUnlimited, readingLimits, name)
		}
		bodies, bytes := bodiesOf(f.Tree)
		work := analyzer.New(cb, inferring(nil)).Work(f.Input())
		read := work[analyzer.BytesRead]
		if read > limit*bytes {
			t.Errorf(errRead, name, read, bytes, limit)
		}
		lines = append(lines, fmt.Sprintf(lineRead, name, bodies, bytes, work[analyzer.BodiesRead], read))
		lines = append(lines, assignedLines(t, analyzer.New(cb, inferring(nil)), f)...)
	}
	golden.Check(t, filepath.Join(testdata, readingsProject+goldenExt), strings.Join(lines, token.TextNewline))
}

func bodiesOf(tree *ast.File) (count, bytes int) {
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		var body ast.Block
		switch n.Kind() {
		case ast.KindFunctionDecl:
			body = ast.Narrow[ast.FunctionDecl](n).Body()
		case ast.KindMethod:
			body = ast.Narrow[ast.Method](n).Body()
		default:
			return true
		}
		if !body.IsNil() {
			count++
			bytes += int(body.Span().End - body.Span().Start)
		}
		return true
	})
	return count, bytes
}

func TestUndeclaredWithoutLoad(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, undeclaredProject))
	shared, own := analyzer.New(cb, inferring(codextest.Loader(t, files))), analyzer.New(cb, inferring(nil))
	for _, f := range files {
		want, got := strings.Join(assignedLines(t, shared, f), token.TextNewline), strings.Join(assignedLines(t, own, f), token.TextNewline)
		if got != want {
			t.Errorf(errOrderShows, f.Path, golden.Diff(got, want))
		}
	}
}

func TestUndeclaredFromAnywhere(t *testing.T) {
	sameFromAnywhere(t, undeclaredProject, filesBetweenFirst)
}

func TestUndeclaredGroupsFromAnywhere(t *testing.T) {
	sameFromAnywhere(t, undeclaredGroups, 1)
}

func TestUndeclaredIncludesFromAnywhere(t *testing.T) {
	sameFromAnywhere(t, undeclaredIncludes, 1)
}

// sameFromAnywhere has different files ask first for what all of them ask.
func sameFromAnywhere(t *testing.T, project string, between int) {
	alone := func(at int) (*codex.Codebase, []codextest.File, analyzer.Config) {
		cb, files := codextest.Load(t, filepath.Join(testdata, project))
		cfg := inferring(codextest.Loader(t, files))
		analyzer.New(cb, cfg).File(files[at].Input())
		return cb, files, cfg
	}
	cb, files, cfg := alone(0)
	a := analyzer.New(cb, cfg)
	want := make([]string, len(files))
	for i, f := range files {
		want[i] = strings.Join(assignedLines(t, a, f), token.TextNewline)
	}
	for first := 0; first < len(files); first += between {
		cb, files, cfg := alone(first)
		sameAtOnce(t, cb, files, cfg, want)
	}
	cb, files = codextest.Load(t, filepath.Join(testdata, project))
	sameAtOnce(t, cb, files, inferring(codextest.Loader(t, files)), want)
}

// sameAtOnce has an analyzer for each file ask at the same time.
func sameAtOnce(t *testing.T, cb *codex.Codebase, files []codextest.File, cfg analyzer.Config, want []string) {
	var asking sync.WaitGroup
	for i, f := range slices.Backward(files) {
		asking.Go(func() {
			if got := strings.Join(assignedLines(t, analyzer.New(cb, cfg), f), token.TextNewline); got != want[i] {
				t.Errorf(errOrderShows, f.Path, golden.Diff(got, want[i]))
			}
		})
	}
	asking.Wait()
}

func TestOnlyFilesToInferFromAreLoaded(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, unloadedProject))
	load := codextest.Loader(t, files)
	analyzer.New(cb, inferring(func(path string) analyzer.Input {
		t.Errorf(errLoaded, path)
		return load(path)
	})).File(files[0].Input())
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
	lines := assignedLines(t, a, caller)
	add(filepath.Join(project, undeclaredEdited), undeclaredGiven)
	lines = append(lines, assignedLines(t, a, caller)...)
	golden.Check(t, filepath.Join(testdata, undeclaredChange+goldenExt), strings.Join(lines, token.TextNewline))
}
