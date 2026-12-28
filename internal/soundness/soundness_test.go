// Package soundness runs analysed PHP and checks that every value an
// expression takes lies in the type the analyzer inferred for it.
//
// TestGeneratedPrograms does so with programs put together at random from
// testdata/generated/grammar.txt, the same ones each time. Others come from
// another seed, in the image of docker/Dockerfile:
//
//	go test ./internal/soundness -run TestGeneratedPrograms -seed 7 -programs 250
//
// The faults that the fixed programs are known to have are listed in
// testdata/generated/known.txt. The test fails for any other one, and for one that is
// listed and gone. A change of the grammar changes the programs and so the list.
//
// A program with a fault is made smaller until every part that is left is
// needed for it, and is printed with the fault. One that keeps the analyzer busy
// for too long is printed whole, since each attempt would take as long. It belongs in the fixtures of
// the analyzer, so that it is run without its seed as well.
package soundness

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	projectsDir   = "../../analyzer/testdata"
	unsoundGolden = "testdata/unsound.txt"
	missedGolden  = "testdata/missed.txt"
	driverPath    = "testdata/driver.php"
	iniPath       = "testdata/php.ini"
	skippedPath   = "testdata/skippedbuiltins.txt"

	projectChecks     = "checks"
	projectFeatures   = "features"
	projectImplicit   = "implicit"
	projectInspect    = "inspect"
	projectUndeclared = "undeclared"
	projectGroups     = "undeclaredgroups"

	unusedPrefix   = "unused"
	missingPrefix  = "missing"
	unreadPrefix   = "unread"
	internalPrefix = "internal-"

	classMapName = "classes.php"
	driverName   = "driver.php"
	workSuffix   = ".work"
	workMode     = 0o700
	callsSuffix  = ".calls"
	loadsSuffix  = ".loads"
	seenSuffix   = ".out"

	mapOpen      = "<?php return [\n"
	mapClose     = "];"
	mapEntry     = "%s => %s,\n"
	listEntry    = "%s,\n"
	callEntry    = "function () { %s },\n"
	callStart    = "\nfunction () {"
	callMark     = "call"
	faultMark    = "fault"
	stopMark     = "stop"
	staticMethod = "return (static function () { %s })->bindTo(null, \\%s::class)();"
	objectMethod = "$o = %s; return (function () { %s })->bindTo($o, \\%s::class)();"
	thisMethod   = "$this->"

	callsPerFunction = 40
	callsPerMethod   = 20
	restartLimit     = 200
	runTimeout       = 20 * time.Second
	bootTimeout      = 3 * time.Minute
	processes        = 4
	fileMode         = 0o600

	iniFlag        = "-c"
	settingFlag    = "-d"
	openBasedir    = "open_basedir="
	temporaryDir   = "sys_temp_dir="
	disabled       = "disable_functions="
	homeVariable   = "HOME="
	pathVariable   = "PATH"
	assignOperator = "="
	listSeparator  = ","

	positionSeparator = ":"
	fieldJoin         = " "
	listOpen          = "["
	argumentsOpen     = "("

	unsoundLine  = "%s/%s:%d:%d %s => %s%s\n"
	silentProof  = ", and the proof rules report nothing in that function"
	unloadedLine = "%s/%s cannot be loaded\n"
	unmendedLine = "%s/%s cannot be loaded, nor can the rest of it without what PHP refuses\n"
	logUnloaded  = "%s/%s cannot be loaded: %s"
	logUnmended  = "%s/%s cannot be loaded without the parts PHP refuses either: %s"
	logUnsound   = "%s:%d %s => %s, but is %s"
	logChecked   = "%s: %d values checked"
	errNoValues  = "%s: no value was checked"
	unbooted     = 3
	errBoot      = "booting %s: %s"
	errTimeout   = "%s/%s did not load within %v"
	errRestarts  = "%s/%s ended PHP %d times, which leaves the calls from %d on of %d unmade"
	errRun       = "running %s: %v"
	errSeen      = "%s: value of node %s: %v"
)

var (
	projects     = [...]string{projectChecks, projectFeatures, projectImplicit, projectInspect, projectUndeclared, projectGroups}
	ignoredCodes = [...]string{unusedPrefix, missingPrefix, unreadPrefix, internalPrefix}
)

