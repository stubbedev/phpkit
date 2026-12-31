package laravel_test

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/refactor"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	templateFile    = "resources/views/shop/list.blade.php"
	templateGolden  = "testdata/template.txt"
	componentFile   = "resources/views/components/panel.blade.php"
	componentGolden = "testdata/component.txt"
	pageFile        = "resources/views/shop/page.blade.php"
	pageGolden      = "testdata/page.txt"
	partFile        = "resources/views/shop/part.blade.php"
	partGolden      = "testdata/part.txt"
	mailFile        = "resources/views/shop/mail.blade.php"
	badgeFile       = "resources/views/components/badge.blade.php"
	badgeGolden     = "testdata/badge.txt"
	mailGolden      = "testdata/mail.txt"
	alertFile       = "resources/views/components/alert.blade.php"
	alertGolden     = "testdata/alert.txt"
	shippedFile     = "resources/views/shop/shipped.blade.php"
	shippedGolden   = "testdata/shipped.txt"
	previewFile     = "resources/views/shop/preview.blade.php"
	previewGolden   = "testdata/preview.txt"
	boxFile         = "resources/extra/box.blade.php"
	boxGolden       = "testdata/box.txt"
	cardFile        = "modules/views/components/card/card.blade.php"
	cardGolden      = "testdata/card.txt"
	startFile       = "modules/views/start.blade.php"
	startGolden     = "testdata/start.txt"
	totalFile       = "resources/views/vendor/shop/total.blade.php"
	totalGolden     = "testdata/total.txt"
	stockFile       = "resources/views/shop/stock.blade.php"
	stockGolden     = "testdata/stock.txt"
	awareFile       = "resources/views/components/part.blade.php"
	awareGolden     = "testdata/aware.txt"
	counterFile     = "resources/views/livewire/counter.blade.php"
	counterGolden   = "testdata/counter.txt"

	unrenderedFile   = "resources/views/livewire/order-badge.blade.php"
	unrenderedGolden = "testdata/unrendered.txt"
	rendererFile     = "app/Pages.php"
	passedGolden     = "testdata/passed.txt"
	traitFile        = "app/View/Components/Framed.php"
	ownedGolden      = "testdata/owned.txt"
	ownedBefore      = "?Product $framed = null"
	ownedAfter       = "int $framed = 1"
	passedBefore     = "'many'"
	passedAfter      = "2.5"
	renderedBefore   = "View::make('shop.page'"
	renderedAfter    = "View::make('shop.part'"
	lineChanged      = "%s to %s, named %t:\n%s"
	memberTyped      = "->ti"
	memberOther      = "->title }} {{ $other"
	memberName       = "title"
	memberRenamed    = "heading"
	lineIssue        = "%d: %s %q\n"
	lineCompletion   = "completes %s: %s\n"
	lineTemplate     = "renamed %s\n"
	errChanges       = "%s offers %d changes in a template"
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
	renaming, err := s.Rename(context.Background(), session.SearchEvery, memberRenamed, of...)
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

// TestVariables has what is reported of the variables that Laravel gives a component, and of
// those that are passed to a template by what renders it.
func TestVariables(t *testing.T) {
	dir, s := namingtest.Open(t, namedApp, laravel.Plugin())
	for _, tt := range []struct{ template, golden string }{
		{componentFile, componentGolden},
		{pageFile, pageGolden},
		{partFile, partGolden},
		{mailFile, mailGolden},
		{badgeFile, badgeGolden},
		{alertFile, alertGolden},
		{shippedFile, shippedGolden},
		{previewFile, previewGolden},
		{counterFile, counterGolden},
		{unrenderedFile, unrenderedGolden},
		{stockFile, stockGolden},
		{awareFile, awareGolden},
		{boxFile, boxGolden},
		{cardFile, cardGolden},
		{startFile, startGolden},
		{totalFile, totalGolden},
	} {
		golden.Check(t, tt.golden, issuesOf(t, s, filepath.Join(dir, filepath.FromSlash(tt.template))))
	}
}

// TestPassedAnew passes something else to a template than before.
func TestPassedAnew(t *testing.T) {
	for _, tt := range []struct {
		template, by, golden string
		changes              []change
	}{
		{pageFile, rendererFile, passedGolden, []change{{passedBefore, passedAfter}, {renderedBefore, renderedAfter}, {renderedAfter, renderedBefore}}},
		{alertFile, traitFile, ownedGolden, []change{{ownedBefore, ownedAfter}}},
	} {
		dir, s := namingtest.Open(t, namedApp, laravel.Plugin())
		template, by := filepath.Join(dir, filepath.FromSlash(tt.template)), filepath.Join(dir, filepath.FromSlash(tt.by))
		issuesOf(t, s, template)
		src, err := s.Source(by)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		for _, c := range tt.changes {
			src = strings.ReplaceAll(src, c.from, c.to)
			changed, err := s.Set(by, src)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&out, lineChanged, c.from, c.to, slices.Contains(changed.Files, template), issuesOf(t, s, template))
		}
		golden.Check(t, tt.golden, out.String())
	}
}

type change struct{ from, to string }

func issuesOf(t *testing.T, s *session.Session, path string) string {
	t.Helper()
	seen, err := s.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, issue := range seen.Issues() {
		fmt.Fprintf(&out, lineIssue, 1+strings.Count(seen.Src[:issue.Span.Start], token.TextNewline), issue.Message(), issue.Span.Text(seen.Src))
	}
	return out.String()
}
