package session_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
)

const (
	stateFile          = "state"
	mostReopenedFiles  = 4
	errReopenedDiffers = "%s: the reopened project has\n%s\nand one that is opened has\n%s"
	msgReopened        = "%d changes were taken in and %d were not"
	errIssuesLeft      = "%s: %s has other issues, and is not among the files that changed:\n%s\nbefore\n%s"
	errReopening       = "%s: %v"
)

// reopening keeps a project on the disk while files of it change.
type reopening struct {
	*testing.T
	root project.Root
	// state is the last of the states in dir.
	dir, state string
	states     int
	// issues are those of each file when the state was made.
	issues map[string][]string
	// bare tells that the state has no graph.
	bare bool
	// reopened and outdated count the changes that a state could take in and those that it could not.
	reopened, outdated int
}

// found analyses all files, and gives what is found in each.
func (r *reopening) found(s *session.Session) map[string][]string {
	r.Helper()
	found := map[string][]string{}
	if err := s.Check(r.Context(), func(path, _ string, issues []analyzer.Issue) {
		texts := make([]string, len(issues))
		for i := range issues {
			texts[i] = fmt.Sprint(issues[i].Focus(), issues[i].Severity, issues[i].Code, issues[i].Message())
		}
		found[path] = texts
	}); err != nil {
		r.Fatal(err)
	}
	return found
}

// store keeps the project, and each other time only its session. Windows lets nothing take the place of the last state
// while that is read.
func (r *reopening) store(s *session.Session, g *session.Graph) {
	r.Helper()
	r.bare = !r.bare
	r.states++
	r.state = filepath.Join(r.dir, fmt.Sprint(stateFile, r.states))
	f, err := os.Create(r.state)
	if err != nil {
		r.Fatal(err)
	}
	if r.bare {
		err = s.Store(f, storedIdentity)
	} else {
		err = g.Store(r.Context(), f, storedIdentity)
	}
	if err := errors.Join(err, f.Close()); err != nil {
		r.Fatal(err)
	}
}

// changed reopens the project, compares it with one that is opened, and keeps it as it is then.
func (r *reopening) changed(what string, paths ...string) {
	r.Helper()
	data, err := memory.OpenConstFile(r.state)
	if err != nil {
		r.Fatal(err)
	}
	defer func() {
		if err := data.Close(); err != nil {
			r.Error(err)
		}
	}()
	cfg := analyzer.Configure(analyzer.MaxLevel)
	fresh, err := session.Open(r.root, cfg, all.Plugins()...)
	if err != nil {
		return
	}
	was, now := r.issues, r.found(fresh)
	r.issues = now
	graph := fresh.Graph()
	want, err := session.GraphText(r.Context(), graph)
	if err != nil {
		r.Fatal(what, err)
	}
	made, err := session.Reopen(data.Bytes(), storedIdentity, paths, r.root, cfg, all.Plugins()...)
	if errors.Is(err, session.ErrOutdated) {
		r.outdated++
		r.store(fresh, graph)
		return
	}
	r.reopened++
	if err != nil {
		r.Fatalf(errReopening, what, err)
	}
	for path, issues := range now {
		if !slices.Contains(made.Change.Files, path) && !slices.Equal(issues, was[path]) {
			r.Errorf(errIssuesLeft, what, path, only(issues, was[path]), only(was[path], issues))
		}
	}
	for _, path := range made.Change.Files {
		if err := made.Session.Issues(path, func(string, []analyzer.Issue) {}); err != nil {
			r.Fatal(what, err)
		}
	}
	got, err := session.GraphText(r.Context(), made.Graph)
	if err != nil {
		r.Fatal(what, err)
	}
	if !slices.Equal(got, want) {
		r.Errorf(errReopenedDiffers, what, only(got, want), only(want, got))
	}
	r.store(made.Session, made.Graph)
}

// TestReopenedProjectsTakeInChanges edits, removes and adds files of a project that is on the disk between two runs.
func TestReopenedProjectsTakeInChanges(t *testing.T) {
	inEachProject(t, func(t *testing.T, was project.Root, _ *session.Session) {
		dir := filepath.Join(t.TempDir(), filepath.Base(was.Dir))
		if err := os.CopyFS(dir, os.DirFS(was.Dir)); err != nil {
			t.Fatal(err)
		}
		root := locatedAt(t, dir)
		s, err := session.Open(root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
		if err != nil {
			t.Skip(err)
		}
		r := reopening{T: t, root: root, dir: t.TempDir()}
		r.issues = r.found(s)
		r.store(s, s.Graph())
		files := s.Files()
		for at := 0; at < len(files); at += max(1, len(files)/mostReopenedFiles) {
			path := files[at]
			src, err := os.ReadFile(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			name := fromRoot(path, root, s)
			write := func(src string) {
				if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if versions := renamed(s, path, string(src)); len(versions) > 0 {
				write(versions[len(versions)-1])
				r.changed(editRenames+name, path)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			r.changed(editRemoves+name, path, filepath.Dir(path))
			write(string(src))
			r.changed(editAdds+name, path, filepath.Dir(path))
		}
		t.Logf(msgReopened, r.reopened, r.outdated)
	})
}
