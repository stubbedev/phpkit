package twig_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/twig"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/token"
)

const (
	app          = "testdata/app"
	namesGolden  = "testdata/names.txt"
	issuesGolden = "testdata/issues.txt"
	lineTemplate = "%s\n"
	lineProblem  = "\t%d: syntax: %s\n"
	lineIssue    = "\t%d: %s %q\n"
)

func TestNames(t *testing.T) { namingtest.Check(t, app, namesGolden, twig.Plugin()) }

// TestIssues has what is reported of each template of an application.
func TestIssues(t *testing.T) {
	dir, s := namingtest.Open(t, app, twig.Plugin())
	var out strings.Builder
	for _, path := range s.Files() {
		if !strings.HasSuffix(path, syntax.Extension) {
			continue
		}
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineTemplate, filepath.ToSlash(strings.TrimPrefix(path, dir+string(filepath.Separator))))
		line := func(at uint32) int { return 1 + strings.Count(seen.Src[:at], token.TextNewline) }
		for _, e := range seen.Tree.Errors {
			fmt.Fprintf(&out, lineProblem, line(e.Start), e.Message)
		}
		for _, issue := range seen.Issues() {
			fmt.Fprintf(&out, lineIssue, line(issue.Span.Start), issue.Message(), issue.Span.Text(seen.Src))
		}
	}
	golden.Check(t, issuesGolden, out.String())
}