type program struct {
	t       *testing.T
	project string
	php     phpref.PHP
	dir     string
	// booted is the framework the files run in, if any.
	booted   framework
	disabled string
	cb       session.Declarations
	files    []codextest.File
	results  []analyzer.Result
	proven   []analyzer.Result
	m        *membership
	g        *sampler
	refused  refused
}

func TestTypesHoldAtRunTime(t *testing.T) {
	php := phpref.ImagePHP(t)
	var unsound, missed strings.Builder
	for _, project := range projects {
		p := load(t, php, project)
		unsound.WriteString(p.unsound())
		missed.WriteString(p.missed())
	}
	golden.Check(t, unsoundGolden, unsound.String())
	golden.Check(t, missedGolden, missed.String())
}

func (p *program) unsound() string {
	p.write()
	p.run()
	p.checkThrows()
	return p.report()
}

// unsoundOnce gives the first finding of each function or method called.
func (p *program) unsoundOnce() string {
	var out strings.Builder
	reported := map[string]bool{}
	for line := range strings.Lines(p.unsound()) {
		position, expr, _ := strings.Cut(line, fieldJoin)
		file, _, _ := strings.Cut(position, positionSeparator)
		callee, _, _ := strings.Cut(strings.TrimPrefix(expr, listOpen), argumentsOpen)
		if called := file + callee; !reported[called] {
			reported[called] = true
			out.WriteString(line)
		}
	}
	return out.String()
}

func load(t *testing.T, php phpref.PHP, project string) *program {
	t.Helper()
	cb, files := codextest.LoadAt(t, filepath.Join(projectsDir, project), php.Version)
	return newProgram(t, php, project, cb, files)
}

func newProgram(t *testing.T, php phpref.PHP, project string, cb *codex.Codebase, files []codextest.File) *program {
	t.Helper()
	usual, proving := configurations()
	usual.Load, proving.Load = codextest.Loader(t, files), codextest.Loader(t, files)
	a, prover := analyzer.New(cb, usual), analyzer.New(cb, proving)
	p := &program{t: t, project: project, php: php, disabled: disabledSetting(t), files: files}
	for _, f := range files {
		p.results = append(p.results, a.Inspect(f.Input(), types.NewArena()))
		p.proven = append(p.proven, prover.Inspect(f.Input(), types.NewArena()))
	}
	return p.declaredBy(cb)
}

// configurations are the strictest usual one and that with the proof rules, which also
// report what a fixture asks to ignore.
func configurations() (usual, proving analyzer.Config) {
	usual = analyzer.Configure(analyzer.MaxLevel)
	usual.Features = analyzer.BleedingEdge | analyzer.FeatureInferUndeclared
	proving = usual
	proving.EnableProofRules()
	proving.Features |= analyzer.FeatureInferUndeclared
	proving.Pragmas = 0
	return usual, proving
}

func (p *program) declaredBy(cb session.Declarations) *program {
	p.dir, p.cb, p.m = p.t.TempDir(), cb, &membership{t: p.t, cb: cb}
	p.g = newSampler(p.t, cb, p.m)
	for _, f := range p.files {
		p.g.classes = slices.AppendSeq(p.g.classes, f.Scan.Classes())
	}
	return p
}

func newSampler(t *testing.T, cb session.Declarations, m *membership) *sampler {
	t.Helper()
	return &sampler{cb: cb, arena: types.NewArena(), m: m, pool: readSamples(t)}
}

func (p *program) save(name, text string) {
	if err := os.WriteFile(filepath.Join(p.dir, name), []byte(text), fileMode); err != nil {
		p.t.Fatal(err)
	}
}

func (p *program) copy(name, from string) {
	text, err := os.ReadFile(from)
	if err != nil {
		p.t.Fatal(err)
	}
	p.save(name, string(text))
}

