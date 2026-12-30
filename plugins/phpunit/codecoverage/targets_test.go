package codecoverage_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/plugins/phpunit/codecoverage"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	targetsDir   = "testdata/targets"
	targetsCases = "targets.cases"
	sourceDir    = "src"
	locatedLines = "%s:%d-%d"
	lineSep      = ","
	noLines      = "-"
	errLocated   = "covers %s, want %s"
	errKind      = "no kind of target is called %s"
)

func kindOf(t *testing.T, name string) tests.TargetKind {
	t.Helper()
	for kind := tests.TargetClass; kind <= tests.TargetTree; kind++ {
		if kind.String() == name {
			return kind
		}
	}
	t.Fatalf(errKind, name)
	return 0
}

// written gives lines from that of the name of what is declared, as php-code-coverage counts them.
func written(t *testing.T, root string, places []tests.Place) string {
	t.Helper()
	files := map[string]string{}
	out := make([]string, 0, len(places))
	for _, at := range places {
		src, read := files[at.File]
		if !read {
			contents, err := os.ReadFile(at.File)
			if err != nil {
				t.Fatal(err)
			}
			src = string(contents)
			files[at.File] = src
		}
		lines := ast.NewLines(src)
		first, last := 0, strings.Count(src, token.TextNewline)
		if at.Span != (ast.Span{}) {
			first, _ = lines.Position(at.Span.Start)
			last, _ = lines.Position(at.Span.End - 1)
		}
		rel, err := filepath.Rel(root, at.File)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf(locatedLines, filepath.ToSlash(rel), first+1, last+1))
	}
	if len(out) == 0 {
		return noLines
	}
	return strings.Join(out, lineSep)
}

func TestATargetStandsForTheLinesThatPHPUnitGivesIt(t *testing.T) {
	root, err := filepath.Abs(targetsDir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.PHP85}, analyzer.Configure(analyzer.DefaultLevel))
	if err != nil {
		t.Fatal(err)
	}
	source := func(path string) bool {
		return strings.HasPrefix(path, filepath.Join(root, sourceDir)+string(filepath.Separator))
	}
	s.Read(func(d session.Declarations) {
		for _, c := range casefile.Fixed(t, targetsCases, 3) {
			t.Run(c[0]+c[1], func(t *testing.T) {
				target := tests.Target{Kind: kindOf(t, c[0]), Name: c[1]}
				switch target.Kind {
				case tests.TargetMethod:
					target.Name, target.Method, _ = strings.Cut(c[1], token.TextDoubleColon)
				case tests.TargetFile, tests.TargetDirectory, tests.TargetTree:
					target.Name = filepath.Join(root, c[1])
				}
				if got := written(t, root, codecoverage.Locate(d, source, target)); got != c[2] {
					t.Errorf(errLocated, got, c[2])
				}
			})
		}
	})
}
