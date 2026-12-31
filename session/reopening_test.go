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
	mostReopenedFiles  = 3
	errReopenedDiffers = "%s: the reopened project has\n%s\nand one that is opened has\n%s"
	msgReopened        = "%d changes were taken in and %d were not"
	errReopening       = "%s: %v"
)

// reopening keeps a project on the disk while files of it change.
type reopening struct {
	*testing.T
	root  project.Root
	state string
	// reopened and outdated count the changes that a state could take in and those that it could not.
	reopened, outdated int
}

func (r *reopening) store(g *session.Graph) {
	r.Helper()
	next := r.state + stateFile
	f, err := os.Create(next)
	if err != nil {
		r.Fatal(err)
	}
	if err := errors.Join(g.Store(r.Context(), f, storedIdentity), f.Close(), os.Rename(next, r.state)); err != nil {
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
	made := fresh.Graph()
	want, err := session.GraphText(r.Context(), made)
	if err != nil {
		r.Fatal(what, err)
	}
	_, g, err := session.Reopen(data.Bytes(), storedIdentity, paths, r.root, cfg, all.Plugins()...)
	if errors.Is(err, session.ErrOutdated) {
		r.outdated++
		r.store(made)
		return
	}
	r.reopened++
	if err != nil {
		r.Fatalf(errReopening, what, err)
	}
	got, err := session.GraphText(r.Context(), g)
	if err != nil {
		r.Fatal(what, err)
	}
	if !slices.Equal(got, want) {
		r.Errorf(errReopenedDiffers, what, only(got, want), only(want, got))
	}
	r.store(g)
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
		r := reopening{T: t, root: root, state: filepath.Join(t.TempDir(), stateFile)}
		r.store(s.Graph())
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
			name := fmt.Sprint(fromRoot(path, root, s))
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
