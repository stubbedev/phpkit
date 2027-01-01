package session_test

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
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
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/countingtest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	errProves   = "the result proves: %v, want %v"
	errPanicked = "panicked with %v"
	panicCores  = 4

	prefixesTried      = 4
	errPrefix          = "%s completes to:\n%s\nwant:\n%s"
	pluginName         = "facts"
	fixture            = "testdata/project"
	untyped            = "testdata/untyped"
	untypedEdits       = "testdata/untypededits"
	edits              = "testdata/edits"
	reflecting         = "testdata/reflecting"
	extending          = "testdata/reflectingedits"
	resting            = "testdata/resting"
	answeringRoot      = "testdata/answering"
	restingEdits       = "testdata/restingedits"
	restingSteps       = "restingsteps.txt"
	restingFound       = "testdata/resting.txt"
	sources            = "src"
	effectsProject     = "testdata/effects"
	completionProject  = "testdata/completion"
	completionFile     = "src/cursor.php"
	completionCases    = "testdata/completion/cases.txt"
	completionGolden   = "testdata/completion.txt"
	completionMark     = "|>"
	completionHead     = "<?php namespace Shop; "
	completionWord     = "\t%s %s: %v possibly %v fits %v"
	completionLine     = "\t%s %v: %v argument %v possibly %v fits %v"
	completionBuiltins = "\tbuiltins %v"
	builtinsListed     = 1
	graphProject       = "testdata/graph"
	graphFile          = "src/app.php"
	graphEntries       = "testdata/graph/entries.txt"
	graphGolden        = "testdata/graph.txt"
	callersGolden      = "testdata/callers.txt"
	callerLine         = "\t%d %s uses %s, %v, %v"
	callerOpen         = "\topen in %s: %s"
	errNotBack         = "%s uses %s, but Graph.To does not have it"
	graphWay           = "\t%s"
	graphCalled        = `App\twice`
	errNoCall          = "the reference to %s is a %s and not its call"
	graphArrow         = " > "
	graphOpen          = "\topen in %s: %s %s: %s %s"
	graphUnreached     = "\tnot reached: %s"
	graphMayReach      = ", but maybe by %s"
	variablesGolden    = "testdata/variables.txt"
	variablesProject   = "testdata/variables"
	throwsProject      = "testdata/throws"
	throwsGolden       = "testdata/throws.txt"
	effectsGolden      = "testdata/effects.txt"
	effectLine         = "%s %v at %d"
	effectsLine        = "%v => %s"
	effectSeparator    = ", "

	referencesProject = "testdata/references"
	referencesGolden  = "testdata/references.txt"
	symbolLine        = "%v %v"
	referenceLine     = "\t%s:%d:%d %v %s"
	writtenMark       = ", written"
	valueMark         = " = "
	parametersGolden  = "testdata/parameters.txt"
	parameterLine     = "%s %d of %v %s"
	errParameter      = "%s:%d is no parameter"
	errNotDeclared    = "no declaration of %v"
	opSet             = "set"
	lineRest          = "%s names [%s], %s differ"
	openGolden        = "testdata/opened.txt"
	editedGolden      = "testdata/edited.txt"
	removed           = "testdata/removed.txt"
	allGolden         = "testdata/all.txt"
	untypedFound      = "testdata/untyped.txt"
	untypedAfter      = "testdata/untypededited.txt"
	reachGolden       = "testdata/untypedreach.txt"
	getters           = "testdata/getters"
	getterEdits       = "testdata/getteredits"
	counterFile       = "src/Counter.php"
	labelFile         = "src/Label.php"
	loneFile          = "src/Lone.php"
	bodyEdits         = "testdata/bodies.txt"
	followed          = "testdata/followed"
	followedEdits     = "testdata/followedbodies.txt"
	yielded           = "testdata/yielded"
	yieldedEdits      = "testdata/yieldedbodies.txt"
	yieldedReached    = "testdata/yieldedreach.txt"
	priceFile         = "src/Price.php"
	entityFile        = "src/Entity.php"
	invoiceFile       = "src/Invoice.php"
	reportFile        = "src/Report.php"
	refundFile        = "src/refund.php"
	ratesFile         = "src/rates.php"
	drawingFile       = "src/drawing.php"
	drawerFile        = "src/Drawer.php"
	addedFile         = "src/Added.php"
	mineFile          = "src/Mine.php"
	nestedFile        = "src/nested.php"
	readerFile        = "src/Reader.php"
	aliasesFile       = "src/aliases.php"
	clockFile         = "vendor/acme/clock/src/Clock.php"
	missingDir        = "missing"
	classEntity       = `App\Entity`
	classAdded        = `App\Added`
	classAlias        = `App\Bill`
	classLone         = `Shop\Lone`
	classClock        = `Acme\Clock\Clock`
	parameterKey      = "reflectionparameter"
	needleID          = "$id"
	typeInt           = "int"
	typeString        = "string"
	lineChanged       = "%s changes %s\n"
	lineFile          = "%s\n"
	lineReach         = "%s: %s"
	lineEdit          = "%s %s => %s"
	lineStep          = "%s %s"
	stepRestored      = "restored"
	stepRemoved       = "removed"
	stepAdded         = "added"
	everyFile         = "all"
	separator         = " "
	lookups           = 4
	rounds            = 25
	shuffles          = 4
	randomEdits       = 60
	chainedFiles      = 1000
	looksPerFile      = 5

	errVariables        = "variables at %s: %v"
	errDiffers          = "%s differs:\n%s"
	errIssues           = "%s reports %v"
	errReferencesNaming = "%v: a search by its name misses %v"
	errReferencesIn     = "%v: by file %v, together %v"
	errNotAnalysed      = "%s: got %v, want ErrNotAnalysed"
	errCount            = "%s has %d issues"
	errLooks            = "a chain of %d files reaches %d by looking at %d asks"
	errUnnamed          = "%v names every file or not %s"
	errTreeHeld         = "the replaced tree of %s is still held"
	errPosition         = "%s at %s is %s, want %s"
	errPluginRuns       = "the plugin was built %d times, want %d"
	errAlias            = "%s is declared before %t, during %t, after %t"
	errFound            = "%s found: %t"
	errContext          = "got %v, want %v"
	errUnreached        = "%s changes %s, which is not named:\n%s\nis now\n%s"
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

