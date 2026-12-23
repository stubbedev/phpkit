package codex_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
)

func TestMembersResolveConcurrently(t *testing.T) {
	want, files := codextest.Load(t, projectDir)
	got, _ := codextest.Load(t, projectDir)
	var askers sync.WaitGroup
	for range 4 {
		askers.Go(func() {
			for _, f := range files {
				for c := range f.Scan.Classes() {
					k, _ := got.Class(c.Name())
					expected, _ := want.Class(c.Name())
					if !slices.Equal(memberNames(k), memberNames(expected)) {
						t.Error(c.Name())
					}
				}
			}
		})
	}
	askers.Wait()
}

func memberNames(k codex.Class) []string {
	var names []string
	for look := range k.Members() {
		names = append(names, look.Declaring().Name(), look.Name())
	}
	return names
}
