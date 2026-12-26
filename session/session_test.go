package session_test

import (
	"errors"
	"fmt"
	"io/fs"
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
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	pluginName   = "facts"
	fixture      = "testdata/project"
	untyped      = "testdata/untyped"
	untypedEdits = "testdata/untypededits"
	edits        = "testdata/edits"
	openGolden   = "testdata/opened.txt"
	editedGolden = "testdata/edited.txt"
	removed      = "testdata/removed.txt"
	allGolden    = "testdata/all.txt"
	untypedFound = "testdata/untyped.txt"
	untypedAfter = "testdata/untypededited.txt"
	priceFile    = "src/Price.php"
	entityFile   = "src/Entity.php"
	invoiceFile  = "src/Invoice.php"
	reportFile   = "src/Report.php"
	addedFile    = "src/Added.php"
	aliasesFile  = "src/aliases.php"
	clockFile    = "vendor/acme/clock/src/Clock.php"
	missingDir   = "missing"
	classEntity  = `App\Entity`
	classAdded   = `App\Added`
	classAlias   = `App\Bill`
	classClock   = `Acme\Clock\Clock`
	needleID     = "$id"
	typeInt      = "int"
	typeString   = "string"
	lineChanged  = "%s changes %s\n"
	lineFile     = "%s\n"
	separator    = " "
	lookups      = 4
	rounds       = 25

	errVariables   = "variables at %s: %v"
	errDiffers     = "%s differs:\n%s"
	errIssues      = "%s reports %v"
	errNotAnalysed = "%s: got %v, want ErrNotAnalysed"
	errUnnamed     = "%v does not name %s"
	errTreeHeld    = "the replaced tree of %s is still held"
	errPosition    = "%s at %s is %s, want %s"
	errPluginRuns  = "the plugin was built %d times, want %d"
	errAlias       = "%s is declared before %t, during %t, after %t"
	errFound       = "%s found: %t"
	errContext     = "got %v, want %v"
)

func at(tb testing.TB, name string) string {
	tb.Helper()
	path, err := filepath.Abs(filepath.Join(fixture, filepath.FromSlash(name)))
	if err != nil {
		tb.Fatal(err)
	}
	return path
}

func edited(tb testing.TB, name string) string {
	tb.Helper()
	data, err := os.ReadFile(filepath.Join(edits, filepath.Base(name)))
	if err != nil {
		tb.Fatal(err)
	}
	return string(data)
}

func located(tb testing.TB) project.Root {
	tb.Helper()
	return locatedAt(tb, fixture)
}

func locatedAt(tb testing.TB, dir string) project.Root {
	tb.Helper()
	path, err := filepath.Abs(dir)
	if err != nil {
		tb.Fatal(err)
	}
	return project.Root{Host: composertest.Host(tb, hostfs.OS()), Dir: path, Version: token.Latest}
}

func open(tb testing.TB, cfg analyzer.Config, use ...plugins.Plugin) *session.Session {
	tb.Helper()
	s, err := session.Open(located(tb), cfg, use...)
	if err != nil {
		tb.Fatal(err)
	}
	return s
}

func set(tb testing.TB, s *session.Session, name string) []string {
	tb.Helper()
	changed, err := s.Set(at(tb, name), edited(tb, name))
	if err != nil {
		tb.Fatal(err)
	}
	return changed
}

func inspect(tb testing.TB, s *session.Session, name string) session.Inspection {
	tb.Helper()
	seen, err := s.Inspect(at(tb, name))
	if err != nil {
		tb.Fatal(err)
	}
	return seen
}

func report(tb testing.TB, s *session.Session) string {
	tb.Helper()
	return reportFrom(tb, located(tb), s)
}