func set(tb testing.TB, s *session.Session, name string) session.Change {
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
	if err := session.Check(t.Context(), s, func(path, src string, issues []analyzer.Issue) struct{} {
		if err := s.Issues(path, func(want string, one []analyzer.Issue) {
			if src != want || !slices.EqualFunc(issues, one, sameIssue) {
				t.Errorf(errIssues, path, issues)
			}
		}); err != nil {
			t.Error(err)
		}
		return struct{}{}
	}, func(path string, _ struct{}) { checked = append(checked, path) }); err != nil {
		t.Fatal(err)
	}
	if want := s.Files(); !slices.Equal(checked, want) {
		t.Errorf(errContext, checked, want)
	}
}

func TestCheckInfersTheSameOnAnyNumberOfCores(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(0))
	for _, cores := range [...]int{1, 2, lookups} {
		runtime.GOMAXPROCS(cores)
		root, s := openUntyped(t, provingConfig())
		if err := session.Check(t.Context(), s, noIssues, func(string, struct{}) {}); err != nil {
			t.Fatal(err)
		}
		golden.Check(t, untypedFound, reportFrom(t, root, s))
	}
}

func inferringConfig() analyzer.Config { return analyzer.Configure(analyzer.MaxLevel) }

func declaredConfig() analyzer.Config {
	cfg := inferringConfig()
	cfg.Features &^= analyzer.FeatureInferUndeclared
	return cfg
}

func provingDeclaredConfig() analyzer.Config {
	cfg := inferringConfig()
	cfg.EnableProofRules()
	return cfg
}

func provingConfig() analyzer.Config {
	cfg := provingDeclaredConfig()
	cfg.Features |= analyzer.FeatureInferUndeclared
	return cfg
}

func openUntyped(tb testing.TB, cfg analyzer.Config) (project.Root, *session.Session) {
	tb.Helper()
	return openAt(tb, untyped, cfg)
}

func openAt(tb testing.TB, dir string, cfg analyzer.Config) (project.Root, *session.Session) {
	tb.Helper()
	root := locatedAt(tb, dir)
	s, err := session.Open(root, cfg)
	if err != nil {
		tb.Fatal(err)
	}
	return root, s
}

func TestUpdatesReachWhatIsInferredFromABody(t *testing.T) {
	root, s := openUntyped(t, provingConfig())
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

// analysed adds what is found in each of the files to what was found before.
func analysed(tb testing.TB, dir string, s *session.Session, paths []string, found map[string]string) {
	tb.Helper()
	for _, path := range paths {
		seen, err := s.Inspect(path)
		if err != nil {
			tb.Fatal(err)
		}
		lines := codextest.AppendResult(nil, codextest.Rel(tb, dir, path), seen.Tree, seen.Src, seen.Result, seen.Issues())
		found[path] = strings.Join(lines, token.TextNewline)
	}
}

type bodyAt struct {
	name string
	span ast.Span
}

func bodiesOf(seen session.Inspection) []bodyAt {
	var bodies []bodyAt
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if m, ok := ast.As[ast.Method](n); ok && !m.Body().IsNil() {
			bodies = append(bodies, bodyAt{m.Name().Span().Text(seen.Src), m.Body().Span()})
		}
		if f, ok := ast.As[ast.FunctionDecl](n); ok {
			bodies = append(bodies, bodyAt{f.Name().Span().Text(seen.Src), f.Body().Span()})
		}
		return true
	})
	return bodies
}

// reaching is a session of which only the files that updates name are analysed
// again, next to one that is analysed whole after each update that leaves some out.
type reaching struct {
	testing.TB
	dir       string
	s, whole  *session.Session
	kept, all map[string]string
	lines     []string
}

func (r *reaching) update(what string, apply func(*session.Session) (session.Change, error)) {
	r.Helper()
	change, err := apply(r.s)
	if err != nil {
		r.Fatal(err)
	}
	if _, err := apply(r.whole); err != nil {
		r.Fatal(err)
	}
	files := r.s.Files()
	r.lines = append(r.lines, fmt.Sprintf(lineReach, what, named(r, r.dir, change.Files, files)))
	analysed(r, r.dir, r.s, change.Files, r.kept)
	if slices.Equal(change.Files, files) {
		return
	}
	analysed(r, r.dir, r.whole, files, r.all)
	for _, path := range files {
		if r.kept[path] != r.all[path] {
			r.Fatalf(errUnreached, what, path, r.kept[path], r.all[path])
		}
	}
}

func (r *reaching) set(what, path, src string) {
	r.Helper()
	r.update(what, func(s *session.Session) (session.Change, error) { return s.Set(path, src) })
}

func newReaching(tb testing.TB, dir string, cfg analyzer.Config) *reaching {
	tb.Helper()
	root, s := openAt(tb, dir, cfg)
	_, whole := openAt(tb, dir, cfg)
	return &reaching{TB: tb, dir: root.Dir, s: s, whole: whole, kept: map[string]string{}, all: map[string]string{}}
}

// edit gives each method and function of the file the bodies in turn, and in the end
// all their own.
func (r *reaching) edit(path string, edits []string) {
	r.Helper()
	seen, err := r.whole.Inspect(path)
	if err != nil {
		r.Fatal(err)
	}
	name := codextest.Rel(r, r.dir, path)
	for _, body := range bodiesOf(seen) {
		for _, edit := range edits {
			r.set(fmt.Sprintf(lineEdit, name, body.name, edit), path, seen.Src[:body.span.Start]+edit+seen.Src[body.span.End:])
		}
	}
	r.set(fmt.Sprintf(lineStep, name, stepRestored), path, seen.Src)
}

func editsOf(tb testing.TB, file string) []string {
	tb.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		tb.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), token.TextNewline)
}

func TestUpdatesNameTheFilesTheyReach(t *testing.T) {
	for _, c := range [...]struct {
		dir, edits, reached string
		cfg                 analyzer.Config
	}{
		{untyped, bodyEdits, reachGolden, provingConfig()},
		{yielded, yieldedEdits, yieldedReached, provingDeclaredConfig()},
	} {
		t.Run(filepath.Base(c.dir), func(t *testing.T) {
			r := newReaching(t, c.dir, c.cfg)
			files, edits := r.s.Files(), editsOf(t, c.edits)
			analysed(t, r.dir, r.s, files, r.kept)
			for _, path := range files {
				r.edit(path, edits)
				seen, err := r.whole.Inspect(path)
				if err != nil {
					t.Fatal(err)
				}
				name := codextest.Rel(t, r.dir, path)
				r.update(fmt.Sprintf(lineStep, name, stepRemoved), func(s *session.Session) (session.Change, error) { return s.Remove(path) })
				r.set(fmt.Sprintf(lineStep, name, stepAdded), path, seen.Src)
			}
			golden.Check(t, c.reached, strings.Join(r.lines, token.TextNewline))
		})
	}
}

