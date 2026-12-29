package session_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/session"
)

const (
	linkToProject = "linked"
	errLinkedSet  = "setting %s through a link: %v, files %q, want %q"
	errLinked     = "through a link:\n%s\nwant:\n%s"
)

func TestAProjectBehindALinkIsReadOnce(t *testing.T) {
	direct, s := openUntyped(t, inferringConfig())
	want, files := reportFrom(t, direct, s), s.Files()
	linked := direct
	linked.Dir = filepath.Join(t.TempDir(), linkToProject)
	if err := os.Symlink(direct.Dir, linked.Dir); err != nil {
		t.Fatal(err)
	}
	behind, err := session.Open(linked, inferringConfig())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		through := filepath.Join(linked.Dir, path[len(direct.Dir):])
		if _, err := behind.Set(through, string(src)); err != nil || !slices.Equal(behind.Files(), files) {
			t.Fatalf(errLinkedSet, through, err, behind.Files(), files)
		}
		if _, err := behind.Inspect(through); err != nil {
			t.Error(err)
		}
	}
	if got := reportFrom(t, direct, behind); got != want {
		t.Errorf(errLinked, got, want)
	}
}
