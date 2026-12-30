package branches_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	sources       = "testdata/*.php"
	goldenSuffix  = ".txt"
	unitLine      = "%s%s in %d at %s\n"
	inClass       = " of %d:%d"
	branchLine    = "  %s in %d at %s\n"
	outcomeLine   = "    %s\n"
	numbered      = "    %s(%d) at %s\n"
	placed        = "    %s at %s\n"
	spanFormat    = "%d:%d-%d:%d"
	errNoSources  = "no sources match %s"
	errUnitAt     = "%s: offset %d is in unit %d, want %d"
	errOutcomeOf  = "%s: outcome %d is of branch %d, but in the range of %d"
	unitFile      = "file"
	unitHook      = "hook"
	unitClosure   = "closure"
	unitArrow     = "arrow function"
	unitMethod    = "method"
	errAllocated  = "finding the branches of a file with %d nodes allocates %.0f times"
	allocations   = 40
	measured      = 20
	largestSource = "testdata/unmapped.php"
)

var unitNames = map[branches.UnitKind]string{
	branches.UnitFile: unitFile, branches.UnitFunction: token.TextFunction, branches.UnitMethod: unitMethod, branches.UnitHook: unitHook,
	branches.UnitClosure: unitClosure, branches.UnitArrowFunction: unitArrow,
}

func parsed(tb testing.TB, path string) (*ast.File, string) {
	tb.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	tree, err := parser.Parse(string(src), token.PHP85)
	return treetest.Keep(tb, tree, err), string(src)
}

func eachSource(t *testing.T, check func(t *testing.T, path string)) {
	t.Helper()
	paths, err := filepath.Glob(sources)
	if err != nil || len(paths) == 0 {
		t.Fatalf(errNoSources, sources)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) { check(t, path) })
	}
}

func spanned(lines ast.Lines, span ast.Span) string {
	line, column := lines.Position(span.Start)
	endLine, endColumn := lines.Position(span.End)
	return fmt.Sprintf(spanFormat, line+1, column+1, endLine+1, endColumn+1)
}

func rendered(tree *ast.File, src string, found branches.Table) string {
	lines := ast.NewLines(src)
	var b strings.Builder
	for _, unit := range found.Units {
		var class string
		if unit.Class != 0 {
			line, column := lines.Position(tree.Node(unit.Class).Span().Start)
			class = fmt.Sprintf(inClass, line+1, column+1)
		}
		fmt.Fprintf(&b, unitLine, unitNames[unit.Kind], class, unit.Parent, spanned(lines, unit.Span))
	}
	for i, branch := range found.Branches {
		fmt.Fprintf(&b, branchLine, branch.Kind, branch.Unit, spanned(lines, branch.Span))
		for _, outcome := range found.Of(i) {
			switch {
			case outcome.Kind.Numbered():
				fmt.Fprintf(&b, numbered, outcome.Kind, outcome.Arm, spanned(lines, outcome.Span))
			case outcome.Span != branch.Span:
				fmt.Fprintf(&b, placed, outcome.Kind, spanned(lines, outcome.Span))
			default:
				fmt.Fprintf(&b, outcomeLine, outcome.Kind)
			}
		}
	}
	return b.String()
}

func TestFind(t *testing.T) {
	eachSource(t, func(t *testing.T, path string) {
		tree, src := parsed(t, path)
		golden.Check(t, strings.TrimSuffix(path, filepath.Ext(path))+goldenSuffix, rendered(tree, src, branches.Find(tree, src)))
	})
}

func TestEveryOffsetIsInItsInnermostUnit(t *testing.T) {
	eachSource(t, func(t *testing.T, path string) {
		tree, src := parsed(t, path)
		found := branches.Find(tree, src)
		for offset := range uint32(len(src)) {
			want := 0
			for i, unit := range found.Units {
				if unit.Span.Start <= offset && offset < unit.Span.End {
					want = i
				}
			}
			if got := found.UnitAt(offset); got != want {
				t.Fatalf(errUnitAt, path, offset, got, want)
			}
		}
	})
}

func TestOutcomesNameTheirBranch(t *testing.T) {
	eachSource(t, func(t *testing.T, path string) {
		found := branches.Find(parsed(t, path))
		for i := range found.Branches {
			from, to := found.Range(i)
			for at := from; at < to; at++ {
				if got := int(found.Outcomes[at].Branch); got != i {
					t.Errorf(errOutcomeOf, path, at, got, i)
				}
			}
		}
	})
}

func TestFindAllocatesForItsTablesOnly(t *testing.T) {
	tree, src := parsed(t, largestSource)
	if got := testing.AllocsPerRun(measured, func() { branches.Find(tree, src) }); got > allocations {
		t.Errorf(errAllocated, tree.NumNodes(), got)
	}
}
