package session_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	dependentsProject = "testdata/dependents"
	dependentsGolden  = "testdata/dependents.txt"
	dependentLine     = "\t%s by %s"
	dependentMaybe    = ": %v"
	dependentRuns     = ", which something outside runs"
	dependentStops    = "\tgoing on from files only: %s"
	errNotDependent   = "%s uses %s, but Graph.Dependents does not have it"
	errNamed          = "%s names %v and not %v"
)

func everyCode(session.Code) bool { return true }

func TestWhatNeedsAFile(t *testing.T) {
	root, s := openAt(t, dependentsProject, analyzer.Configure(analyzer.DefaultLevel))
	g := s.Graph()
	var lines []string
	for _, path := range s.Files() {
		found, err := g.Dependents(t.Context(), everyCode, path)
		if err != nil {
			t.Fatal(err)
		}
		for i, d := range found {
			if d.By == i {
				line := path
				if d.Outside {
					line += dependentRuns
				}
				lines = append(lines, line)
				continue
			}
			line := fmt.Sprintf(dependentLine, codeText(d.Code), codeText(found[d.By].Code))
			if d.Why != 0 {
				line += fmt.Sprintf(dependentMaybe, d.Why)
			}
			lines = append(lines, line)
		}
		near, err := g.Dependents(t.Context(), func(c session.Code) bool { return c.Symbol == session.Symbol{} }, path)
		if err != nil {
			t.Fatal(err)
		}
		var codes []string
		for _, d := range near {
			codes = append(codes, codeText(d.Code))
		}
		lines = append(lines, fmt.Sprintf(dependentStops, strings.Join(codes, effectSeparator)))
	}
	golden.Check(t, dependentsGolden, fromRoot(strings.Join(lines, token.TextNewline), root, s))
}

func TestDependentsHaveAllThatUses(t *testing.T) {
	for _, dir := range [...]string{dependentsProject, graphProject} {
		_, s := openAt(t, dir, analyzer.Configure(analyzer.DefaultLevel))
		g := s.Graph()
		for _, path := range s.Files() {
			found, err := g.Dependents(t.Context(), everyCode, path)
			if err != nil {
				t.Fatal(err)
			}
			users, err := g.To(t.Context(), session.Limit{ByName: true}, g.In(path)...)
			if err != nil {
				t.Fatal(err)
			}
			has := func(code session.Code) bool {
				return slices.ContainsFunc(found, func(d session.Dependent) bool { return d.Path == code.Path })
			}
			for _, step := range users.Steps {
				if !has(step.Code) {
					t.Errorf(errNotDependent, codeText(step.Code), path)
				}
			}
			for _, open := range users.Open {
				if !has(open.From) {
					t.Errorf(errNotDependent, codeText(open.From), path)
				}
			}
		}
	}
}

func TestSymbolsAreNamedAsTheyAreWritten(t *testing.T) {
	for _, dir := range [...]string{dependentsProject, graphProject} {
		_, s := openAt(t, dir, analyzer.Configure(analyzer.DefaultLevel))
		g := s.Graph()
		for _, path := range s.Files() {
			for _, code := range g.In(path) {
				if code.Symbol == (session.Symbol{}) {
					continue
				}
				s.Read(func(in session.Declarations) {
					if found := session.Named(in, code.Symbol.Qualified()); !slices.Contains(found, code.Symbol) {
						t.Errorf(errNamed, code.Symbol.Qualified(), found, code.Symbol)
					}
				})
			}
		}
	}
}
