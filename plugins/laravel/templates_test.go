package laravel_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/refactor"
	"github.com/stubbedev/phpkit/token"
)

const (
	templateFile    = "resources/views/shop/list.blade.php"
	templateGolden  = "testdata/template.txt"
	componentFile   = "resources/views/components/panel.blade.php"
	componentGolden = "testdata/component.txt"
	memberTyped     = "->ti"
	memberOther     = "->title }} {{ $other"
	memberName      = "title"
	memberRenamed   = "heading"
	lineIssue       = "%d: %s %q\n"
	lineCompletion  = "completes %s: %s\n"
	lineTemplate    = "renamed %s\n"
	errChanges      = "%s offers %d changes in a template"
)

func TestTemplates(t *testing.T) {
	dir, s := namingtest.Open(t, namedApp, laravel.Plugin())
	path := filepath.Join(dir, filepath.FromSlash(templateFile))
	seen, err := s.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	line := func(at ast.Span) int { return 1 + strings.Count(seen.Src[:at.Start], token.TextNewline) }
	var out strings.Builder
	for _, e := range seen.Tree.Errors {
		fmt.Fprintf(&out, lineIssue, line(e.Span), e.Message, e.Text(seen.Src))
	}
	for _, issue := range seen.Issues() {
		fmt.Fprintf(&out, lineIssue, line(issue.Span), issue.Message(), issue.Span.Text(seen.Src))
		if found := fixes.For(s, path, seen, issue); len(found) > 0 {
			t.Errorf(errChanges, issue.Code, len(found))
		}
	}
	at := uint32(strings.LastIndex(seen.Src, memberTyped) + len(memberTyped))
	if found := refactor.At(s, path, seen, ast.Span{Start: at, End: at}); len(found) > 0 {
		t.Errorf(errChanges, path, len(found))
	}
	found, err := s.CompletionsAt(path, at, memberName[:2])
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range found {
		fmt.Fprintf(&out, lineCompletion, c.Symbol.Name, c.Type)
	}
	of, err := s.SymbolsAt(path, uint32(strings.Index(seen.Src, memberOther)+len(token.TextObjectOperator)))
	if err != nil {
		t.Fatal(err)
	}
	renaming, err := s.Rename(context.Background(), memberRenamed, of...)
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := renaming.Edits[path].Apply(seen.Src)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(renamed) {
		if strings.Contains(line, memberRenamed) {
			fmt.Fprintf(&out, lineTemplate, strings.TrimSpace(line))
		}
	}
	golden.Check(t, templateGolden, out.String())
}

// TestComponents has the variables that Laravel gives a component.
func TestComponents(t *testing.T) {
	dir, s := namingtest.Open(t, namedApp, laravel.Plugin())
	seen, err := s.Inspect(filepath.Join(dir, filepath.FromSlash(componentFile)))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, issue := range seen.Issues() {
		fmt.Fprintf(&out, lineIssue, 1+strings.Count(seen.Src[:issue.Span.Start], token.TextNewline), issue.Message(), issue.Span.Text(seen.Src))
	}
	golden.Check(t, componentGolden, out.String())
}
