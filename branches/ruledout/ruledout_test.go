package ruledout_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/branches/ruledout"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir     = "testdata/project"
	branchCases    = "branches.cases"
	matchCases     = "matches.cases"
	declaration    = "function %s("
	undecided      = "- -"
	errFound       = "%q is not in %s"
	errDecided     = "%s: %s, want %s"
	space          = " "
	notRuledOut    = "-"
	loopsDir       = "testdata/loops"
	loopsFile      = "app/Loops/Builder.php"
	loopCases      = "iterations.cases"
	matchKeyword   = "match ("
	foreachKeyword = "foreach ("
	foreachValue   = " as $%s)"
	everyKind      = "app/Everything.php"
	everyKindFound = "testdata/everything.txt"
	endings        = "app/Ends.php"
	endingsFound   = "testdata/ends.txt"
	linesFound     = "%d-%d %s by line %d\n"
	ruledLine      = "%d %s %s: %s %s\n"
	forCounter     = "for ($%s = "
	returnedFile   = "app/Returned.php"
	returnedCases  = "returned.cases"
)

func open(tb testing.TB, dir string) *session.Session {
	tb.Helper()
	root, err := filepath.Abs(dir)
	if err != nil {
		tb.Fatal(err)
	}
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.EnableProofRules()
	s, err := session.Open(project.Root{Host: composertest.Host(tb, hostfs.OS()), Dir: root, Version: token.PHP85}, cfg)
	if err != nil {
		tb.Fatal(err)
	}
	return s
}

type inspected struct {
	session.Inspection
	found branches.Table
	ruled []ruledout.Outcome
}

func inspect(tb testing.TB, s *session.Session, dir, path string) inspected {
	tb.Helper()
	abs, err := filepath.Abs(filepath.Join(dir, path))
	if err != nil {
		tb.Fatal(err)
	}
	seen, err := s.InspectProving(abs)
	if err != nil {
		tb.Fatal(err)
	}
	found := branches.Find(seen.Tree, seen.Src)
	return inspected{seen, found, ruledout.Find(found, seen.Tree, seen.Result)}
}

func after(tb testing.TB, src string, from int, needles ...string) int {
	tb.Helper()
	for _, needle := range needles {
		at := strings.Index(src[from:], needle)
		if at < 0 {
			tb.Fatalf(errFound, needle, src)
		}
		from += at
	}
	return from
}

// tells gives what is ruled out of the branch at a place, which is that of its condition for an if.
func (in inspected) tells(at ast.Span) string {
	for _, one := range in.ruled {
		of := in.found.Branches[in.found.Outcomes[one.Outcome].Branch].Span
		if of == at || of == (ast.Span{Start: at.Start - 1, End: at.End + 1}) {
			return one.Reason.String() + space + one.Grounds.String()
		}
	}
	return undecided
}

func TestOnlyWhatPHPMakesSureOfIsProven(t *testing.T) {
	s := open(t, projectDir)
	for _, c := range casefile.Fixed(t, branchCases, 6) {
		path, function, context, condition, want := c[0], c[1], c[2], c[3], c[4]+space+c[5]
		t.Run(path+function+condition, func(t *testing.T) {
			in := inspect(t, s, projectDir, path)
			start := after(t, in.Src, 0, fmt.Sprintf(declaration, function), context, condition)
			if got := in.tells(ast.Span{Start: uint32(start), End: uint32(start + len(condition))}); got != want {
				t.Errorf(errDecided, condition, got, want)
			}
		})
	}
}

// among gives the grounds on which an outcome of a branch is ruled out.
func (in inspected) among(kind branches.OutcomeKind, from int) string {
	for i, o := range in.found.Outcomes {
		if o.Kind != kind || int(o.Span.Start) != from {
			continue
		}
		for _, one := range in.ruled {
			if one.Outcome == uint32(i) {
				return one.Grounds.String()
			}
		}
	}
	return notRuledOut
}

func TestAMatchTakesEveryValueOfItsSubject(t *testing.T) {
	s := open(t, projectDir)
	for _, c := range casefile.Fixed(t, matchCases, 3) {
		path, function, want := c[0], c[1], c[2]
		t.Run(path+function, func(t *testing.T) {
			in := inspect(t, s, projectDir, path)
			if got := in.among(branches.MatchNoArm, after(t, in.Src, 0, fmt.Sprintf(declaration, function), matchKeyword)); got != want {
				t.Errorf(errDecided, function, got, want)
			}
		})
	}
}

func TestALoopOverWhatIsNeverEmptyRuns(t *testing.T) {
	s := open(t, loopsDir)
	in := inspect(t, s, loopsDir, loopsFile)
	for _, c := range casefile.Fixed(t, loopCases, 3) {
		kind, target, want := c[0], c[1], c[2]
		t.Run(target, func(t *testing.T) {
			var got string
			if kind == token.TextFor {
				got = in.among(branches.LoopZero, after(t, in.Src, 0, fmt.Sprintf(forCounter, target)))
			} else {
				got = in.entered(t, target)
			}
			if got != want {
				t.Errorf(errDecided, target, got, want)
			}
		})
	}
}

func (in inspected) entered(tb testing.TB, value string) string {
	tb.Helper()
	return in.among(branches.LoopZero, strings.LastIndex(in.Src[:after(tb, in.Src, 0, fmt.Sprintf(foreachValue, value))], foreachKeyword))
}

func TestALoopOverWhatABodyNeverReturnsEmptyRuns(t *testing.T) {
	in := inspect(t, open(t, projectDir), projectDir, returnedFile)
	for _, c := range casefile.Fixed(t, returnedCases, 2) {
		if got := in.entered(t, c[0]); got != c[1] {
			t.Errorf(errDecided, c[0], got, c[1])
		}
	}
}

func TestEveryKindOfBranchIsRuledOut(t *testing.T) {
	in := inspect(t, open(t, projectDir), projectDir, everyKind)
	lines := ast.NewLines(in.Src)
	var out strings.Builder
	for _, one := range in.ruled {
		outcome := in.found.Outcomes[one.Outcome]
		of := in.found.Branches[outcome.Branch]
		line, _ := lines.Position(of.Span.Start)
		fmt.Fprintf(&out, ruledLine, line+1, of.Kind, outcome.Kind, one.Reason, one.Grounds)
	}
	golden.Check(t, everyKindFound, out.String())
}

func TestLinesThatNoRunGetsTo(t *testing.T) {
	in := inspect(t, open(t, projectDir), projectDir, endings)
	lines := ast.NewLines(in.Src)
	var out strings.Builder
	for _, one := range ruledout.FindLines(in.found, in.Tree, in.Src, in.Result) {
		by, _ := lines.Position(in.Tree.Node(one.By).Span().Start)
		fmt.Fprintf(&out, linesFound, one.First, one.Last, one.Grounds, by+1)
	}
	golden.Check(t, endingsFound, out.String())
}
