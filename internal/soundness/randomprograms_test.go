package soundness

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	seedFlag      = "seed"
	seedUsage     = "generate other programs than those of the fixed seed"
	programsFlag  = "programs"
	programsUsage = "how many files of generated programs to run in each profile"

	fixedSeed      = 1
	fixedPrograms  = 250
	programsAtOnce = 100
	inspectLimit   = 20 * time.Second

	profileAssumed = "assumed"
	profileFull    = "full"

	generatedName = "%04d"
	analyzerFrame = `/analyzer/(\w+\.go:\d+)|/types/(\w+\.go:\d+)`

	knownFaults      = "generated/known.txt"
	knownFaultFields = 3

	errGone      = "%s lists a fault of program %d that is not there: %s"
	errFound     = "seed %d, program %d: %s\n%s"
	msgRefused   = "PHP refuses it: %s"
	msgCrash     = "the analyzer panics: %v at %s"
	msgSlow      = "the analyzer takes longer than %v"
	msgOutside   = "%d:%d `%s` is %s as %s, but holds %s"
	msgCondition = "%d:%d %s, but `%s` holds %s"
	msgMissed    = "nothing is reported on line %d, where PHP says: %s"
	logGenerated = "%d functions, %d expressions, %d values: %d programs with faults"
	usualRules   = "usual"
	logFound     = "%s %d %q"
	proofRules   = "proof"
)

var (
	seed     = flag.Uint64(seedFlag, fixedSeed, seedUsage)
	programs = flag.Int(programsFlag, fixedPrograms, programsUsage)

	frame = regexp.MustCompile(analyzerFrame)
)

// occupiedElement is what PHP says when it appends to an array that has the largest integer as
// key. docs/analyzer.md says that no array is taken to get there where that is not known.
const occupiedElement = "next element is already occupied"

type faultKind uint8

const (
	crashFault faultKind = iota
	slowFault
	typeFault
	conditionFault
	missedFault
	refusedFault
)

// found is a fault of the analyzer in a generated program. Site tells it from others of
// its kind that a smaller program may have instead.
type found struct {
	kind    faultKind
	site    string
	message string
}

func (f found) like(other found) bool { return f.kind == other.kind && f.site == other.site }

// known has the faults that the programs of the fixed seed are known to have, and whether
// each was found.
type known map[string]map[int]map[string]bool

func readKnown(t *testing.T) known {
	t.Helper()
	out := known{}
	if *seed != fixedSeed {
		return out
	}
	for _, c := range casefile.Fixed(t, knownFaults, knownFaultFields) {
		number := casefile.Int(t, c[1])
		if number >= *programs {
			continue
		}
		if out[c[0]] == nil {
			out[c[0]] = map[int]map[string]bool{}
		}
		if out[c[0]][number] == nil {
			out[c[0]][number] = map[string]bool{}
		}
		out[c[0]][number][c[2]] = false
	}
	return out
}

// unknown leaves out the faults of a program that are listed.
func (k known) unknown(profile string, number int, faults []found) []found {
	listed := k[profile][number]
	return slices.DeleteFunc(faults, func(f found) bool {
		_, ok := listed[f.message]
		if ok {
			listed[f.message] = true
		}
		return ok
	})
}

// checkGone fails for the faults of a profile that are listed and were not found.
func (k known) checkGone(t *testing.T, profile string) {
	t.Helper()
	for number, faults := range k[profile] {
		for message, met := range faults {
			if !met {
				t.Errorf(errGone, knownFaults, number, message)
			}
		}
	}
}

type profile struct {
	name    string
	context []string
}

var profiles = [...]profile{{name: profileAssumed}, {name: profileFull, context: []string{conditionFull}}}

// checked counts what a run looked at.
type checked struct{ functions, expressions, values int }

func TestGeneratedPrograms(t *testing.T) {
	php, g, listed := phpref.ImagePHP(t), readGrammar(t), readKnown(t)
	for _, kind := range profiles {
		t.Run(kind.name, func(t *testing.T) { kind.search(t, php, g, listed) })
	}
}

func (k profile) search(t *testing.T, php phpref.PHP, g grammar, listed known) {
	var seen checked
	check := func(programs []*tree) [][]found { return k.check(t, php, programs, &seen) }
	made := make([]*tree, *programs)
	for i := range made {
		made[i] = g.program(*seed, uint64(i), k.context...)
	}
	var reductions []*reduction
	first := 0
	numbers := map[*reduction]int{}
	for some := range slices.Chunk(made, programsAtOnce) {
		for i, faults := range check(some) {
			if faults = listed.unknown(k.name, first+i, faults); len(faults) > 0 {
				r := &reduction{program: some[i], fault: faults[0], done: faults[0].kind == slowFault}
				reductions, numbers[r] = append(reductions, r), first+i
				for _, f := range faults {
					t.Logf(logFound, k.name, first+i, f.message)
				}
			}
		}
		first += len(some)
	}
	listed.checkGone(t, k.name)
	t.Logf(logGenerated, seen.functions, seen.expressions, seen.values, len(reductions))
	g.reduce(check, reductions)
	for _, r := range reductions {
		t.Errorf(errFound, *seed, numbers[r], r.fault.message, r.program.text(token.TextNone))
	}
}

