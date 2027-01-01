package session_test

import (
	"sync/atomic"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/session"
)

const (
	errAnalysed       = "%d declarations were analysed by %s"
	componentsProject = "../plugins/laravel/testdata/named"
	mentioningOf      = 4
	errRendering      = "%d of %d files were parsed to tell who renders %d names"
	askedWhoNeeds     = "Graph.Dependents"
	askedCodeAt       = "Session.CodeAt"
)

// analysing counts the declarations that are analysed.
type analysing struct{ atomic.Int64 }

func (a *analysing) CheckDeclaration(analyzer.Declaration) { a.Add(1) }

func openAnalysing(t *testing.T, dir string, with ...plugins.Plugin) (*session.Session, *analysing) {
	t.Helper()
	count := &analysing{}
	s, err := session.Open(locatedAt(t, dir), analyzer.Configure(analyzer.DefaultLevel), append(with, plugins.Library(pluginName, func(*codex.Codebase) analyzer.Extender {
		return func(*codex.Codebase) analyzer.Extensions {
			return analyzer.Extensions{Declarations: []analyzer.DeclarationExtension{count}}
		}
	}))...)
	if err != nil {
		t.Fatal(err)
	}
	return s, count
}

// TestQuestionsAboutWhatIsWrittenAnalyseNothing asks what the text and the declarations of the files answer.
func TestQuestionsAboutWhatIsWrittenAnalyseNothing(t *testing.T) {
	s, count := openAnalysing(t, dependentsProject)
	g, paths := s.Graph(), s.Files()
	if _, err := g.Calls(t.Context()); err != nil {
		t.Fatal(err)
	}
	if count.Swap(0) == 0 {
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
		if analysed := count.Swap(0); analysed > 0 {
			t.Errorf(errAnalysed, analysed, name)
		}
	}
}

// TestUsesOfComponentsAnalyseWhatMentionsThem looks for components that only templates use.
func TestUsesOfComponentsAnalyseWhatMentionsThem(t *testing.T) {
	s, count := openAnalysing(t, componentsProject, all.Plugins()...)
	found, err := s.Names(naming.Component)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Check(t.Context(), func(string, string, []analyzer.Issue) {}); err != nil {
		t.Fatal(err)
	}
	whole, used := count.Swap(0), 0
	for _, name := range found {
		uses, err := s.NameUses(t.Context(), name.NameKey)
		if err != nil {
			t.Fatal(err)
		}
		used += len(uses)
		if analysed := count.Swap(0); analysed > whole/mentioningOf {
			t.Errorf(errAnalysed, analysed, name.Text)
		}
	}
	if used == 0 {
		t.Error(found)
	}
}

// TestRenderersAreKnownFromTheFirstReading parses no file another time to tell which render a template.
func TestRenderersAreKnownFromTheFirstReading(t *testing.T) {
	s, _ := openAnalysing(t, componentsProject, all.Plugins()...)
	if parsed, rendered := session.ParsedForRenderers(s); parsed > 0 || rendered == 0 {
		t.Errorf(errRendering, parsed, len(s.Files()), rendered)
	}
}
