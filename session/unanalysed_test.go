package session_test

import (
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/countingtest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/session"
)

const (
	errAnalysed       = "%d files were analysed by %s"
	componentsProject = "../plugins/laravel/testdata/named"
	mentioningOf      = 4
	errRendering      = "%d of %d files were parsed to tell who renders %d names"
	askedWhoNeeds     = "Graph.Dependents"
	askedCodeAt       = "Session.CodeAt"
)

func openCounting(t *testing.T, dir string, with ...plugins.Plugin) (*session.Session, *countingtest.Analyses) {
	t.Helper()
	var analyses countingtest.Analyses
	s, err := session.Open(locatedAt(t, dir), analyzer.Configure(analyzer.DefaultLevel), append(with, analyses.Plugin())...)
	if err != nil {
		t.Fatal(err)
	}
	return s, &analyses
}

// TestQuestionsAboutWhatIsWrittenAnalyseNothing asks what the text and the declarations of the files answer.
func TestQuestionsAboutWhatIsWrittenAnalyseNothing(t *testing.T) {
	s, analyses := openCounting(t, dependentsProject)
	g, paths := s.Graph(), s.Files()
	if _, err := g.Calls(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(analyses.Taken()) == 0 {
		t.Fatal(t.Name())
	}
	for name, ask := range map[string]func() error{
		askedWhoNeeds: func() error {
			_, err := g.Dependents(t.Context(), everyCode, paths...)
			return err
		},
		askedCodeAt: func() error {
			_, err := s.CodeAt(paths[0], 0)
			return err
		},
	} {
		if err := ask(); err != nil {
			t.Fatal(err)
		}
		if analysed := len(analyses.Taken()); analysed > 0 {
			t.Errorf(errAnalysed, analysed, name)
		}
	}
}

// TestUsesOfComponentsAnalyseWhatMentionsThem looks for components that only templates use.
func TestUsesOfComponentsAnalyseWhatMentionsThem(t *testing.T) {
	s, analyses := openCounting(t, componentsProject, all.Plugins()...)
	found, err := s.Names(naming.Component)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Check(t.Context(), s, func(string, string, []analyzer.Issue) struct{} { return struct{}{} }, func(string, struct{}) {}); err != nil {
		t.Fatal(err)
	}
	whole, used := len(analyses.Taken()), 0
	for _, name := range found {
		uses, err := s.NameUses(t.Context(), name.NameKey)
		if err != nil {
			t.Fatal(err)
		}
		used += len(uses)
		if analysed := len(analyses.Taken()); analysed > whole/mentioningOf {
			t.Errorf(errAnalysed, analysed, name.Text)
		}
	}
	if used == 0 {
		t.Error(found)
	}
}

// TestRenderersAreKnownFromTheFirstReading parses no file another time to tell which render a template.
func TestRenderersAreKnownFromTheFirstReading(t *testing.T) {
	s, _ := openCounting(t, componentsProject, all.Plugins()...)
	if parsed, rendered := session.ParsedForRenderers(s); parsed > 0 || rendered == 0 {
		t.Errorf(errRendering, parsed, len(s.Files()), rendered)
	}
}
