package session_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	searchCheck             = "Check"
	searchInspectAll        = "InspectAll"
	searchInspectAllUses    = "InspectAllUses"
	searchReferences        = "References"
	searchReferencesEach    = "ReferencesEach"
	searchInspectReferences = "InspectReferences"
	searchFrom              = "From"
	searchOrigins           = "Origins"
	searchReaches           = "Reaches"
	searchEffects           = "Effects"
	searchThrows            = "Throws"

	// looksGrow keeps the first stops close together, where the files are read.
	looksGrow = 32

	heldUp = 2 * time.Millisecond

	errStopped    = "%s stopped at look %d gives %v"
	errAfterStop  = "%s asked again after a stop at look %d gives\n%s\nwant\n%s"
	errNeverEnded = "%s was never stopped"
)

// keepsWhatItRead are the searches that go on with what they took in before they were stopped.
var keepsWhatItRead = map[string]bool{searchFrom: true, searchOrigins: true, searchReaches: true}

// stopping is a context that is canceled once it was looked at a number of times.
type stopping struct {
	context.Context
	left atomic.Int64
}

func stopAt(ctx context.Context, look int) *stopping {
	c := &stopping{Context: ctx}
	c.left.Store(int64(look))
	return c
}

func (c *stopping) Err() error {
	if c.left.Add(-1) < 0 {
		return context.Canceled
	}
	return nil
}

// stoppingLate is stopping where the one that finds it canceled is held up, so that others find it
// going on after that.
type stoppingLate struct {
	stopping
	canceled atomic.Bool
}

func stopLateAt(ctx context.Context, look int) *stoppingLate {
	c := &stoppingLate{}
	c.Context = ctx
	c.left.Store(int64(look))
	return c
}

func (c *stoppingLate) Err() error {
	if c.canceled.Load() {
		return context.Canceled
	}
	if c.left.Add(-1) != -1 {
		return nil
	}
	time.Sleep(heldUp)
	c.canceled.Store(true)
	return context.Canceled
}

type place struct {
	path string
	node ast.NodeID
}

type following func(context.Context, string, ast.NodeID, func(session.FlowStep) bool) (session.FlowWalk, error)

// farthest gives the place from which a walk goes through the most files.
func farthest(t *testing.T, ask following, from []place) (far place) {
	t.Helper()
	most := 0
	for _, at := range from {
		walk, err := ask(t.Context(), at.path, at.node, nil)
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]struct{}{}
		for _, step := range walk.Steps {
			files[step.Path] = struct{}{}
		}
		if len(files) > most {
			far, most = at, len(files)
		}
	}
	return far
}

// flowEnds gives what is handed to sink() and the literals of a project.
func flowEnds(t *testing.T, s *session.Session) (sinks, literals []place) {
	t.Helper()
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			if of, ok := sinkArgument(n, seen.Src); ok {
				sinks = append(sinks, place{path, of.ID()})
			}
			if n.Kind() == ast.KindLiteral {
				literals = append(literals, place{path, n.ID()})
			}
			return true
		})
	}
	return sinks, literals
}

type search func(context.Context) (string, error)

