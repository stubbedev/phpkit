package twig_test

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/twig"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/token"
)

const (
	app           = "testdata/app"
	namesGolden   = "testdata/names.txt"
	issuesGolden  = "testdata/issues.txt"
	lineTemplate  = "%s\n"
	lineProblem   = "\t%d: syntax: %s\n"
	lineIssue     = "\t%d: %s %q\n"
	askedInput    = "testdata/asked.txt"
	askedGolden   = "testdata/answers.txt"
	askedFile     = "templates/shop/show.html.twig"
	renamedGolden = "testdata/renamed.txt"
	askedMark     = "<|>"
	renamedText   = "order.number"
	renamedAt     = "number"
	renamedTo     = "code"
	lineAsked     = "%s"
	lineOffered   = "\t%s %s%s, written %q, called %t: %s\n"
	lineRenamed   = "%s: %s\n"
	mostOffered   = 12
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

// TestCompletions has what each line of a file completes where its mark is, and at most the first ones.
func TestCompletions(t *testing.T) {
	dir, s := namingtest.Open(t, app, twig.Plugin())
	path := filepath.Join(dir, filepath.FromSlash(askedFile))
	asked, err := os.ReadFile(askedInput)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for line := range strings.Lines(string(asked)) {
		before, after, _ := strings.Cut(line, askedMark)
		if _, err := s.Set(path, before+after); err != nil {
			t.Fatal(err)
		}
		typed := len(before)
		for typed > 0 && lexer.IsLabelChar(before[typed-1]) {
			typed--
		}
		found, err := s.CompletionsAt(path, uint32(len(before)), before[typed:])
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineAsked, line)
		for _, c := range found[:min(len(found), mostOffered)] {
			class := c.Symbol.Class
			if class != token.TextNone {
				class += token.TextDoubleColon
			}
			fmt.Fprintf(&out, lineOffered, c.Symbol.Kind, class, c.Symbol.Name, c.Text, c.Call, c.Type)
		}
	}
	golden.Check(t, askedGolden, out.String())
}

// TestRenaming renames a method where a template reads it without its prefix.
func TestRenaming(t *testing.T) {
	dir, s := namingtest.Open(t, app, twig.Plugin())
	path := filepath.Join(dir, filepath.FromSlash(askedFile))
	src, err := s.Source(path)
	if err != nil {
		t.Fatal(err)
	}
	at := strings.Index(src, renamedText) + len(renamedText) - len(renamedAt)
	renaming, err := s.RenameAt(context.Background(), path, uint32(at), renamedTo)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, path := range slices.Sorted(maps.Keys(renaming.Edits)) {
		was, err := s.Source(path)
		if err != nil {
			t.Fatal(err)
		}
		is, err := renaming.Edits[path].Apply(was)
		if err != nil {
			t.Fatal(err)
		}
		before := slices.Collect(strings.Lines(was))
		for i, line := range slices.Collect(strings.Lines(is)) {
			if line != before[i] {
				fmt.Fprintf(&out, lineRenamed, filepath.ToSlash(strings.TrimPrefix(path, dir+string(filepath.Separator))), strings.TrimSpace(line))
			}
		}
	}
	golden.Check(t, renamedGolden, out.String())
}
