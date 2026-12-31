package codecoverage_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/plugins/phpunit/codecoverage"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	scopesDir    = "testdata/scopes"
	scopesGolden = "testdata/scopes.%d.txt"
	rootMark     = "@"
	listed       = "- "
	scopeLine    = "%s\n"
	countedLine  = "  counts %s:%d\n"
	unnamedLine  = "  unnamed %s\n"
	noticeLine   = "  says %s\n"
)

// sourceDisk is a project of which only one directory is measured.
type sourceDisk struct{ root string }

func (d sourceDisk) Text(path string) (string, error) {
	src, err := os.ReadFile(path)
	return string(src), err
}

func (d sourceDisk) Stands(path string) (string, codecoverage.Standing, error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(d.root, path)
	}
	path = filepath.Clean(path)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return path, codecoverage.Missing, nil
	} else if err != nil {
		return path, codecoverage.Missing, err
	}
	source := filepath.Join(d.root, sourceDir)
	if _, within := hostfs.Within(source, path); within || path == source {
		return path, codecoverage.Measured, nil
	}
	return path, codecoverage.Foreign, nil
}

func TestWhatCountsForATest(t *testing.T) {
	root, err := filepath.Abs(scopesDir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.PHP85}, analyzer.Configure(analyzer.DefaultLevel), phpunit.Plugin())
	if err != nil {
		t.Fatal(err)
	}
	var all []tests.Test
	if err := s.Tests(func(_ tests.Runner, found tests.Table) { all = found.Tests }); err != nil {
		t.Fatal(err)
	}
	slashed := s.Files()
	for i, path := range slashed {
		slashed[i] = strings.TrimPrefix(path, root)
	}
	for _, path := range slices.Clip(slashed) {
		slashed = append(slashed, filepath.Dir(path))
	}
	disk := sourceDisk{root}
	for _, release := range []codecoverage.Release{codecoverage.Release12, codecoverage.Release14} {
		var out strings.Builder
		s.Read(func(d session.Declarations) {
			scoper := codecoverage.NewScoper(d, disk, release)
			for i := range all {
				if err := describe(&out, scoper, d, disk, release, &all[i]); err != nil {
					t.Fatal(err)
				}
			}
		})
		said := strings.ReplaceAll(out.String(), root, rootMark)
		golden.Check(t, fmt.Sprintf(scopesGolden, release), rootFirst(codextest.SlashPaths(said, slashed...)))
	}
}

// rootFirst sorts the lines of each list again, as a path begins with a drive on Windows.
func rootFirst(said string) string {
	lines := strings.Split(said, token.TextNewline)
	for from := 0; from < len(lines); from++ {
		to := from
		for to < len(lines) && strings.HasPrefix(lines[to], listed) {
			to++
		}
		slices.Sort(lines[from:to])
		from = max(from, to-1)
	}
	return strings.Join(lines, token.TextNewline)
}

// describe tells of a test what it would count had it run every line.
func describe(out *strings.Builder, scoper *codecoverage.Scoper, d session.Declarations, disk sourceDisk, release codecoverage.Release, test *tests.Test) error {
	scope, err := scoper.Of(test)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, scopeLine, test.Member())
	unnamed := map[string]struct{}{}
	for _, f := range slices.SortedFunc(d.Files(), func(x, y *codex.File) int { return strings.Compare(x.Path(), y.Path()) }) {
		if _, is, err := disk.Stands(f.Path()); err != nil || is != codecoverage.Measured {
			continue
		}
		src, err := disk.Text(f.Path())
		if err != nil {
			return err
		}
		tree, err := parser.Parse(src, token.PHP85)
		if err != nil {
			return err
		}
		for _, executable := range codecoverage.Read(tree, src, release).Executable {
			line := executable.Number
			if scope.Counts(f.Path(), line) && scope.Counting == codecoverage.CountsNamed {
				fmt.Fprintf(out, countedLine, f.Path(), line)
			}
			code, is, err := scoper.Unnamed(&scope, f.Path(), line)
			if err != nil {
				return err
			}
			if is {
				unnamed[code] = struct{}{}
			}
		}
	}
	if len(unnamed) > 0 {
		scope.Refuse(unnamed)
	}
	for _, notice := range scope.Notices {
		fmt.Fprintf(out, noticeLine, notice)
	}
	return nil
}