func (p *program) write() {
	p.copy(driverName, driverPath)
	var classes strings.Builder
	classes.WriteString(mapOpen)
	for i, f := range p.files {
		for c := range f.Scan.Classes() {
			fmt.Fprintf(&classes, mapEntry, quote(strings.ToLower(c.Name())), quote(codextest.Base(f)))
		}
		p.save(codextest.Base(f), instrument(f.Tree.Program().Node(), f.Src, p.results[i]))
		p.save(codextest.Base(f)+callsSuffix, p.g.calls(f))
		p.save(codextest.Base(f)+loadsSuffix, p.loads(i))
	}
	classes.WriteString(mapClose)
	p.save(classMapName, classes.String())
}

func (p *program) loads(i int) string {
	declaring := map[string]string{}
	for _, f := range p.files {
		declaring[p.absolute(f.Path)] = codextest.Base(f)
	}
	var b strings.Builder
	b.WriteString(mapOpen)
	f, loaded := p.files[i], map[string]bool{}
	for id := range f.Tree.NumNodes() {
		for _, c := range p.results[i].Callees(ast.NodeID(id)) {
			fn, ok := p.cb.Function(c.Name)
			if c.Class != token.TextNone || !ok {
				continue
			}
			name, ours := declaring[fn.File().Path()]
			if ours && name != codextest.Base(f) && !loaded[name] {
				loaded[name] = true
				fmt.Fprintf(&b, listEntry, quote(name))
			}
		}
	}
	b.WriteString(mapClose)
	return b.String()
}

func (p *program) absolute(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		p.t.Fatal(err)
	}
	return abs
}

func (g *sampler) calls(f codextest.File) string {
	var b strings.Builder
	b.WriteString(mapOpen)
	for fn := range f.Scan.Functions() {
		g.reseed(fn.Name())
		left := make([][]string, fn.NumParams())
		for range callsPerFunction {
			args, ok := g.functionArguments(fn, left)
			if !ok {
				break
			}
			fmt.Fprintf(&b, callEntry, call(token.TextNamespaceSeparator+fn.Name(), args))
			if len(args) == 0 {
				break
			}
		}
	}
	for c := range f.Scan.Classes() {
		k, ok := g.cb.Class(c.Name())
		if !ok || c.Kind() != symbols.Class && c.Kind() != symbols.Enum || isAnonymous(c) {
			continue
		}
		g.reseed(c.Name())
		for l := range k.Members() {
			g.methodCalls(&b, c.Name(), l)
		}
	}
	b.WriteString(mapClose)
	return b.String()
}

func (g *sampler) functionArguments(fn codex.Member, left [][]string) ([]string, bool) {
	args, i := make([]string, len(left)), 0
	for p := range fn.Params() {
		if len(left[i]) == 0 {
			left[i] = g.samples(g.cb.Expand(g.arena, g.arena.Import(p.Type())), 0)
		}
		if len(left[i]) == 0 {
			return nil, false
		}
		args[i], left[i] = left[i][0], left[i][1:]
		i++
	}
	return args, true
}

func (g *sampler) methodCalls(b *strings.Builder, class string, l codex.Lookup) {
	m := l.Member()
	if m.Kind() != symbols.Method || !g.declares(l.Declaring().Name()) || l.Name() == token.TextConstructor || l.Name() == token.TextDestructor || m.Flags()&symbols.Abstract != 0 || calledFromItsClassOnly(l) {
		return
	}
	for range callsPerMethod {
		args, ok := g.arguments(l, 0)
		if !ok {
			return
		}
		body := fmt.Sprintf(staticMethod, call(token.TextNamespaceSeparator+class+token.TextDoubleColon+l.Name(), args), class)
		if m.Flags()&symbols.Static == 0 {
			objects := g.projectObjects(class, 0)
			if len(objects) == 0 {
				return
			}
			body = fmt.Sprintf(objectMethod, g.one(objects), call(thisMethod+l.Name(), args), class)
		}
		fmt.Fprintf(b, callEntry, body)
	}
}

// calledFromItsClassOnly tells whether what a parameter takes is known from the
// calls in the class, so that a call from elsewhere is not one that can happen.
func calledFromItsClassOnly(l codex.Lookup) bool {
	return l.Visibility() == symbols.Private && slices.ContainsFunc(slices.Collect(l.Member().Params()), func(p codex.Param) bool { return p.Type().IsNil() })
}

