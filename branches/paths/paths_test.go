package paths_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/branches/paths"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir   = "testdata/project"
	goldenDir    = "testdata"
	goldenSuffix = ".txt"
	functions    = "functions.php"
	shapes       = "shapes.php"
	unitLine     = "%s\n"
	refusedLine  = "  %v\n"
	countLine    = "  %s: %s returned, %s left\n"
	pathLine     = "  %s %s\n"
	numbered     = "%s(%d)"
	space        = " "
	countedAll   = "all"
	countedLeft  = "possible"
	declaration  = "function %s("
	takenCases   = "taken.cases"
	judgedCases  = "judged.cases"
	joined       = "+"
	nothing      = "-"
	colon        = ":"
	errCounted   = "%s without %s: %s paths, want %s"
	errOutcome   = "%s has no outcome %s"
	errFunction  = "there is no function %s"
	errJudged    = "%s: %s is %s, want %s"
	errMissing   = "%s: PHP took %s, which is not among the paths"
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

type drawn struct {
	session.Inspection
	found  branches.Table
	reader *paths.Reader
}

func draw(tb testing.TB, path string, use func(drawn)) {
	tb.Helper()
	s := open(tb, projectDir)
	abs, err := filepath.Abs(filepath.Join(projectDir, path))
	if err != nil {
		tb.Fatal(err)
	}
	seen, err := s.Inspect(abs)
	if err != nil {
		tb.Fatal(err)
	}
	found := branches.Find(seen.Tree, seen.Src)
	s.Read(func(known session.Declarations) {
		use(drawn{seen, found, paths.NewReader(paths.Source{
			Tree: seen.Tree, Text: seen.Src, Names: seen.Names, Branches: found, Result: seen.Result, Known: known,
		})})
	})
}

func (d drawn) named(outcomes []uint32) string {
	named := make([]string, len(outcomes))
	for i, at := range outcomes {
		o := d.found.Outcomes[at]
		named[i] = o.Kind.String()
		if o.Kind.Numbered() {
			named[i] = fmt.Sprintf(numbered, o.Kind, o.Arm)
		}
	}
	return strings.Join(named, space)
}

func (d drawn) rendered(unit uint32) string {
	var b strings.Builder
	header, _, _ := strings.Cut(d.found.Units[unit].Span.Text(d.Src), token.TextNewline)
	fmt.Fprintf(&b, unitLine, header)
	through, err := d.reader.Of(unit, nil)
	if err != nil {
		fmt.Fprintf(&b, refusedLine, err)
		return b.String()
	}
	all, possible := through.All(), through.Possible()
	fmt.Fprintf(&b, countLine, countedAll, all.Returned, all.Left)
	fmt.Fprintf(&b, countLine, countedLeft, possible.Returned, possible.Left)
	for path := range through.Each() {
		fmt.Fprintf(&b, pathLine, path.End, d.named(path.Outcomes))
	}
	return b.String()
}

func TestPaths(t *testing.T) {
	for _, path := range []string{functions, shapes} {
		t.Run(path, func(t *testing.T) {
			var b strings.Builder
			draw(t, path, func(d drawn) {
				for unit := range d.found.Units {
					if d.found.Units[unit].Kind != branches.UnitFile {
						b.WriteString(d.rendered(uint32(unit)))
					}
				}
			})
			golden.Check(t, filepath.Join(goldenDir, strings.TrimSuffix(path, filepath.Ext(path))+goldenSuffix), b.String())
		})
	}
}

func (d drawn) unit(tb testing.TB, function string) uint32 {
	tb.Helper()
	at := strings.Index(d.Src, fmt.Sprintf(declaration, function))
	if at < 0 {
		tb.Fatalf(errFunction, function)
	}
	return uint32(d.found.UnitAt(uint32(at)))
}

func TestWhatPHPTookIsPossible(t *testing.T) {
	draw(t, functions, func(d drawn) {
		for _, c := range casefile.Fixed(t, takenCases, 2) {
			function, took := c[0], strings.ReplaceAll(c[1], joined, space)
			through, err := d.reader.Of(d.unit(t, function), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for path := range through.Each() {
				if d.named(path.Outcomes) == took {
					found = true
					if got := through.Judge(path.Outcomes); got != paths.Possible {
						t.Errorf(errJudged, function, took, got, paths.Possible)
					}
				}
			}
			if !found {
				t.Errorf(errMissing, function, took)
			}
		}
	})
}

// outcomes reads those that are written as the place of the branch in the unit and the name.
func (d drawn) outcomes(tb testing.TB, unit uint32, written string) []uint32 {
	tb.Helper()
	if written == nothing {
		return nil
	}
	var found []uint32
	for one := range strings.SplitSeq(written, joined) {
		at, name, _ := strings.Cut(one, colon)
		place := casefile.Int(tb, at)
		before := len(found)
		for i := range d.found.Branches {
			if d.found.Branches[i].Unit != unit {
				continue
			}
			if place--; place >= 0 {
				continue
			}
			from, to := d.found.Range(i)
			for o := from; o < to; o++ {
				if d.named([]uint32{uint32(o)}) == name {
					found = append(found, uint32(o))
				}
			}
			break
		}
		if len(found) == before {
			tb.Fatalf(errOutcome, written, one)
		}
	}
	return found
}

func TestJudge(t *testing.T) {
	draw(t, functions, func(d drawn) {
		for _, c := range casefile.Fixed(t, judgedCases, 5) {
			function, without, count, path, want := c[0], c[1], c[2], c[3], c[4]
			unit := d.unit(t, function)
			through, err := d.reader.Of(unit, d.outcomes(t, unit, without))
			if err != nil {
				t.Fatal(err)
			}
			if got := through.Possible().Returned.String(); got != count {
				t.Errorf(errCounted, function, without, got, count)
			}
			if got := through.Judge(d.outcomes(t, unit, path)).String(); got != want {
				t.Errorf(errJudged, function, path, got, want)
			}
		}
	})
}