// The edits stay, so that each meets what others left. Without the proof rules, a file may
// rest on what the bodies of another one do and not on the bodies.
func TestUpdatesInAnyOrderFindWhatANewSessionDoes(t *testing.T) {
	edits := editsOf(t, bodyEdits)
	for _, dir := range [...]string{untyped, getters} {
		for seed := range uint64(shuffles) {
			random, cfg := rand.New(rand.NewPCG(seed, seed)), provingConfig()
			if seed%2 == 0 {
				cfg = inferringConfig()
				cfg.Severities[analyzer.UninitializedProperty] = analyzer.Error
			}
			r := newReaching(t, dir, cfg)
			files, written := r.s.Files(), map[string]string{}
			analysed(t, r.dir, r.s, files, r.kept)
			for range randomEdits {
				path := files[random.IntN(len(files))]
				seen, err := r.whole.Inspect(path)
				if err != nil {
					t.Fatal(err)
				}
				bodies := bodiesOf(seen)
				if len(bodies) == 0 {
					continue
				}
				body, edit := bodies[random.IntN(len(bodies))], edits[random.IntN(len(edits))]
				written[path] = seen.Src[:body.span.Start] + edit + seen.Src[body.span.End:]
				r.set(fmt.Sprintf(lineEdit, codextest.Rel(t, r.dir, path), body.name, edit), path, written[path])
			}
			_, anew := openAt(t, dir, cfg)
			for path, src := range written {
				if _, err := anew.Set(path, src); err != nil {
					t.Fatal(err)
				}
			}
			found := map[string]string{}
			analysed(t, r.dir, anew, files, found)
			if !maps.Equal(r.kept, found) {
				t.Errorf(errContext, r.kept, found)
			}
		}
	}
}

// TestAnUpdateOfManyFilesDoesWhatOneOfEachDoes changes, removes and brings back files in batches.
func TestAnUpdateOfManyFilesDoesWhatOneOfEachDoes(t *testing.T) {
	edits := editsOf(t, bodyEdits)
	for seed := range uint64(shuffles) {
		random := rand.New(rand.NewPCG(seed, seed))
		r := newReaching(t, untyped, provingConfig())
		texts := map[string]string{}
		files := r.s.Files()
		for _, path := range files {
			seen, err := r.s.Inspect(path)
			if err != nil {
				t.Fatal(err)
			}
			texts[path] = seen.Src
		}
		analysed(t, r.dir, r.s, files, r.kept)
		for batch := range randomEdits {
			var set []plugins.Source
			var remove []string
			for _, at := range random.Perm(len(files))[:1+random.IntN(len(files)-1)] {
				path := files[at]
				seen, err := r.whole.Inspect(path)
				switch {
				case err != nil:
					set = append(set, plugins.Source{Path: path, Src: texts[path]})
				case random.IntN(shuffles) == 0:
					remove = append(remove, path)
				default:
					bodies := bodiesOf(seen)
					if len(bodies) == 0 {
						continue
					}
					body := bodies[random.IntN(len(bodies))]
					set = append(set, plugins.Source{Path: path, Src: seen.Src[:body.span.Start] + edits[random.IntN(len(edits))] + seen.Src[body.span.End:]})
				}
			}
			r.update(fmt.Sprint(set, remove, batch), func(s *session.Session) (session.Change, error) {
				if s == r.s {
					return s.Update(set, remove)
				}
				for _, path := range remove {
					if _, err := s.Remove(path); err != nil {
						return session.Change{}, err
					}
				}
				for _, f := range set {
					if _, err := s.Set(f.Path, f.Src); err != nil {
						return session.Change{}, err
					}
				}
				return session.Change{}, nil
			})
		}
	}
}

func TestAnUpdateThatFailsChangesNothing(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	before := report(t, s)
	gone := at(t, reportFile)
	change, err := s.Update([]plugins.Source{{Path: at(t, entityFile)}, {Path: entityFile}}, []string{gone})
	if !errors.Is(err, session.ErrNotAbsolute) || len(change.Files)+len(change.Classes) > 0 {
		t.Errorf(errContext, err, session.ErrNotAbsolute)
	}
	if after := report(t, s); after != before {
		t.Errorf(errContext, after, before)
	}
}

// TestUpdatesReachWhatIsFollowedThroughOtherFiles edits one body at a time, of code whose callers
// in other files rest on what all of it does.
func TestUpdatesReachWhatIsFollowedThroughOtherFiles(t *testing.T) {
	r := newReaching(t, followed, provingConfig())
	files := r.s.Files()
	analysed(t, r.dir, r.s, files, r.kept)
	for _, path := range files {
		seen, err := r.s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, body := range bodiesOf(seen) {
			for _, edit := range editsOf(t, followedEdits) {
				src := seen.Src[:body.span.Start] + edit + seen.Src[body.span.End:]
				change, err := r.s.Set(path, src)
				if err != nil {
					t.Fatal(err)
				}
				analysed(t, r.dir, r.s, change.Files, r.kept)
				_, anew := openAt(t, followed, provingConfig())
				if _, err := anew.Set(path, src); err != nil {
					t.Fatal(err)
				}
				analysed(t, r.dir, anew, files, r.all)
				if !maps.Equal(r.kept, r.all) {
					t.Fatalf(errContext, r.kept, r.all)
				}
			}
		}
		change, err := r.s.Set(path, seen.Src)
		if err != nil {
			t.Fatal(err)
		}
		analysed(t, r.dir, r.s, change.Files, r.kept)
	}
}

// An extension does not tell for which file it reads what a body does.
func TestAnyFileMayRestOnABodyThatAnExtensionRead(t *testing.T) {
	reading := plugins.Library(pluginName, func(cb *codex.Codebase) analyzer.Extender {
		if class, ok := cb.Class(classLone); ok {
			for look := range class.Members() {
				look.Member().Body(cb)
			}
		}
		return func(*codex.Codebase) analyzer.Extensions { return analyzer.Extensions{} }
	})
	for reads, use := range map[bool][]plugins.Plugin{false: nil, true: {reading}} {
		root := locatedAt(t, untyped)
		s, err := session.Open(root, inferringConfig(), use...)
		if err != nil {
			t.Fatal(err)
		}
		lone := filepath.Join(root.Dir, loneFile)
		seen, err := s.Inspect(lone)
		if err != nil {
			t.Fatal(err)
		}
		body := bodiesOf(seen)[0].span
		change, err := s.Set(lone, seen.Src[:body.Start]+editsOf(t, bodyEdits)[2]+seen.Src[body.End:])
		if err != nil {
			t.Fatal(err)
		}
		if slices.Equal(change.Files, s.Files()) != reads {
			t.Errorf(errContext, change.Files, s.Files())
		}
	}
}