func reportFrom(tb testing.TB, root project.Root, s *session.Session) string {
	tb.Helper()
	var lines []string
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			tb.Fatal(err)
		}
		lines = codextest.AppendResult(lines, codextest.Rel(tb, root.Dir, path), seen.Tree, seen.Src, seen.Result, seen.Issues())
		if err := s.Issues(path, func(src string, issues []analyzer.Issue) {
			if src != seen.Src || !slices.EqualFunc(issues, seen.Issues(), sameIssue) {
				tb.Errorf(errIssues, path, issues)
			}
		}); err != nil {
			tb.Fatal(err)
		}
	}
	return strings.Join(lines, token.TextNewline)
}

func sameIssue(a, b analyzer.Issue) bool {
	return a.Code == b.Code && a.Span == b.Span && a.Message() == b.Message()
}

func TestOpenAnalysesOutsideVendor(t *testing.T) {
	golden.Check(t, openGolden, report(t, open(t, analyzer.Configure(analyzer.DefaultLevel))))
}

func everything(string) bool { return true }

func TestOpenReportsWhatTheHandWiredPipelineDoes(t *testing.T) {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Analysed = everything
	p := codextest.Composer(t, fixture)
	cb, files := p.Load(t, token.Latest, nil, p.Sources...)
	want := codextest.Report(analyzer.New(cb, cfg), files, codextest.Relative(t, p.Root))
	golden.Check(t, allGolden, want)
	golden.Check(t, allGolden, report(t, open(t, cfg)))
}

func TestCheckReportsWhatIssuesDoes(t *testing.T) {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Analysed = everything
	s := open(t, cfg)
	var checked []string
	s.Check(func(path, src string, issues []analyzer.Issue) {
		checked = append(checked, path)
		if err := s.Issues(path, func(want string, one []analyzer.Issue) {
			if src != want || !slices.EqualFunc(issues, one, sameIssue) {
				t.Errorf(errIssues, path, issues)
			}
		}); err != nil {
			t.Error(err)
		}
	})
	if want := s.Files(); !slices.Equal(checked, want) {
		t.Errorf(errContext, checked, want)
	}
}

func TestCheckInfersTheSameOnAnyNumberOfCores(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(0))
	for _, cores := range [...]int{1, 2, lookups} {
		runtime.GOMAXPROCS(cores)
		root, s := inferring(t)
		s.Check(func(string, string, []analyzer.Issue) {})
		golden.Check(t, untypedFound, reportFrom(t, root, s))
	}
}

func inferring(tb testing.TB) (project.Root, *session.Session) {
	tb.Helper()
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.Features |= analyzer.FeatureInferUndeclared
	root := locatedAt(tb, untyped)
	s, err := session.Open(root, cfg)
	if err != nil {
		tb.Fatal(err)
	}
	return root, s
}

func TestUpdatesReachWhatIsInferredFromABody(t *testing.T) {
	root, s := inferring(t)
	reportFrom(t, root, s)
	price := filepath.Join(root.Dir, priceFile)
	seen, err := s.Inspect(price)
	if err != nil {
		t.Fatal(err)
	}
	replaced := weak.Make(seen.Tree)
	src, err := os.ReadFile(filepath.Join(untypedEdits, priceFile))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Set(price, string(src)); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	if replaced.Value() != nil {
		t.Errorf(errTreeHeld, priceFile)
	}
	golden.Check(t, untypedAfter, reportFrom(t, root, s))
}

func TestCheckLeavesOutARemovedFile(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	s.Check(func(string, string, []analyzer.Issue) {
		if _, err := s.Remove(at(t, reportFile)); err != nil {
			t.Error(err)
		}
	})
	s.Check(func(path, _ string, _ []analyzer.Issue) {
		if path == at(t, reportFile) {
			t.Errorf(errFound, path, true)
		}
	})
}

func TestUpdates(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	report(t, s)
	var out strings.Builder
	for _, name := range []string{entityFile, addedFile} {
		fmt.Fprintf(&out, lineChanged, name, strings.Join(set(t, s, name), separator))
	}
	golden.Check(t, editedGolden, out.String()+report(t, s))

	out.Reset()
	for _, name := range []string{entityFile, entityFile, addedFile} {
		changed, err := s.Remove(at(t, name))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineChanged, name, strings.Join(changed, separator))
	}
	golden.Check(t, removed, out.String()+report(t, s))
}

