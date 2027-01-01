package session_test

import (
	"sync/atomic"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/session"
)

const (
	errAnalysed   = "%d declarations were analysed by %s"
	askedWhoNeeds = "Graph.Dependents"
	askedCodeAt   = "Session.CodeAt"
)

// analysing counts the declarations that are analysed.
type analysing struct{ atomic.Int64 }

func (a *analysing) CheckDeclaration(analyzer.Declaration) { a.Add(1) }

func openAnalysing(t *testing.T, dir string) (*session.Session, *analysing) {
	t.Helper()
	count := &analysing{}
	s, err := session.Open(locatedAt(t, dir), analyzer.Configure(analyzer.DefaultLevel), plugins.Library(pluginName, func(*codex.Codebase) analyzer.Extender {
		return func(*codex.Codebase) analyzer.Extensions {
			return analyzer.Extensions{Declarations: []analyzer.DeclarationExtension{count}}
		}
	}))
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