// A call leaves what is known of a property while all methods it leads to only read.
func TestAMethodThatComesToWriteReachesItsCallers(t *testing.T) {
	r := newReaching(t, getters, provingConfig())
	analysed(t, r.dir, r.s, r.s.Files(), r.kept)
	caller := filepath.Join(r.dir, labelFile)
	before := r.kept[caller]
	src, err := os.ReadFile(filepath.Join(getterEdits, counterFile))
	if err != nil {
		t.Fatal(err)
	}
	r.set(counterFile, filepath.Join(r.dir, counterFile), string(src))
	analysed(t, r.dir, r.whole, []string{caller}, r.all)
	if r.kept[caller] != r.all[caller] || r.kept[caller] == before {
		t.Errorf(errUnreached, counterFile, labelFile, r.kept[caller], r.all[caller])
	}
}

// The proof rules read bodies on their own and forget results after any call that
// writes, so they are off: a file rests on the other through an inference alone, or
// through what a method reads whose result is remembered.
func TestUpdatesReachAFileAnalysedAlone(t *testing.T) {
	for alone, changed := range map[string]string{refundFile: ratesFile, drawingFile: drawerFile} {
		t.Run(alone, func(t *testing.T) {
			root, s := openUntyped(t, inferringConfig())
			alone, changed := filepath.Join(root.Dir, alone), filepath.Join(root.Dir, changed)
			analysed(t, root.Dir, s, []string{alone}, map[string]string{})
			seen, err := s.Inspect(changed)
			if err != nil {
				t.Fatal(err)
			}
			body := bodiesOf(seen)[0].span
			change, err := s.Set(changed, seen.Src[:body.Start]+editsOf(t, bodyEdits)[1]+seen.Src[body.End:])
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(change.Files, alone) || slices.Equal(change.Files, s.Files()) {
				t.Errorf(errUnnamed, change.Files, alone)
			}
		})
	}
}

