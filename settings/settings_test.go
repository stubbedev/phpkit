package settings_test

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/settings"
	"github.com/stubbedev/phpkit/token"
)

const (
	projects    = "testdata"
	withPHPStan = "phpstan"
	withPsalm   = "psalm"
	goldenFile  = ".txt"
	summary     = "level %d (%t) strict %t psalm %t PHP %s (%t)\n"
	issueLine   = "%s: %v %v: %s\n"
	unreadLine  = "unread %s\n"
	msgNoError  = "%s: got %v, want %v"
)

func TestSettings(t *testing.T) {
	for _, name := range [...]string{withPHPStan, withPsalm} {
		t.Run(name, func(t *testing.T) {
			host := composertest.Host(t, composer.OSHost().FS)
			dir, err := filepath.Abs(filepath.Join(projects, name))
			if err != nil {
				t.Fatal(err)
			}
			set, err := settings.Read(host, dir)
			if err != nil {
				t.Fatal(err)
			}
			golden.Check(t, filepath.Join(projects, name+goldenFile), report(t, host, dir, &set))
		})
	}
}

func report(t *testing.T, host composer.Host, dir string, set *settings.Settings) string {
	t.Helper()
	var b strings.Builder
	fmt.Fprintf(&b, summary, set.Level, set.HasLevel, set.Strict, set.Psalm, set.Version, set.HasVersion)
	local := strings.NewReplacer(dir+string(filepath.Separator), token.TextNone, string(filepath.Separator), token.TextPathSeparator)
	for _, unread := range set.Unread {
		fmt.Fprintf(&b, unreadLine, local.Replace(unread))
	}
	s, err := session.Open(project.Root{Host: host, Dir: dir, Version: set.Version}, set.Config(analyzer.DefaultLevel))
	if err != nil {
		t.Fatal(err)
	}
	err = s.Check(t.Context(), func(path, _ string, issues []analyzer.Issue) {
		for _, i := range set.Filter(path, issues) {
			fmt.Fprintf(&b, issueLine, local.Replace(path), i.Severity, i.Code, i.Message())
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestNoSettings(t *testing.T) {
	if _, err := settings.Read(composertest.Host(t, composer.OSHost().FS), t.TempDir()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf(msgNoError, t.Name(), err, fs.ErrNotExist)
	}
}