// searches gives all questions that go through the project, each time with a new graph and flow.
func searches(t *testing.T, s *session.Session) map[string]func() search {
	t.Helper()
	members := bodied(t, s)
	var entries []session.Code
	for _, path := range s.Files() {
		entries = append(entries, s.Graph().In(path)...)
	}
	sinks, literals := flowEnds(t, s)
	inspected := func(all func(context.Context, *session.Session, func(string, session.Inspection) string, func(string, string)) error) search {
		return func(ctx context.Context) (string, error) {
			var files []string
			err := all(ctx, s, func(path string, _ session.Inspection) string { return path }, func(_, path string) { files = append(files, path) })
			return strings.Join(files, separator), err
		}
	}
	followed := func(from []place, by func(*session.Flow) following) func() search {
		far := farthest(t, by(s.Flow()), from)
		return func() search {
			ask := by(s.Flow())
			return func(ctx context.Context) (string, error) {
				walk, err := ask(ctx, far.path, far.node, nil)
				return fmt.Sprint(walk), err
			}
		}
	}
	same := func(ask search) func() search { return func() search { return ask } }
	return map[string]func() search{
		searchCheck: same(func(ctx context.Context) (string, error) {
			var files []string
			err := session.Check(ctx, s, func(path, _ string, issues []analyzer.Issue) string { return fmt.Sprint(path, len(issues)) }, func(_, found string) { files = append(files, found) })
			return strings.Join(files, separator), err
		}),
		searchInspectAll:     same(inspected(session.InspectAll[string])),
		searchInspectAllUses: same(inspected(session.InspectAllUses[string])),
		searchReferences: same(func(ctx context.Context) (string, error) {
			found, err := s.References(ctx, session.SearchEvery, session.Symbol{Kind: session.SymbolFunction, Name: flowSink})
			return fmt.Sprint(found), err
		}),
		searchReferencesEach: same(func(ctx context.Context) (string, error) {
			found, err := s.ReferencesEach(ctx, session.SearchEvery, session.Symbol{Kind: session.SymbolFunction, Name: flowSink}, session.Symbol{Kind: session.SymbolClass, Name: flowSink})
			return fmt.Sprint(found), err
		}),
		searchInspectReferences: same(func(ctx context.Context) (string, error) {
			var files []string
			err := session.InspectReferences(ctx, s, session.SearchEvery, []session.Symbol{{Kind: session.SymbolFunction, Name: flowSink}}, func(path string, _ session.Inspection, found []session.Reference) string {
				return fmt.Sprint(path, found)
			}, func(_, found string) { files = append(files, found) })
			return strings.Join(files, separator), err
		}),
		searchFrom: func() search {
			graph := s.Graph()
			return askAll(entries, func(ctx context.Context, entry session.Code) (string, error) {
				walk, err := graph.From(ctx, entry)
				return fmt.Sprint(walk.Steps, walk.Open), err
			})
		},
		searchOrigins: followed(sinks, func(f *session.Flow) following { return f.Origins }),
		searchReaches: followed(literals, func(f *session.Flow) following { return f.Reaches }),
		searchEffects: same(askAll(members, func(ctx context.Context, m codex.Member) (string, error) {
			does, err := s.Effects(ctx, m)
			return fmt.Sprint(does), err
		})),
		// A session that knows what is thrown does not search for it.
		searchThrows: func() search {
			_, anew := openAt(t, flowsProject, analyzer.Configure(analyzer.DefaultLevel))
			return askAll(members, func(ctx context.Context, m codex.Member) (string, error) {
				classes, extent, err := anew.Throws(ctx, m)
				return fmt.Sprint(classes, extent), err
			})
		},
	}
}

// askAll asks about all of some things, one after the other.
func askAll[T any](of []T, ask func(context.Context, T) (string, error)) search {
	return func(ctx context.Context) (string, error) {
		told := make([]string, len(of))
		for i, one := range of {
			var err error
			if told[i], err = ask(ctx, one); err != nil {
				return token.TextNone, err
			}
		}
		return strings.Join(told, token.TextNewline), nil
	}
}

func TestStoppedSearchesCanBeAskedAgain(t *testing.T) {
	t.Parallel()
	open := func(t *testing.T) map[string]func() search {
		t.Helper()
		_, s := openAt(t, flowsProject, analyzer.Configure(analyzer.DefaultLevel))
		return searches(t, s)
	}
	for name := range open(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			anew := open(t)[name]
			want, err := anew()(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			checkStops(t, name, want, anew, func(look int) context.Context { return stopAt(t.Context(), look) })
			if keepsWhatItRead[name] {
				checkStops(t, name, want, anew, func(look int) context.Context { return stopLateAt(t.Context(), look) })
			}
		})
	}
}

func checkStops(t *testing.T, name, want string, anew func() search, stop func(look int) context.Context) {
	t.Helper()
	for look := 0; ; look += 1 + look*look/looksGrow {
		again := anew()
		if _, err := again(stop(look)); err == nil {
			if look == 0 {
				t.Errorf(errNeverEnded, name)
			}
			return
		} else if !errors.Is(err, context.Canceled) {
			t.Errorf(errStopped, name, look, err)
		}
		if got, err := again(t.Context()); err != nil || got != want {
			t.Errorf(errAfterStop, name, look, got, want)
		}
	}
}
