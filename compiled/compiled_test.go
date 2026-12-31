package compiled_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/compiled"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
)

const (
	testdata       = "testdata"
	fixtures       = "../branches/testdata"
	pcovCases      = "pcov.cases"
	opcodeCases    = "opcodes.cases"
	locatedCases   = "located.cases"
	pcovFields     = 2
	opcodeFields   = 3
	locatedFields  = 11
	closureCases   = "closures.cases"
	closureFields  = 5
	memberCases    = "members.cases"
	memberFields   = 6
	loopCases      = "looped.cases"
	loopFields     = 6
	rankFormat     = "%d-%d#%d"
	errCalled      = "%s: %s is at %s, want %s"
	errMember      = "want %v among %v"
	nowhere        = "-"
	spanFormat     = "%d:%d-%d:%d"
	errLines       = "%s: got lines\n%v, want\n%v"
	errJumps       = "%s: got %s on lines\n%v, want\n%v"
	errOpcode      = "no kind of jump is compiled to %s"
	errUnit        = "%s has no unit %s"
	errOutcome     = "%s: %s(%s) at %s on line %s: got %s, want %s"
	errOutcomeKind = "no kind of outcome is %s"
	errAllocated   = "reading %s with %d nodes allocates %.0f times"
	allocations    = 40
	measured       = 10
	statements     = "statements.php"
)

const (
	opConditional  = "JMPNZ"
	opExpression   = "JMPNZ_EX"
	opCoalesce     = "COALESCE"
	opShortTernary = "JMP_SET"
	opNullsafe     = "JMP_NULL"
	opIterable     = "FE_RESET"
	opNext         = "FE_FETCH"
	opTable        = "TABLE"
	opUnmatched    = "MATCH_ERROR"
	opCatch        = "CATCH"
	opFinally      = "FAST_CALL"
)

var opcodes = map[compiled.JumpKind]string{
	compiled.JumpTest: opConditional, compiled.JumpRepeat: opConditional, compiled.JumpArm: opConditional, compiled.JumpCase: opConditional,
	compiled.JumpShortCircuit: opExpression, compiled.JumpCoalesce: opCoalesce, compiled.JumpShortTernary: opShortTernary,
	compiled.JumpNullsafe: opNullsafe, compiled.JumpIterable: opIterable, compiled.JumpNext: opNext, compiled.JumpTable: opTable,
	compiled.JumpUnmatched: opUnmatched, compiled.JumpCatch: opCatch, compiled.JumpFinally: opFinally,
}

type source struct {
	compiled.Source
	code  compiled.Code
	lines ast.Lines
}

func declarations() *codex.Codebase { return codex.New(project.New(nil, token.PHP85), token.PHP85) }

