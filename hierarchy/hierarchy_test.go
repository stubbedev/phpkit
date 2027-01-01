package hierarchy_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hierarchy"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/countingtest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir      = "testdata/project"
	classesGolden   = "testdata/classes.txt"
	callsGolden     = "testdata/calls.txt"
	lineOf          = "%s\n"
	lineClass       = "  %s %s\n"
	directionAbove  = "above"
	directionUnder  = "under"
	directionCaller = "called by"
	directionCalled = "calls"
	lineCalls       = "  %s %s in %s:"
	linePlace       = " %d %s"
)

func opened(t *testing.T, use ...plugins.Plugin) *session.Session {
	t.Helper()
	dir, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}, analyzer.Configure(analyzer.MaxLevel), use...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestClasses(t *testing.T) {
	var out strings.Builder
	opened(t).Read(func(in session.Declarations) {
		for file := range in.Files() {
			if (session.Location{Path: file.Path()}).Builtin() {
				continue
			}
			for k := range file.Classes() {
				fmt.Fprintf(&out, lineOf, k.Name())
				for _, of := range hierarchy.Above(in, k.Name()) {
					fmt.Fprintf(&out, lineClass, directionAbove, of.Name)
				}
				for _, of := range hierarchy.Under(in, k.Name()) {
					fmt.Fprintf(&out, lineClass, directionUnder, of.Name)
				}
			}
		}
	})
	golden.Check(t, classesGolden, out.String())
}

func TestCalls(t *testing.T) {
	s := opened(t)
	var out strings.Builder
	write := func(direction string, all []hierarchy.Calls) {
		for _, calls := range all {
			fmt.Fprintf(&out, lineCalls, direction, analyzer.Callee{Class: calls.Of.Class, Name: calls.Of.Name}, filepath.Base(calls.Path))
			src, err := s.Source(calls.Path)
			if err != nil {
				t.Fatal(err)
			}
			for _, at := range calls.At {
				line, _ := ast.NewLines(src).Position(at.Start)
				fmt.Fprintf(&out, linePlace, line+1, at.Text(src))
			}
			out.WriteString(token.TextNewline)
		}
	}
	for _, of := range functions(t, s) {
		fmt.Fprintf(&out, lineOf, analyzer.Callee{Class: of.Class, Name: of.Name})
		callers, err := hierarchy.Callers(t.Context(), s, session.SearchEvery, of)
		if err != nil {
			t.Fatal(err)
		}
		write(directionCaller, callers)
		called, err := hierarchy.Called(s, of)
		if err != nil {
			t.Fatal(err)
		}
		write(directionCalled, called)
	}
	golden.Check(t, callsGolden, out.String())
}

func TestCallersAnalyseEachFileOnce(t *testing.T) {
	var analyses countingtest.Analyses
	s := opened(t, analyses.Plugin())
	all := functions(t, s)
	analyses.Taken()
	for _, of := range all {
		if _, err := hierarchy.Callers(t.Context(), s, session.SearchEvery, of); err != nil {
			t.Fatal(err)
		}
		analyses.AtMost(t, 1)
	}
}

func functions(t *testing.T, s *session.Session) (all []session.Symbol) {
	t.Helper()
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		for k := range seen.Scan.Classes() {
			for m := range k.Members(codex.Unnoted{}) {
				if m.Kind() == symbols.Method {
					all = append(all, session.SymbolOf(k, m))
				}
			}
		}
		for f := range seen.Scan.Functions() {
			all = append(all, session.SymbolOf(codex.ClassLike{}, f))
		}
	}
	return all
}