// What a catch can tell of a builtin method ends where a class of the project may
// override it, and holds again without that class.
func TestAFileIsNamedWhenABuiltinItRestsOnIsExtended(t *testing.T) {
	for _, name := range [...]string{mineFile, nestedFile} {
		src, err := os.ReadFile(filepath.Join(extending, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, cfg := range [...]analyzer.Config{declaredConfig(), inferringConfig()} {
			root := locatedAt(t, reflecting)
			s, err := session.Open(root, cfg)
			if err != nil {
				t.Fatal(err)
			}
			reader, path := filepath.Join(root.Dir, readerFile), filepath.Join(root.Dir, name)
			for _, step := range [...]struct {
				apply  func() (session.Change, error)
				issues int
			}{
				{func() (session.Change, error) { return s.Set(path, string(src)) }, 1},
				{func() (session.Change, error) { return s.Remove(path) }, 0},
			} {
				if before := issuesAt(t, s, reader); before == step.issues {
					t.Errorf(errCount, readerFile, before)
				}
				change, err := step.apply()
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Contains(change.Classes, parameterKey) || !slices.Contains(change.Files, reader) {
					t.Errorf(errUnnamed, change, readerFile)
				}
				if after := issuesAt(t, s, reader); after != step.issues {
					t.Errorf(errCount, readerFile, after)
				}
			}
		}
	}
}

// What any code unsets, which classes have a __get(), what closures write and which methods
// take a reference is asked of the whole project. A file that rests on the answer is found
// again once another file changes it. So is one that reads a method as each of the classes
// that inherit it, while they are few.
func TestAFileIsNamedWhenWhatItAskedOfTheProjectChanges(t *testing.T) {
	var lines []string
	for _, cfg := range [...]analyzer.Config{declaredConfig(), inferringConfig()} {
		r := newReaching(t, resting, cfg)
		own := r.s.Files()
		found := map[string]string{}
		analysed(t, r.dir, r.s, r.s.Files(), found)
		for _, step := range casefile.Read(t, restingSteps) {
			path := filepath.Join(r.dir, sources, step[1])
			apply := func(s *session.Session) (session.Change, error) { return s.Remove(path) }
			if step[0] == opSet {
				src, err := os.ReadFile(filepath.Join(restingEdits, step[2]))
				if err != nil {
					t.Fatal(err)
				}
				apply = func(s *session.Session) (session.Change, error) { return s.Set(path, string(src)) }
			}
			change, err := apply(r.s)
			if err != nil {
				t.Fatal(err)
			}
			what := strings.Join(step, separator)
			fresh := map[string]string{}
			analysed(t, r.dir, freshLike(t, r, cfg), r.s.Files(), fresh)
			var differ []string
			for _, file := range own {
				if found[file] == fresh[file] {
					continue
				}
				differ = append(differ, codextest.Rel(t, r.dir, file))
				if !slices.Contains(change.Files, file) {
					t.Errorf(errUnreached, what, file, found[file], fresh[file])
				}
			}
			classes := strings.ReplaceAll(strings.Join(change.Classes, separator), r.dir, token.TextNone)
			classes = codextest.SlashPaths(classes, strings.TrimPrefix(path, r.dir))
			lines = append(lines, fmt.Sprintf(lineRest, what, classes, strings.Join(differ, separator)))
			analysed(t, r.dir, r.s, r.s.Files(), found)
			for file, want := range fresh {
				if found[file] != want {
					t.Errorf(errUnreached, what, file, found[file], want)
				}
			}
		}
	}
	golden.Check(t, restingFound, strings.Join(lines, token.TextNewline))
}

// freshLike opens a session of its own with the files that the other one has now.
func freshLike(tb testing.TB, r *reaching, cfg analyzer.Config) *session.Session {
	tb.Helper()
	_, s := openAt(tb, resting, cfg)
	for _, path := range r.s.Files() {
		seen, err := r.s.Inspect(path)
		if err != nil {
			tb.Fatal(err)
		}
		if _, err := s.Set(path, seen.Src); err != nil {
			tb.Fatal(err)
		}
	}
	return s
}

func issuesAt(tb testing.TB, s *session.Session, path string) (count int) {
	tb.Helper()
	if err := s.Issues(path, func(_ string, issues []analyzer.Issue) { count = len(issues) }); err != nil {
		tb.Fatal(err)
	}
	return count
}

func TestAChainOfFilesIsReachedInOnePass(t *testing.T) {
	if reached, looked := session.AsksLookedAt(chainedFiles); reached != chainedFiles || looked > looksPerFile*chainedFiles {
		t.Errorf(errLooks, chainedFiles, reached, looked)
	}
}

func named(tb testing.TB, dir string, files, all []string) string {
	tb.Helper()
	if slices.Equal(files, all) {
		return everyFile
	}
	names := make([]string, len(files))
	for i, path := range files {
		names[i] = codextest.Rel(tb, dir, path)
	}
	return strings.Join(names, separator)
}

func TestCheckLeavesOutARemovedFile(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	if err := session.Check(t.Context(), s, noIssues, func(string, struct{}) {
		if _, err := s.Remove(at(t, reportFile)); err != nil {
			t.Error(err)
		}
	}); err != nil {
		t.Fatal(err)
	}
	if err := session.Check(t.Context(), s, noIssues, func(path string, _ struct{}) {
		if path == at(t, reportFile) {
			t.Errorf(errFound, path, true)
		}
	}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdates(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	report(t, s)
	var out strings.Builder
	for _, name := range []string{entityFile, addedFile} {
		fmt.Fprintf(&out, lineChanged, name, strings.Join(set(t, s, name).Classes, separator))
	}
	golden.Check(t, editedGolden, out.String()+report(t, s))

	out.Reset()
	for _, name := range []string{entityFile, entityFile, addedFile} {
		changed, err := s.Remove(at(t, name))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineChanged, name, strings.Join(changed.Classes, separator))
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

func usesOf(seen session.Inspection) (uses []analyzer.Use) {
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		uses = append(uses, seen.Uses(n.ID())...)
		return true
	})
	return uses
}

func TestAnInspectionTellsNothingOfUsesInAFileThatIsGone(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	asked, late := inspect(t, s, reportFile), inspect(t, s, reportFile)
	known := func(u analyzer.Use) bool { return u.Known() }
	if !slices.ContainsFunc(usesOf(asked), known) {
		t.Error(asked.Src)
	}
	if _, err := s.Remove(at(t, reportFile)); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(usesOf(asked), known) {
		t.Error(asked.Src)
	}
	if uses := usesOf(late); len(uses) == 0 || slices.ContainsFunc(uses, known) {
		t.Error(uses)
	}
	ast.Walk(late.Tree.Program(), func(n ast.Node) bool {
		if _, extent := late.Throws(n.ID()); extent != analyzer.ThrowsOpen {
			t.Error(extent)
		}
		if _, all := late.Origins(n.ID()); all {
			t.Error(n.Kind())
		}
		return true
	})
}

func TestASessionTellsMoreWithinReadWhileAnUpdateWaits(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	seen := inspect(t, s, reportFile)
	updated := make(chan error)
	s.Read(func(session.Declarations) {
		go func() {
			_, err := s.Set(at(t, entityFile), edited(t, entityFile))
			updated <- err
		}()
		for !s.Waits() {
			runtime.Gosched()
		}
		if len(usesOf(seen)) == 0 {
			t.Error(seen.Src)
		}
		if again := inspect(t, s, reportFile); len(usesOf(again)) == 0 || len(declaring(s)) == 0 {
			t.Error(again.Src)
		}
	})
	if err := <-updated; err != nil {
		t.Error(err)
	}
}

func declaring(s *session.Session) (paths []string) {
	s.Read(func(in session.Declarations) {
		for f := range in.Files() {
			paths = append(paths, f.Path())
		}
	})
	return paths
}

func TestDeclarationsListTheFilesThatAreThere(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	before, added := declaring(s), at(t, addedFile)
	set(t, s, addedFile)
	with := append(slices.Clone(before), added)
	slices.Sort(with[1:])
	if got := declaring(s); slices.Contains(before, added) || !slices.Equal(got, with) {
		t.Error(got)
	}
	if _, err := s.Remove(added); err != nil {
		t.Fatal(err)
	}
	if got := declaring(s); !slices.Equal(got, before) {
		t.Error(got)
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
	cfg.Load, cfg.Asked = nil, func(analyzer.Asked) {}
	_, asked := session.Open(located(t), cfg)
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
		{asked, session.ErrLoad, at(t, token.TextNone)},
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
				return func(*codex.Codebase) analyzer.Extensions { return analyzer.Extensions{} }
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
	added := session.Symbol{Kind: session.SymbolClass, Name: classAdded}
	declared, _ := s.Declaration(added)
	if src, err := s.Source(declared.Path); src != edited(t, addedFile) || err != nil {
		t.Errorf(errContext, src, err)
	}
	if _, err := s.Documentation(added); err != nil {
		t.Error(err)
	}
	inspect(t, s, invoiceFile)
	inspect(t, s, invoiceFile)
	set(t, s, entityFile)
	inspect(t, s, invoiceFile)
	if built != 2 {
		t.Errorf(errPluginRuns, built, 2)
	}
}

func TestInspectProving(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	for proves, inspect := range map[bool]func(string) (session.Inspection, error){false: s.Inspect, true: s.InspectProving} {
		seen, err := inspect(at(t, invoiceFile))
		if err != nil {
			t.Fatal(err)
		}
		if seen.Proves() != proves {
			t.Errorf(errProves, seen.Proves(), proves)
		}
		uses := 0
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			uses += len(seen.Uses(n.ID()))
			return true
		})
		if uses == 0 {
			t.Errorf(errFound, invoiceFile, false)
		}
	}
}

// TestPanicsLeaveTheSessionUsable has what is done with the files panic while they are analysed on all cores.
func TestPanicsLeaveTheSessionUsable(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(panicCores))
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	breaks := func() { panic(errDiffers) }
	for _, all := range []func() error{
		func() error {
			return session.InspectAll(t.Context(), s, func(path string, _ session.Inspection) string { return path }, func(string, string) { breaks() })
		},
		func() error {
			return session.InspectAll(t.Context(), s, func(path string, _ session.Inspection) string {
				breaks()
				return path
			}, func(string, string) {})
		},
		func() error { return session.Check(t.Context(), s, noIssues, func(string, struct{}) { breaks() }) },
		func() error {
			return session.Check(t.Context(), s, func(string, string, []analyzer.Issue) struct{} {
				breaks()
				return struct{}{}
			}, func(string, struct{}) {})
		},
	} {
		func() {
			defer func() {
				if p, carried := recover().(*session.Panic); !carried || p.Value != errDiffers || len(p.Stack) == 0 {
					t.Errorf(errPanicked, p)
				}
			}()
			t.Error(all())
		}()
		set(t, s, entityFile)
		inspect(t, s, invoiceFile)
	}
}

func noIssues(string, string, []analyzer.Issue) (none struct{}) { return none }

func whole(_ string, seen session.Inspection) session.Inspection { return seen }

func TestInspectAllGivesWhatInspectDoesInOrder(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	var paths []string
	if err := session.InspectAll(t.Context(), s, whole, func(path string, seen session.Inspection) {
		paths = append(paths, path)
		alone, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			if got, want := fmt.Sprint(seen.TypeOf(n.ID()), seen.Callees(n.ID())), fmt.Sprint(alone.TypeOf(n.ID()), alone.Callees(n.ID())); got != want {
				t.Errorf(errPosition, n.Span().Text(seen.Src), path, got, want)
			}
			return true
		})
	}); err != nil {
		t.Fatal(err)
	}
	if want := s.Files(); !slices.Equal(paths, want) {
		t.Errorf(errContext, paths, want)
	}
}