func parsed(tb testing.TB, name string) compiled.Source {
	tb.Helper()
	path := filepath.Join(testdata, name)
	if _, err := os.Stat(path); err != nil {
		path = filepath.Join(fixtures, name)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	tree, err := parser.Parse(string(text), token.PHP85)
	tree = treetest.Keep(tb, tree, err)
	return compiled.Source{Tree: tree, Text: string(text), Names: names.Resolve(tree, string(text)), Branches: branches.Find(tree, string(text))}
}

func read(tb testing.TB, known *codex.Codebase, name string) source {
	tb.Helper()
	of := parsed(tb, name)
	return source{Source: of, code: compiled.Read(of, known), lines: ast.NewLines(of.Text)}
}

func numbers(tb testing.TB, list string) []uint32 {
	tb.Helper()
	var all []uint32
	for text := range strings.FieldsFuncSeq(list, func(r rune) bool { return r == token.CharComma }) {
		all = append(all, uint32(casefile.Int(tb, text)))
	}
	return all
}

func (s source) outsideHooks(lines []uint32) []uint32 {
	return slices.DeleteFunc(lines, func(line uint32) bool {
		return slices.ContainsFunc(s.Branches.Units, func(u branches.Unit) bool {
			return u.Kind == branches.UnitHook && s.line(u.Span.Start) <= line && line <= s.line(u.Span.End)
		})
	})
}

func (s source) line(offset uint32) uint32 {
	line, _ := s.lines.Position(offset)
	return uint32(line) + 1
}

func TestLinesAreThoseThatPCOVFinds(t *testing.T) {
	known := declarations()
	for _, fields := range casefile.Fixed(t, pcovCases, pcovFields) {
		s := read(t, known, fields[0])
		got, want := s.outsideHooks(s.code.Lines), s.outsideHooks(numbers(t, fields[1]))
		if !slices.Equal(got, want) {
			t.Errorf(errLines, fields[0], got, want)
		}
	}
}

func closure(kind branches.UnitKind) bool {
	return kind == branches.UnitClosure || kind == branches.UnitArrowFunction
}

func (s source) listed(j compiled.Jump) bool {
	unit := s.Branches.Units[j.Unit]
	return unit.Kind != branches.UnitHook && (!closure(unit.Kind) || !closure(s.Branches.Units[unit.Parent].Kind))
}

func (s source) unmatched(branch uint32) bool {
	from, to := s.Branches.Range(int(branch))
	return slices.ContainsFunc(s.Branches.Outcomes[from:to], func(o branches.Outcome) bool { return o.Kind == branches.MatchNoArm })
}

func TestJumpsAreThoseThatPHPCompiles(t *testing.T) {
	known := declarations()
	wanted := map[string]map[string][]uint32{}
	for _, fields := range casefile.Fixed(t, opcodeCases, opcodeFields) {
		if wanted[fields[0]] == nil {
			wanted[fields[0]] = map[string][]uint32{}
		}
		wanted[fields[0]][fields[1]] = numbers(t, fields[2])
	}
	for name, want := range wanted {
		s := read(t, known, name)
		got := map[string][]uint32{}
		for _, j := range s.code.Jumps {
			if op, jumps := opcodes[j.Kind]; jumps && s.listed(j) {
				got[op] = append(got[op], j.Line)
				if j.Kind == compiled.JumpTable && s.unmatched(j.Branch) {
					got[opUnmatched] = append(got[opUnmatched], j.Line)
				}
			}
		}
		for _, op := range opcodes {
			slices.Sort(got[op])
			if !slices.Equal(got[op], want[op]) {
				t.Errorf(errJumps, name, op, got[op], want[op])
			}
		}
	}
}

func outcomeKind(tb testing.TB, name string) branches.OutcomeKind {
	tb.Helper()
	for kind := range branches.FinallyException + 1 {
		if kind.String() == name {
			return kind
		}
	}
	tb.Fatalf(errOutcomeKind, name)
	return 0
}

func (s source) unit(tb testing.TB, name string) uint32 {
	tb.Helper()
	if index, err := strconv.Atoi(name); err == nil {
		return uint32(index)
	}
	for i, u := range s.Branches.Units {
		n := s.Tree.Node(u.Node)
		if f, ok := ast.As[ast.FunctionDecl](n); ok && f.Name().Span().Text(s.Text) == name {
			return uint32(i)
		}
		if m, ok := ast.As[ast.Method](n); ok && strings.HasSuffix(name, token.TextDoubleColon+m.Name().Span().Text(s.Text)) {
			return uint32(i)
		}
	}
	tb.Fatalf(errUnit, name, name)
	return 0
}

func (s source) span(of ast.Span) string {
	line, column := s.lines.Position(of.Start)
	endLine, endColumn := s.lines.Position(of.End)
	return fmt.Sprintf(spanFormat, line+1, column+1, endLine+1, endColumn+1)
}

func (s source) outcome(at uint32) []string {
	if at == compiled.None {
		return []string{nowhere, nowhere, nowhere, nowhere}
	}
	o := s.Branches.Outcomes[at]
	b := s.Branches.Branches[o.Branch]
	kind := o.Kind.String()
	if o.Kind.Numbered() && o.Kind != branches.Catch {
		kind += token.TextLeftParen + strconv.Itoa(int(o.Arm)) + token.TextRightParen
	}
	return []string{b.Kind.String(), s.span(b.Span), s.span(o.Span), kind}
}

func TestLocate(t *testing.T) {
	known := declarations()
	cases := casefile.Fixed(t, locatedCases, locatedFields)
	for len(cases) > 0 {
		first := cases[0]
		size := slices.IndexFunc(cases, func(c []string) bool { return !slices.Equal(c[:3], first[:3]) })
		if size < 0 {
			size = len(cases)
		}
		s := read(t, known, first[1])
		seen := make([]compiled.Seen, size)
		for i, c := range cases[:size] {
			seen[i] = compiled.Seen{
				At: uint32(casefile.Int(t, c[3])), Kind: outcomeKind(t, c[4]), Arm: uint32(casefile.Int(t, c[5])), Line: uint32(casefile.Int(t, c[6])),
			}
		}
		for i, at := range s.code.Locate(nil, s.Branches, s.unit(t, first[2]), seen) {
			if c := cases[i]; !slices.Equal(s.outcome(at), c[7:]) {
				t.Errorf(errOutcome, first[0], c[4], c[5], c[3], c[6], s.outcome(at), c[7:])
			}
		}
		cases = cases[size:]
	}
}

func TestReadAllocatesNothingPerNode(t *testing.T) {
	phpref.SkipPooledAllocs(t)
	known, of := declarations(), parsed(t, statements)
	if got := testing.AllocsPerRun(measured, func() { compiled.Read(of, known) }); got > allocations {
		t.Errorf(errAllocated, statements, of.Tree.NumNodes(), got)
	}
}

func lined(l compiled.Lines) string { return fmt.Sprintf(rankFormat, l.First, l.Last, l.Rank) }

func TestClosuresAreRankedAsPHPCompilesThem(t *testing.T) {
	known := declarations()
	for _, fields := range casefile.Fixed(t, closureCases, closureFields) {
		s := read(t, known, fields[0])
		want := compiled.Lines{First: uint32(casefile.Int(t, fields[1])), Last: uint32(casefile.Int(t, fields[2])), Rank: uint32(casefile.Int(t, fields[3]))}
		called := s.code.Called(s.Source)
		at := slices.IndexFunc(s.Branches.Units, func(u branches.Unit) bool {
			return closure(u.Kind) && strings.HasPrefix(s.Text[u.Span.Start:], fields[4]) && s.line(u.Span.Start) == want.First
		})
		if at < 0 {
			t.Errorf(errUnit, fields[0], fields[4])
		} else if called[at].At != want {
			t.Errorf(errCalled, fields[0], fields[4], lined(called[at].At), lined(want))
		}
	}
}

func or(text string) string {
	if text == token.TextNone {
		return nowhere
	}
	return text
}

func TestMembersAreCalledAsPHPNamesThem(t *testing.T) {
	known := declarations()
	for _, want := range casefile.Fixed(t, memberCases, memberFields) {
		s := read(t, known, want[0])
		var got [][]string
		for _, one := range s.code.Called(s.Source) {
			got = append(got, []string{want[0], or(one.Class), lined(one.Made), or(one.Name), or(one.Hook), s.span(one.Declared)})
		}
		if !slices.ContainsFunc(got, func(one []string) bool { return slices.Equal(one, want) }) {
			t.Errorf(errMember, want, got)
		}
	}
}

func TestLoopsAreLedBack(t *testing.T) {
	known := declarations()
	cases := casefile.Fixed(t, loopCases, loopFields)
	shapes := map[string]compiled.Shape{branches.KindForeach.String(): compiled.ShapeForeach, branches.KindDoWhile.String(): compiled.ShapeAfter}
	for file := range maps.Keys(byFile(cases)) {
		s := read(t, known, file)
		of := byFile(cases)[file]
		seen := make([]compiled.Loop, len(of))
		for i, c := range of {
			shape, is := shapes[c[4]]
			if !is {
				shape = compiled.ShapeBefore
			}
			seen[i] = compiled.Loop{At: uint32(casefile.Int(t, c[2])), Line: uint32(casefile.Int(t, c[3])), Shape: shape}
		}
		for i, at := range s.code.LocateLoops(nil, s.Branches, s.unit(t, of[0][1]), seen) {
			got := nowhere
			if at != compiled.None {
				got = s.span(s.Branches.Branches[at].Span)
			}
			if got != of[i][5] {
				t.Errorf(errCalled, file, of[i][3], got, of[i][5])
			}
		}
	}
}

func byFile(cases [][]string) map[string][][]string {
	files := map[string][][]string{}
	for _, c := range cases {
		files[c[0]] = append(files[c[0]], c)
	}
	return files
}