func typeOfID(tb testing.TB, seen session.Inspection) string {
	tb.Helper()
	offset := uint32(strings.LastIndex(seen.Src, needleID))
	_, typ := seen.TypeAt(offset)
	vars := seen.VariablesAt(offset)
	i := slices.IndexFunc(vars, func(v analyzer.Variable) bool { return token.TextVariablePrefix+v.Name == needleID })
	if i < 0 || vars[i].Type.String() != typ.String() {
		tb.Fatalf(errVariables, needleID, vars)
	}
	return typ.String()
}

func TestAnInspectionOutlivesUpdates(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	before := inspect(t, s, reportFile)
	set(t, s, entityFile)
	after := inspect(t, s, reportFile)
	for range 2 {
		if _, err := s.Remove(at(t, reportFile)); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		seen session.Inspection
		want string
	}{{before, typeInt}, {after, typeString}} {
		if got := typeOfID(t, c.seen); got != c.want {
			t.Errorf(errPosition, needleID, reportFile, got, c.want)
		}
	}
}

func TestFilesThatAreNotAnalysed(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	if _, err := s.Remove(at(t, reportFile)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{reportFile, clockFile, addedFile} {
		path := at(t, name)
		_, inspected := s.Inspect(path)
		for _, err := range []error{inspected, s.Issues(path, func(string, []analyzer.Issue) { t.Error(path) })} {
			if !errors.Is(err, session.ErrNotAnalysed) {
				t.Errorf(errNotAnalysed, path, err)
			} else if !strings.Contains(err.Error(), path) {
				t.Errorf(errUnnamed, err, path)
			}
		}
	}
	data, err := os.ReadFile(at(t, clockFile))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Set(at(t, clockFile), string(data)); err != nil {
		t.Fatal(err)
	}
	if seen := inspect(t, s, clockFile); len(seen.Issues()) == 0 {
		t.Errorf(errFound, clockFile, false)
	}
}

func TestMisuse(t *testing.T) {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Load = func(string) analyzer.Input { return analyzer.Input{} }
	_, load := session.Open(located(t), cfg)
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	_, relativeSet := s.Set(entityFile, token.TextNone)
	_, relativeRemove := s.Remove(entityFile)
	missing := located(t)
	missing.Dir = filepath.Join(missing.Dir, missingDir)
	_, absent := session.Open(missing, analyzer.Configure(analyzer.DefaultLevel))
	_, unindexed := missing.Index()
	for _, c := range []struct {
		got, want error
		named     string
	}{
		{load, session.ErrLoad, at(t, token.TextNone)},
		{relativeSet, session.ErrNotAbsolute, entityFile},
		{relativeRemove, session.ErrNotAbsolute, entityFile},
		{absent, fs.ErrNotExist, missing.Dir},
		{unindexed, fs.ErrNotExist, missing.Dir},
	} {
		if !errors.Is(c.got, c.want) {
			t.Errorf(errContext, c.got, c.want)
		} else if !strings.Contains(c.got.Error(), c.named) {
			t.Errorf(errUnnamed, c.got, c.named)
		}
	}
}

func TestAnAliasIsFoundOnceItsFileIsSet(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	declared := func() (ok bool) {
		s.Read(func(d session.Declarations) { _, ok = d.Class(classAlias) })
		return ok
	}
	before := declared()
	set(t, s, aliasesFile)
	during := declared()
	if _, err := s.Remove(at(t, aliasesFile)); err != nil {
		t.Fatal(err)
	}
	if after := declared(); before || !during || after {
		t.Errorf(errAlias, classAlias, before, during, after)
	}
}

func TestIndex(t *testing.T) {
	index, err := located(t).Index()
	if err != nil {
		t.Fatal(err)
	}
	for class, name := range map[string]string{classEntity: entityFile, classClock: clockFile} {
		if decl, ok := index.Class(class); !ok || decl.Path != at(t, name) {
			t.Errorf(errPosition, class, name, decl.Path, at(t, name))
		}
	}
}

func TestPluginFacts(t *testing.T) {
	built := 0
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	s := open(t, cfg, plugins.Plugin{Name: pluginName, Discover: func(plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{
			Declared: []plugins.Source{{Path: addedFile, Src: edited(t, addedFile)}},
			Excludes: []string{at(t, reportFile), filepath.Dir(at(t, clockFile))},
			Extend: func(*codex.Codebase) analyzer.Extender {
				built++
				return func() analyzer.Extensions { return analyzer.Extensions{} }
			},
		}, nil
	}})
	var files strings.Builder
	for _, path := range s.Files() {
		fmt.Fprintf(&files, lineFile, codextest.Rel(t, at(t, token.TextNone), path))
	}
	if want := fmt.Sprintf(lineFile+lineFile, entityFile, invoiceFile); files.String() != want {
		t.Errorf(errDiffers, fixture, files.String())
	}
	s.Read(func(d session.Declarations) {
		if _, ok := d.Class(classClock); ok {
			t.Errorf(errFound, classClock, ok)
		}
		if !d.Extends(classAdded, classEntity) {
			t.Errorf(errFound, addedFile, false)
		}
	})
	inspect(t, s, invoiceFile)
	inspect(t, s, invoiceFile)
	set(t, s, entityFile)
	inspect(t, s, invoiceFile)
	if built != 2 {
		t.Errorf(errPluginRuns, built, 2)
	}
}

func TestUseMayUpdate(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	if err := s.Issues(at(t, reportFile), func(string, []analyzer.Issue) { set(t, s, entityFile) }); err != nil {
		t.Fatal(err)
	}
	if got := typeOfID(t, inspect(t, s, reportFile)); got != typeString {
		t.Errorf(errPosition, needleID, reportFile, got, typeString)
	}
}

func TestLookupsAndUpdatesRunConcurrently(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel), plugins.Library(pluginName, func(cb *codex.Codebase) analyzer.Extender {
		cb.Class(classEntity)
		return func() analyzer.Extensions { return analyzer.Extensions{} }
	}))
	original, err := os.ReadFile(at(t, entityFile))
	if err != nil {
		t.Fatal(err)
	}
	versions := [...]string{string(original), edited(t, entityFile)}
	added := edited(t, addedFile)
	var group sync.WaitGroup
	for range lookups {
		group.Go(func() {
			for range rounds {
				seen, err := s.Inspect(at(t, reportFile))
				if err != nil {
					t.Error(err)
					return
				}
				if got := typeOfID(t, seen); got != typeInt && got != typeString {
					t.Errorf(errPosition, needleID, reportFile, got, typeInt)
				}
				ast.Walk(seen.Tree.Program(), func(n ast.Node) bool { return seen.TypeOf(n.ID()).String() != token.TextNone || true })
				for _, path := range s.Files() {
					err := s.Issues(path, func(_ string, issues []analyzer.Issue) {
						for _, issue := range issues {
							_ = issue.Message()
						}
					})
					if err != nil && !errors.Is(err, session.ErrNotAnalysed) {
						t.Error(err)
					}
				}
				s.Read(func(d session.Declarations) { d.Class(classEntity) })
			}
		})
	}
	group.Go(func() {
		for i := range rounds {
			_, replaced := s.Set(at(t, entityFile), versions[i%len(versions)])
			_, created := s.Set(at(t, addedFile), added)
			_, deleted := s.Remove(at(t, addedFile))
			if err := errors.Join(replaced, created, deleted); err != nil {
				t.Error(err)
			}
		}
	})
	group.Wait()
}