// bodied gives the functions and methods of a project that have a body.
func bodied(t *testing.T, s *session.Session) (members []codex.Member) {
	t.Helper()
	s.Read(func(in session.Declarations) {
		for _, path := range s.Files() {
			seen, err := s.Inspect(path)
			if err != nil {
				t.Fatal(err)
			}
			for class := range seen.Scan.Classes() {
				for m := range class.Members(codex.Unnoted{}) {
					if m.Kind() == symbols.Method && m.Flags()&symbols.Abstract == 0 {
						members = append(members, m)
					}
				}
			}
			members = slices.AppendSeq(members, seen.Scan.Functions())
		}
	})
	return members
}

func calleeOf(m codex.Member) analyzer.Callee {
	name := analyzer.Callee{Name: m.Name()}
	if class, _ := m.File().Around(m.Span().Start); class != (codex.ClassLike{}) {
		name.Class = class.Name()
	}
	return name
}

func TestThrows(t *testing.T) {
	_, s := openAt(t, throwsProject, analyzer.Configure(analyzer.DefaultLevel))
	var lines []string
	for _, m := range bodied(t, s) {
		classes, extent, err := s.Throws(t.Context(), m)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, fmt.Sprintf(effectsLine, calleeOf(m), strings.Join(append(classes, extent.String()), effectSeparator)))
	}
	golden.Check(t, throwsGolden, strings.Join(lines, token.TextNewline))
}

func TestEffects(t *testing.T) {
	_, s := openAt(t, effectsProject, analyzer.Configure(analyzer.DefaultLevel))
	var lines []string
	for _, m := range bodied(t, s) {
		var does []string
		effects, err := s.Effects(t.Context(), m)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range effects {
			seen, err := s.Inspect(e.Path)
			if err != nil {
				t.Fatal(err)
			}
			line, _ := ast.NewLines(seen.Src).Position(seen.Tree.Node(e.Node).Span().Start)
			used := analyzer.Callee{Class: e.Use.Class, Name: e.Use.Name}
			if e.Kind == session.EffectInclude {
				used.Name = filepath.Base(used.Name)
			}
			does = append(does, fmt.Sprintf(effectLine, e.Kind, used, line+1))
		}
		lines = append(lines, fmt.Sprintf(effectsLine, calleeOf(m), strings.Join(does, effectSeparator)))
	}
	golden.Check(t, effectsGolden, strings.Join(lines, token.TextNewline))
}

func referenceLines(t *testing.T, s *session.Session, asked []session.Symbol) []string {
	t.Helper()
	var lines []string
	for _, of := range asked {
		name := analyzer.Callee{Class: of.Class, Name: of.Name}
		lines = append(lines, fmt.Sprintf(symbolLine, of.Kind, name))
		found, err := s.References(t.Context(), session.SearchEvery, of)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range found {
			seen, err := s.Inspect(r.Path)
			if err != nil {
				t.Fatal(err)
			}
			line, col := ast.NewLines(seen.Src).Position(r.Span.Start)
			lines = append(lines, fmt.Sprintf(referenceLine, filepath.Base(r.Path), line+1, col+1, r.Kind, r.Span.Text(seen.Src)))
			if r.Value != 0 {
				lines[len(lines)-1] += valueMark + seen.Tree.Node(r.Value).Span().Text(seen.Src)
			} else if r.Writes {
				lines[len(lines)-1] += writtenMark
			}
		}
	}
	return lines
}

// begun gives the completions that a prefix leaves.
// nameOf gives what is written for a completion of code.
func nameOf(c session.Completion) string {
	if c.Word != session.NoWord {
		return c.Text
	}
	return c.Symbol.Name
}

func begun(all []session.Completion, prefix string) (left []string) {
	prefix = strings.ToLower(prefix)
	for _, c := range all {
		name := strings.ToLower(nameOf(c))
		if strings.HasPrefix(name, prefix) || strings.HasPrefix(name[strings.LastIndex(name, token.TextNamespaceSeparator)+1:], prefix) {
			left = append(left, fmt.Sprint(c.Symbol, c.Text, c.Type, c.Argument, c.Possibly))
		}
	}
	return left
}

// checkPrefixes completes the beginnings of what was found, in both cases.
func checkPrefixes(t *testing.T, s *session.Session, path string, offset uint32, all []session.Completion) {
	t.Helper()
	tried := map[string]bool{}
	for i := 0; i < len(all); i += 1 + len(all)/prefixesTried {
		name := nameOf(all[i])
		for _, prefix := range [...]string{strings.ToUpper(name[:(len(name)+1)/2]), lexer.LastSegment(name)[:1]} {
			if tried[prefix] {
				continue
			}
			tried[prefix] = true
			found, err := s.CompletionsAt(path, offset, prefix)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := begun(found, token.TextNone), begun(all, prefix); !slices.Equal(got, want) {
				t.Errorf(errPrefix, prefix, got, want)
			}
		}
	}
}