// check analyses programs and runs them, and gives the faults of each.
func (k profile) check(t *testing.T, php phpref.PHP, programs []*tree, seen *checked) [][]found {
	t.Helper()
	dir := t.TempDir()
	faults := make([][]found, len(programs))
	number := map[string]int{}
	usual, proven := map[string]analyzer.Result{}, map[string]analyzer.Result{}
	for i, made := range programs {
		seen.functions += len(withinOf(made, functionSymbol))
		name := fmt.Sprintf(generatedName, i)
		number[name+token.TextSourceExtension] = i
		path := filepath.Join(dir, name+token.TextSourceExtension)
		in := inspection{path: path, src: made.text(name)}
		if fault, failed := in.run(t, php.Version); failed {
			faults[i] = append(faults[i], fault)
			continue
		}
		if err := os.WriteFile(path, []byte(in.src), fileMode); err != nil {
			t.Fatal(err)
		}
		usual[path], proven[path] = in.usual, in.proven
	}
	if len(usual) == 0 {
		return faults
	}
	cb, files := codextest.LoadAt(t, dir, php.Version)
	p := &program{t: t, project: k.name, php: php, disabled: disabledSetting(t), files: files}
	for _, f := range files {
		p.results, p.proven = append(p.results, usual[f.Path]), append(p.proven, proven[f.Path])
	}
	p.declaredBy(cb).m.assumes = true
	p.write()
	p.run()
	for i, f := range files {
		at := number[codextest.Base(f)]
		faults[at] = append(faults[at], p.faultsIn(i, seen)...)
	}
	return faults
}

// inspection analyses a program on its own, so that one that ends the analyzer or keeps
// it busy costs no other program.
type inspection struct {
	path   string
	src    string
	usual  analyzer.Result
	proven analyzer.Result
}

func (in *inspection) run(t *testing.T, version token.Version) (fault found, failed bool) {
	t.Helper()
	b := codextest.NewBuilder(t, nil, version)
	f := b.Add(in.path, in.src)
	ended := make(chan found, 1)
	go func() {
		defer func() {
			if said := recover(); said != nil {
				site := frame.FindString(string(debug.Stack()))
				ended <- found{kind: crashFault, site: site, message: fmt.Sprintf(msgCrash, said, site)}
			}
			close(ended)
		}()
		usual, proving := configurations()
		in.usual, in.proven = inspectAlone(t, b.Codebase, f, usual), inspectAlone(t, b.Codebase, f, proving)
	}()
	select {
	case fault, failed = <-ended:
		return fault, failed
	case <-time.After(inspectLimit):
		return found{kind: slowFault, message: fmt.Sprintf(msgSlow, inspectLimit)}, true
	}
}

func inspectAlone(t *testing.T, cb *codex.Codebase, f codextest.File, cfg analyzer.Config) analyzer.Result {
	t.Helper()
	cfg.Load = codextest.Loader(t, []codextest.File{f})
	return analyzer.New(cb, cfg).Inspect(f.Input(), types.NewArena())
}

func (p *program) faultsIn(file int, seen *checked) []found {
	f := p.files[file]
	name := codextest.Base(f)
	if complaint := p.refused.complaints[name]; complaint != token.TextNone {
		return []found{{kind: refusedFault, message: fmt.Sprintf(msgRefused, complaint)}}
	}
	values, lines := p.seen(name, p.read(name+seenSuffix)), ast.NewLines(f.Src)
	identities := comparedByMatch(f.Tree)
	var out []found
	for _, id := range slices.Sorted(maps.Keys(values)) {
		seen.expressions++
		seen.values += len(values[id])
		for _, rules := range [...]struct {
			name   string
			result analyzer.Result
		}{{proofRules, p.proven[file]}, {usualRules, p.results[file]}} {
			at := f.Tree.Node(id).Span()
			line, column := lines.Position(at.Start)
			if typ := rules.result.TypeOf(id); p.outside(typ, values[id]) >= 0 {
				out = append(out, found{kind: typeFault, site: rules.name, message: fmt.Sprintf(msgOutside, line+1, column+1, at.Text(f.Src), typ, rules.name, values[id][p.outside(typ, values[id])])})
			}
			for _, i := range rules.result.Issues() {
				if held, wrong := deniedBy(i, f.Tree.Node(id), values[id]); wrong && !identities[id] {
					out = append(out, found{kind: conditionFault, site: rules.name, message: fmt.Sprintf(msgCondition, line+1, column+1, i.Message(), at.Text(f.Src), held)})
				}
			}
		}
	}
	for _, at := range p.unreported(file) {
		if p.m.assumes && strings.Contains(at.message, occupiedElement) {
			continue
		}
		out = append(out, found{kind: missedFault, site: at.message, message: fmt.Sprintf(msgMissed, at.line, at.message)})
	}
	return out
}

// comparedByMatch gives the conditions of match, which are reported for what they are the
// same as and not for what they hold.
func comparedByMatch(tree *ast.File) map[ast.NodeID]bool {
	out := map[ast.NodeID]bool{}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if arm, ok := ast.As[ast.MatchArm](n); ok {
			for _, cond := range arm.Conds().All() {
				out[cond.ID()] = true
			}
		}
		return true
	})
	return out
}

// deniedBy gives a value of an expression that a report says it is never as true, or as
// false, as. The report on a ternary is on its condition instead.
func deniedBy(i analyzer.Issue, n ast.Node, seen []value) (value, bool) {
	if i.Span != n.Span() || i.Code != analyzer.RedundantCondition && i.Code != analyzer.ImpossibleCondition || n.Kind() == ast.KindTernary {
		return value{}, false
	}
	at := slices.IndexFunc(seen, func(v value) bool { return v.truthy() == (i.Code == analyzer.ImpossibleCondition) })
	if at < 0 {
		return value{}, false
	}
	return seen[at], true
}
