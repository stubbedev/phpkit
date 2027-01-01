package session_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/hostfstest"
	"github.com/stubbedev/phpkit/session"
)

const (
	bareProject = "testdata/bare"
	bareGolden  = "testdata/bare.txt"
	bareLine    = "%s: %s\n"
	bareError   = "%v, want %v"
)

func TestProjectWithoutComposer(t *testing.T) {
	root, s := openAt(t, bareProject, analyzer.Configure(analyzer.DefaultLevel))
	var out strings.Builder
	err := session.Check(t.Context(), s, func(path, _ string, issues []analyzer.Issue) string {
		var lines strings.Builder
		for _, i := range issues {
			fmt.Fprintf(&lines, bareLine, codextest.Rel(t, root.Dir, path), i.Message())
		}
		return lines.String()
	}, func(_, lines string) { out.WriteString(lines) })
	if err != nil {
		t.Fatal(err)
	}
	golden.Check(t, bareGolden, out.String())
	if _, err := composer.Load(root.Host, root.Dir); !errors.Is(err, composer.ErrNoManifest) {
		t.Errorf(bareError, err, composer.ErrNoManifest)
	}
	none := composertest.Host(t, hostfstest.FS(nil))
	if _, err := root.Autoload(); err != nil {
		t.Error(err)
	}
	if _, err := composer.Bare(none, hostfstest.Path(bareProject)); err != nil {
		t.Error(err)
	}
}