func TestCompletions(t *testing.T) {
	root, s := openAt(t, completionProject, analyzer.Configure(analyzer.DefaultLevel))
	path := filepath.Join(root.Dir, completionFile)
	cases, err := os.ReadFile(completionCases)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for code := range strings.Lines(string(cases)) {
		before, after, _ := strings.Cut(strings.TrimSpace(code), completionMark)
		if _, err := s.Set(path, completionHead+before+after); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, strings.TrimSpace(code))
		at := uint32(len(completionHead) + len(before))
		found, err := s.CompletionsAt(path, at, token.TextNone)
		if err != nil {
			t.Fatal(err)
		}
		checkPrefixes(t, s, path, at, found)
		builtin := map[session.SymbolKind]int{}
		for _, c := range found {
			if c.Word != session.NoWord {
				lines = append(lines, fmt.Sprintf(completionWord, c.Word, c.Text, c.Type, c.Possibly, c.Fits))
				continue
			}
			if at, _ := s.Declaration(c.Symbol); at.Builtin() {
				builtin[c.Symbol.Kind]++
				continue
			}
			lines = append(lines, fmt.Sprintf(completionLine, c.Symbol.Kind, analyzer.Callee{Class: c.Symbol.Class, Name: c.Symbol.Name}, c.Type, c.Argument, c.Possibly, c.Fits))
		}
		for kind, n := range builtin {
			if n > builtinsListed {
				builtin[kind] = builtinsListed
			}
		}
		lines = append(lines, fmt.Sprintf(completionBuiltins, builtin))
	}
	golden.Check(t, completionGolden, strings.Join(lines, token.TextNewline))
}

func TestGraph(t *testing.T) {
	root, s := openAt(t, graphProject, analyzer.Configure(analyzer.DefaultLevel))
	entries, err := os.ReadFile(graphEntries)
	if err != nil {
		t.Fatal(err)
	}
	g := s.Graph()
	var lines []string
	all := g.In(filepath.Join(root.Dir, graphFile))
	for name := range strings.Lines(string(entries)) {
		name = strings.TrimSpace(name)
		at := slices.IndexFunc(all, func(c session.Code) bool { return codeText(c) == name })
		if at < 0 {
			t.Fatal(name)
		}
		walk, err := g.From(t.Context(), all[at])
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, name)
		for i := range walk.Steps {
			var way []string
			for _, step := range walk.Way(i) {
				way = append(way, codeText(walk.Steps[step].Code))
			}
			lines = append(lines, fmt.Sprintf(graphWay, strings.Join(way, graphArrow)))
		}
		for _, o := range walk.Open {
			lines = append(lines, fmt.Sprintf(graphOpen, codeText(walk.Steps[o.By].Code), o.Use.Kind, o.Use.Name, o.Use.Why, strings.TrimPrefix(strings.TrimSuffix(o.Use.Class+token.TextDoubleColon+o.Use.Method, token.TextDoubleColon), token.TextDoubleColon)))
		}
		for _, c := range all {
			if _, reached := walk.Reached(c); reached {
				continue
			}
			line := fmt.Sprintf(graphUnreached, codeText(c))
			if end, may := walk.MayReach(c); may {
				line += fmt.Sprintf(graphMayReach, codeText(walk.Steps[walk.Open[end].By].Code))
			}
			lines = append(lines, line)
		}
	}
	golden.Check(t, graphGolden, fromRoot(strings.Join(lines, token.TextNewline), root, s))
}

// TestUsesAreFollowedBack asks for each piece of code what uses it, and compares it with what the
// graph gives the other way.
func TestUsesAreFollowedBack(t *testing.T) {
	root, s := openAt(t, graphProject, analyzer.Configure(analyzer.DefaultLevel))
	g := s.Graph()
	var all []session.Code
	for _, path := range s.Files() {
		all = append(all, g.In(path)...)
	}
	var lines []string
	reaches := map[[2]session.Code]bool{}
	for _, code := range all {
		found, err := g.To(t.Context(), session.Limit{ByName: true}, code)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, codeText(code))
		for _, step := range found.Steps {
			reaches[[2]session.Code{step.Code, code}] = true
		}
		for a := range found.Arrivals() {
			lines = append(lines, fmt.Sprintf(callerLine, found.Steps[a.From].Depth, codeText(found.Steps[a.From].Code), codeText(found.Steps[a.To].Code), a.By, a.Certainty))
		}
		for o := range found.Open() {
			if o.To == 0 {
				lines = append(lines, fmt.Sprintf(callerOpen, codeText(o.From), o.Use.Why))
			}
		}
	}
	golden.Check(t, callersGolden, fromRoot(strings.Join(lines, token.TextNewline), root, s))
	for _, code := range all {
		walk, err := g.From(t.Context(), code)
		if err != nil {
			t.Fatal(err)
		}
		for _, step := range walk.Steps {
			if by := walk.Steps[step.By]; step.Node != 0 && slices.Contains(all, step.Code) && !reaches[[2]session.Code{by.Code, step.Code}] {
				t.Errorf(errNotBack, codeText(by.Code), codeText(step.Code))
			}
		}
	}
}

func codeText(c session.Code) string {
	switch {
	case c.Symbol == (session.Symbol{}):
		return c.Path
	case c.Symbol.Class == token.TextNone:
		return c.Symbol.Name
	}
	return c.Symbol.Class + token.TextDoubleColon + c.Symbol.Name
}

// fromRoot writes the paths of a project as they are below its root, on any system.
func fromRoot(text string, root project.Root, s *session.Session) string {
	return strings.ReplaceAll(codextest.SlashPaths(text, s.Files()...), filepath.ToSlash(root.Dir), token.TextNone)
}

// A tool that changes a call finds its arguments by the reference.
func TestReferencedCall(t *testing.T) {
	_, s := openAt(t, graphProject, analyzer.Configure(analyzer.DefaultLevel))
	called := 0
	found, err := s.References(t.Context(), session.SearchEvery, session.Symbol{Kind: session.SymbolFunction, Name: graphCalled})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range found {
		if r.Kind != session.ReferenceNames {
			continue
		}
		seen, err := s.Inspect(r.Path)
		if err != nil {
			t.Fatal(err)
		}
		called++
		if n := seen.Tree.Node(r.Node); ast.ArgsOf(n).IsNil() {
			t.Errorf(errNoCall, graphCalled, n.Kind())
		}
	}
	if called == 0 {
		t.Error(graphCalled)
	}
}

func TestVariables(t *testing.T) {
	root, s := openAt(t, variablesProject, analyzer.Configure(analyzer.DefaultLevel))
	var asked []session.Symbol
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		for at := range seen.Src {
			if !lexer.IsLabel(seen.Src[at:at+1]) || at > 0 && lexer.IsLabelChar(seen.Src[at-1]) {
				continue
			}
			found, err := s.SymbolsAt(path, uint32(at))
			if err != nil {
				t.Fatal(err)
			}
			for _, of := range found {
				if !slices.Contains(asked, of) {
					asked = append(asked, of)
				}
			}
		}
	}
	golden.Check(t, variablesGolden, fromRoot(strings.Join(referenceLines(t, s, asked), token.TextNewline), root, s))
}