func (g *sampler) declares(class string) bool {
	return slices.ContainsFunc(g.classes, func(c codex.ClassLike) bool { return strings.EqualFold(c.Name(), class) })
}

func (p *program) run() {
	ini, err := filepath.Abs(iniPath)
	if err != nil {
		p.t.Fatal(err)
	}
	p.refused.complaints = map[string]string{}
	p.eachFile(func(_ int, name string) {
		if err := os.Mkdir(filepath.Join(p.dir, name+workSuffix), workMode); err != nil {
			p.t.Error(err)
			return
		}
		p.refused.add(name, p.makeCalls(ini, name))
	})
	p.eachFile(func(i int, name string) {
		if complaint := p.refused.complaints[name]; complaint != token.TextNone {
			p.t.Logf(logUnloaded, p.project, name, complaint)
			if left := p.runRest(ini, i, complaint); left != token.TextNone {
				p.t.Logf(logUnmended, p.project, name, left)
			}
		}
	})
}

func (p *program) eachFile(run func(i int, name string)) {
	var running sync.WaitGroup
	free := make(chan struct{}, processes)
	for i, f := range p.files {
		running.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			run(i, codextest.Base(f))
		})
	}
	running.Wait()
}

// makeCalls makes the calls of a file, going on after one that ends PHP, and gives
// what PHP says when it does not compile the file.
func (p *program) makeCalls(ini, name string) (complaint string) {
	total := strings.Count(p.read(name+callsSuffix), callStart)
	first := 0
	for range restartLimit {
		if complaint = p.start(ini, name, first); complaint != token.TextNone {
			return complaint
		}
		last := lastCall(p.read(name + seenSuffix))
		if last < 0 || last >= total {
			return token.TextNone
		}
		first = last + 1
	}
	p.t.Errorf(errRestarts, p.project, name, restartLimit, first, total)
	return token.TextNone
}

// start runs a file from a call on, and gives what PHP says when it does not
// compile the file.
func (p *program) start(ini, name string, first int) (complaint string) {
	work := filepath.Join(p.dir, name+workSuffix)
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout())
	defer cancel()
	args := append(slices.Clone(p.php.Command[1:]), iniFlag, ini, settingFlag, p.disabled, settingFlag, openBasedir+strings.Join(append([]string{p.dir}, p.booted.directories()...), string(os.PathListSeparator)), settingFlag, temporaryDir+work, filepath.Join(p.dir, driverName), p.dir, name, strconv.Itoa(first))
	args = append(args, p.booted.directories()...)
	cmd := exec.CommandContext(ctx, p.php.Command[0], args...)
	cmd.Dir = work
	cmd.Env = []string{homeVariable + work, pathVariable + assignOperator + os.Getenv(pathVariable)}
	var exit *exec.ExitError
	var said strings.Builder
	cmd.Stderr = &said
	switch err := cmd.Run(); {
	case err == nil:
	case !errors.As(err, &exit):
		p.t.Errorf(errRun, name, err)
	case exit.ExitCode() == unbooted:
		p.t.Errorf(errBoot, p.project, said.String())
		return token.TextNone
	}
	switch {
	case lastCall(p.read(name+seenSuffix)) >= 0:
	case ctx.Err() != nil:
		p.t.Errorf(errTimeout, p.project, name, p.timeout())
	default:
		return said.String()
	}
	return token.TextNone
}

func (p *program) timeout() time.Duration {
	if len(p.booted.directories()) > 0 {
		return bootTimeout
	}
	return runTimeout
}

func disabledSetting(t *testing.T) string {
	t.Helper()
	return disabled + strings.Join(words(t, skippedPath), listSeparator)
}

func words(t *testing.T, path string) []string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(text))
}

