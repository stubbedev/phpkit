package session_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
)

const (
	storedIdentity   = "made for a test"
	otherIdentity    = "made for another"
	unresolvedText   = "%v %d %s %v %d %v"
	errStoredDiffers = "%s: a stored project has\n%s\nand the project\n%s"
	errStoredTaken   = "a state that is %s was opened: %v"
	stateDamaged     = "damaged"
	stateCut         = "cut off"
	stateLonger      = "longer"
	stateForeign     = "of another identity"
	stateBare        = "that has no graph"
	damagedPlaces    = 40
	storedTimes      = 4
)

// answering is what a project that is read and one that is stored have in common.
type answering interface {
	In(path string) []session.Code
	To(ctx context.Context, limit session.Limit, of ...session.Code) (session.Callers, error)
}

func usesTexts(t *testing.T, of answering, path string) []string {
	t.Helper()
	found, err := of.To(t.Context(), session.Limit{ByName: true}, of.In(path)...)
	if err != nil {
		t.Fatal(err)
	}
	lines := arrivalTexts(found.Arrivals())
	for _, step := range found.Steps {
		lines = append(lines, fmt.Sprint(step))
	}
	for open := range found.Open() {
		lines = append(lines, fmt.Sprintf(unresolvedText, open.From, open.To, open.Path, open.Span, open.Node, open.Use))
	}
	slices.Sort(lines)
	return lines
}

func opened(root project.Root, state []byte, identity string) (*session.Stored, error) {
	autoload, err := root.Autoload()
	if err != nil {
		return nil, err
	}
	return session.OpenStored(state, identity, root.Host.FS, autoload, root.Version)
}

// TestStoredProjectsAnswerAlike compares what a stored project tells of all code with what the project itself does.
func TestStoredProjectsAnswerAlike(t *testing.T) {
	inEachProject(t, func(t *testing.T, root project.Root, s *session.Session) {
		var state bytes.Buffer
		g := s.Graph()
		if err := g.Store(t.Context(), &state, storedIdentity); err != nil {
			t.Fatal(err)
		}
		stored, err := opened(root, state.Bytes(), storedIdentity)
		if err != nil {
			t.Fatal(err)
		}
		files := s.Files()
		if !slices.Equal(files, stored.Files()) {
			t.Errorf(errStoredDiffers, root.Dir, only(stored.Files(), files), only(files, stored.Files()))
		}
		for _, path := range files {
			checkLines(t, stored, path)
			if live, held := usesTexts(t, g, path), usesTexts(t, stored, path); !slices.Equal(live, held) {
				t.Errorf(errStoredDiffers, path, only(held, live), only(live, held))
			}
			for _, code := range g.In(path) {
				live, isLive := s.Whole(code.Symbol)
				held, isHeld := stored.Whole(code.Symbol)
				if live != held || isLive != isHeld {
					t.Errorf(errStoredDiffers, path, fmt.Sprint(held), fmt.Sprint(live))
				}
			}
		}
	})
}

// TestProjectsAreStoredWhileTheyAnswer stores projects in which nothing was looked up yet while their files are analysed, for the race
// detector.
func TestProjectsAreStoredWhileTheyAnswer(t *testing.T) {
	inEachProject(t, func(t *testing.T, root project.Root, _ *session.Session) {
		cfg := analyzer.Configure(analyzer.DefaultLevel)
		s, err := session.Open(root, cfg, all.Plugins()...)
		if err != nil {
			t.Fatal(err)
		}
		var state bytes.Buffer
		stored := make(chan error)
		go func() {
			for range storedTimes {
				state.Reset()
				if err := s.Store(&state, storedIdentity); err != nil {
					stored <- err
					return
				}
			}
			stored <- nil
		}()
		if err := session.Check(t.Context(), s, func(_, _ string, issues []analyzer.Issue) int { return len(issues) }, func(string, int) {}); err != nil {
			t.Error(err)
		}
		if err := <-stored; err != nil {
			t.Fatal(err)
		}
		if _, err := session.Reopen(state.Bytes(), storedIdentity, nil, nil, root, cfg, all.Plugins()...); err != nil {
			t.Error(err)
		}
	})
}

func TestStoredStatesAreRefused(t *testing.T) {
	root, s := openAt(t, graphProject, analyzer.Configure(analyzer.DefaultLevel))
	var state bytes.Buffer
	if err := s.Graph().Store(t.Context(), &state, storedIdentity); err != nil {
		t.Fatal(err)
	}
	whole := state.Bytes()
	if err := session.CheckStored(whole); err != nil {
		t.Fatal(err)
	}
	refused := func(state []byte, identity, what string) {
		t.Helper()
		if _, err := session.Reopen(state, identity, nil, nil, root, analyzer.Configure(analyzer.DefaultLevel)); !errors.Is(err, session.ErrNotStored) {
			t.Errorf(errStoredTaken, what, err)
		}
		if _, err := opened(root, state, identity); !errors.Is(err, session.ErrNotStored) {
			t.Errorf(errStoredTaken, what, err)
		}
	}
	refused(whole, otherIdentity, stateForeign)
	var bare bytes.Buffer
	if err := s.Store(&bare, storedIdentity); err != nil {
		t.Fatal(err)
	}
	if _, err := opened(root, bare.Bytes(), storedIdentity); !errors.Is(err, session.ErrNotStored) {
		t.Errorf(errStoredTaken, stateBare, err)
	}
	refused(append(bytes.Clone(whole), whole[:8]...), storedIdentity, stateLonger)
	for at := 0; at < len(whole); at += len(whole)/damagedPlaces + 1 {
		refused(whole[:at/8*8], storedIdentity, stateCut)
		damaged := bytes.Clone(whole)
		damaged[at] ^= 1
		if err := session.CheckStored(damaged); !errors.Is(err, session.ErrNotStored) {
			t.Errorf(errStoredTaken, stateDamaged, err)
		}
	}
}
