package gherkin_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/gherkin"
	"github.com/stubbedev/phpkit/internal/golden"
)

const (
	features     = "testdata/*.feature"
	goldenSuffix = ".txt"
	languageLine = "language %s\n"
	headingLine  = "%s %q at %s%s\n"
	scenarioLine = "%s %q in %d at %s%s\n"
	stepLine     = "  %s %q at %s\n"
	rowLine      = "  row at %s%s\n"
	tagForm      = " @%s"
	spanForm     = "%d:%d-%d:%d"
	wordFeature  = "feature"
	wordRule     = "rule"
	wordBefore   = "background"
	wordScenario = "scenario"
	wordOutline  = "outline"
	countsLine   = "  counts%s\n"
	errNone      = "nothing matches %s"
)

func rendered(src string) string {
	d := gherkin.Parse(src)
	lines := ast.NewLines(src)
	at := func(span ast.Span) string {
		line, column := lines.Position(span.Start)
		endLine, endColumn := lines.Position(span.End)
		return fmt.Sprintf(spanForm, line+1, column+1, endLine+1, endColumn+1)
	}
	var b strings.Builder
	tagged := func(r gherkin.Range) string {
		var tags strings.Builder
		for _, tag := range d.Tags[r.From:r.To] {
			fmt.Fprintf(&tags, tagForm, tag.Name)
		}
		return tags.String()
	}
	steps := func(r gherkin.Range) {
		for _, step := range d.Steps[r.From:r.To] {
			fmt.Fprintf(&b, stepLine, step.Kind, step.Text, at(step.Span))
		}
	}
	fmt.Fprintf(&b, languageLine, d.Language)
	fmt.Fprintf(&b, headingLine, wordFeature, d.Feature.Title, at(d.Feature.Span), tagged(d.Feature.Tags))
	for _, rule := range d.Rules {
		fmt.Fprintf(&b, headingLine, wordRule, rule.Title, at(rule.Span), tagged(rule.Tags))
	}
	for _, before := range d.Backgrounds {
		fmt.Fprintf(&b, scenarioLine, wordBefore, before.Title, before.Rule, at(before.Span), tagged(before.Tags))
		steps(before.Steps)
	}
	for _, s := range d.Scenarios {
		kind := wordScenario
		if s.Outline {
			kind = wordOutline
		}
		fmt.Fprintf(&b, scenarioLine, kind, s.Title, s.Rule, at(s.Span), tagged(s.Tags))
		var counts strings.Builder
		for tag := range d.TagsOf(s) {
			fmt.Fprintf(&counts, tagForm, tag.Name)
		}
		fmt.Fprintf(&b, countsLine, counts.String())
		steps(s.Steps)
		for _, row := range d.Rows[s.Rows.From:s.Rows.To] {
			fmt.Fprintf(&b, rowLine, at(row.Span), tagged(row.Tags))
		}
	}
	return b.String()
}

func TestParse(t *testing.T) {
	paths, err := filepath.Glob(features)
	if err != nil || len(paths) == 0 {
		t.Fatalf(errNone, features)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			golden.Check(t, strings.TrimSuffix(path, filepath.Ext(path))+goldenSuffix, rendered(string(src)))
		})
	}
}