func (p *program) read(name string) string {
	text, err := os.ReadFile(filepath.Join(p.dir, name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		p.t.Error(err)
	}
	return string(text)
}

func lastCall(seen string) int {
	last := -1
	for line := range strings.Lines(seen) {
		if n, ok := strings.CutPrefix(line, callMark+fieldEnd); ok {
			last, _ = strconv.Atoi(strings.TrimSuffix(n, token.TextNewline))
		}
	}
	return last
}

func (p *program) report() string {
	var out strings.Builder
	checked := 0
	for i, f := range p.files {
		name := codextest.Base(f)
		text := p.read(name + seenSuffix)
		if lastCall(text) < 0 {
			fmt.Fprintf(&out, unmendedLine, p.project, name)
			continue
		}
		if p.refused.complaints[name] != token.TextNone {
			fmt.Fprintf(&out, unloadedLine, p.project, name)
		}
		seen := p.seen(name, text)
		broken := brokenProperties(f, p.results[i])
		lines, flagged, proven := ast.NewLines(f.Src), reportedBodies(f, p.results[i]), reportedBodies(f, p.proven[i])
		for _, id := range slices.Sorted(maps.Keys(seen)) {
			checked += len(seen[id])
			at := f.Tree.Node(id).Span()
			if covered(flagged, at) || slices.ContainsFunc(broken, func(name string) bool { return strings.Contains(at.Text(f.Src), name) }) {
				continue
			}
			typ := p.results[i].TypeOf(id)
			outside := p.outside(typ, seen[id])
			if outside < 0 || p.outside(p.proven[i].TypeOf(id), seen[id]) < 0 {
				continue
			}
			line, column := lines.Position(at.Start)
			p.t.Logf(logUnsound, name, line+1, at.Text(f.Src), typ, seen[id][outside])
			proof := token.TextNone
			if !covered(proven, at) {
				proof = silentProof
			}
			fmt.Fprintf(&out, unsoundLine, p.project, name, line+1, column+1, at.Text(f.Src), typ, proof)
		}
	}
	if checked == 0 {
		p.t.Errorf(errNoValues, p.project)
	}
	p.t.Logf(logChecked, p.project, checked)
	return out.String()
}

func (p *program) seen(name, text string) map[ast.NodeID][]value {
	out := map[ast.NodeID][]value{}
	lines := bufio.NewScanner(strings.NewReader(text))
	lines.Buffer(nil, len(text)+1)
	for lines.Scan() {
		node, encoded, _ := strings.Cut(lines.Text(), fieldEnd)
		if node == callMark || node == faultMark || node == stopMark {
			continue
		}
		id, err := strconv.Atoi(node)
		if err != nil {
			p.t.Fatalf(errSeen, name, node, err)
		}
		v, err := decode(encoded)
		if err != nil {
			p.t.Fatalf(errSeen, name, node, err)
		}
		out[ast.NodeID(id)] = append(out[ast.NodeID(id)], v)
	}
	return out
}

// brokenProperties are the static properties that a report says get a value they
// do not take: such a value stays for the calls that follow.
func brokenProperties(f codextest.File, r analyzer.Result) []string {
	var out []string
	ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
		if n.Kind() == ast.KindStaticPropertyFetch && slices.ContainsFunc(r.Issues(), func(i analyzer.Issue) bool {
			return i.Code == analyzer.InvalidPropertyAssignmentValue && covers(i.Span, n.Span())
		}) {
			out = append(out, n.Span().Text(f.Src))
		}
		return true
	})
	return out
}

// outside is the index of the first value that the type does not hold.
func (p *program) outside(typ types.Type, seen []value) int {
	expanded := p.cb.Expand(p.g.arena, p.g.arena.Import(typ))
	return slices.IndexFunc(seen, func(v value) bool { return !p.m.holds(expanded, v) })
}

func reportedBodies(f codextest.File, r analyzer.Result) []ast.Span {
	var out []ast.Span
	ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
		if n.Kind() == ast.KindFunctionDecl || n.Kind() == ast.KindMethod {
			body := n.Span()
			if slices.ContainsFunc(r.Issues(), func(i analyzer.Issue) bool { return covers(body, i.Span) && !ignored(i.Code) }) {
				out = append(out, body)
			}
		}
		return true
	})
	return out
}

func ignored(c analyzer.Code) bool {
	return slices.ContainsFunc(ignoredCodes[:], func(prefix string) bool { return strings.HasPrefix(c.String(), prefix) })
}

func covers(outer, inner ast.Span) bool { return outer.Start <= inner.Start && inner.End <= outer.End }

func covered(spans []ast.Span, s ast.Span) bool {
	return slices.ContainsFunc(spans, func(o ast.Span) bool { return covers(o, s) })
}