func TestParameterAt(t *testing.T) {
	_, s := openAt(t, flowsProject, analyzer.Configure(analyzer.DefaultLevel))
	var lines []string
	if err := session.InspectAll(t.Context(), s, whole, func(path string, seen session.Inspection) {
		if _, ok := seen.ParameterAt(0); ok {
			t.Errorf(errParameter, path, 0)
		}
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			param, ok := ast.As[ast.Param](n)
			if !ok {
				return true
			}
			found, ok := seen.ParameterAt(param.Var().Span().Start)
			if !ok || found.Node != param {
				t.Errorf(errParameter, path, n.Span().Start)
			}
			var member analyzer.Callee
			if found.Class != (codex.ClassLike{}) {
				member.Class, _, _ = strings.Cut(found.Class.Name(), path)
			}
			if found.Member != (codex.Member{}) {
				member.Name = found.Member.Name()
			}
			lines = append(lines, fmt.Sprintf(parameterLine, param.Var().Span().Text(seen.Src), found.At, found.Code.Kind(), member))
			return true
		})
	}); err != nil {
		t.Fatal(err)
	}
	golden.Check(t, parametersGolden, strings.Join(lines, token.TextNewline)+token.TextNewline)
}

// declaredSymbols gives all that a project declares but its variables.
func declaredSymbols(t *testing.T, s *session.Session) (asked []session.Symbol) {
	t.Helper()
	declared := map[session.Symbol]bool{}
	declares := func(path string, at ast.Span) {
		found, err := s.SymbolsAt(path, at.Start)
		if err != nil {
			t.Fatal(err)
		}
		for _, of := range found {
			if !declared[of] {
				declared[of], asked = true, append(asked, of)
			}
		}
	}
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		for class := range seen.Scan.Classes() {
			declares(path, class.NameSpan())
			for m := range class.Members(codex.Unnoted{}) {
				declares(path, m.NameSpan())
			}
		}
		for fn := range seen.Scan.Functions() {
			declares(path, fn.NameSpan())
		}
		for c := range seen.Scan.Constants() {
			declares(path, c.NameSpan())
		}
	}
	return asked
}

func TestReferences(t *testing.T) {
	_, s := openAt(t, referencesProject, analyzer.Configure(analyzer.DefaultLevel))
	asked := declaredSymbols(t, s)
	for _, of := range asked {
		if _, ok := s.Declaration(of); !ok {
			t.Errorf(errNotDeclared, of)
		}
	}
	golden.Check(t, referencesGolden, strings.Join(referenceLines(t, s, asked), token.TextNewline))
	for _, of := range asked {
		whole, err := s.References(t.Context(), session.SearchEvery, of)
		if err != nil {
			t.Fatal(err)
		}
		var parts []session.Reference
		for _, path := range s.Files() {
			found, err := s.ReferencesIn(path, of)
			if err != nil {
				t.Fatal(err)
			}
			parts = append(parts, found...)
		}
		if !slices.Equal(whole, parts) {
			t.Errorf(errReferencesIn, of, parts, whole)
		}
		named, err := s.References(t.Context(), session.SearchNaming, of)
		if err != nil {
			t.Fatal(err)
		}
		left := slices.DeleteFunc(whole, func(r session.Reference) bool { return slices.Contains(named, r) })
		if len(left)+len(named) != len(parts) || slices.ContainsFunc(left, func(r session.Reference) bool { return namesSymbol(t, s, r, of) }) {
			t.Errorf(errReferencesNaming, of, left)
		}
	}
}

// TestSearchingForManyIsSearchingForEach compares a search for all that a project declares with one for each of that, and
// with one that takes something from each file.
func TestSearchingForManyIsSearchingForEach(t *testing.T) {
	for _, dir := range []string{referencesProject, answeringRoot} {
		var analyses countingtest.Analyses
		s, err := session.Open(locatedAt(t, dir), analyzer.Configure(analyzer.DefaultLevel), append(all.Plugins(), analyses.Plugin())...)
		if err != nil {
			t.Fatal(err)
		}
		asked := declaredSymbols(t, s)
		named := slices.DeleteFunc(slices.Clone(asked), func(of session.Symbol) bool { return of.Class != token.TextNone || of.Kind == session.SymbolVariable })
		for _, in := range []session.Search{session.SearchNaming, session.SearchEvery} {
			analyses.Taken()
			if _, err := s.ReferencesEach(t.Context(), in, named...); err != nil {
				t.Fatal(err)
			}
			analyses.AtMost(t, 1)
			each, err := s.ReferencesEach(t.Context(), in, asked...)
			if err != nil {
				t.Fatal(err)
			}
			for i, of := range asked {
				alone, err := s.References(t.Context(), in, of)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(each[i], alone) {
					t.Errorf(errReferencesIn, of, each[i], alone)
				}
			}
			together, err := s.References(t.Context(), in, asked...)
			if err != nil {
				t.Fatal(err)
			}
			var taken []session.Reference
			if err := session.InspectReferences(t.Context(), s, in, asked, func(path string, seen session.Inspection, found []session.Reference) []session.Reference {
				if seen.Scan.Path() != path || len(found) == 0 {
					t.Errorf(errFound, path, len(found) > 0)
				}
				return found
			}, func(_ string, found []session.Reference) { taken = append(taken, found...) }); err != nil {
				t.Fatal(err)
			}
			if len(taken) == 0 || !slices.Equal(taken, together) {
				t.Errorf(errReferencesIn, dir, taken, together)
			}
		}
	}
}

// namesSymbol tells of a reference that a search by the name of the symbol has to find.
func namesSymbol(t *testing.T, s *session.Session, r session.Reference, of session.Symbol) bool {
	t.Helper()
	src, err := s.Source(r.Path)
	if err != nil {
		t.Fatal(err)
	}
	return r.Kind == session.ReferenceDeclares || r.Kind == session.ReferenceNames || of.Kind == session.SymbolClass || of.Kind == session.SymbolConstant ||
		token.ContainsFold(src, lexer.LastSegment(of.Name))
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
		return func(*codex.Codebase) analyzer.Extensions { return analyzer.Extensions{} }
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
				usesOf(seen)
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
