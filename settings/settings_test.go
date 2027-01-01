package settings_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/settings"
	"github.com/stubbedev/phpkit/token"
)

const (
	projects      = "testdata"
	withPHPStan   = "phpstan"
	withPsalm     = "psalm"
	withOwnRules  = "ownrules"
	goldenFile    = ".txt"
	summary       = "level %d (%t) strict %t psalm %t PHP %s (%t)\n"
	issueLine     = "%s: %v %v: %s\n"
	unreadLine    = "unread %s\n"
	acceptCases   = "accept.txt"
	acceptFields  = 7
	fileMode      = 0o600
	msgAccept     = "%q: accepted as %v: %v"
	msgText       = "%q: writes %q, want %q"
	msgLeft       = "%q: %d issues are left of %d"
	versionCases  = "versions.txt"
	latest        = "latest"
	fnmatchCases  = "fnmatch.txt"
	fnmatchFields = 3
	globCases     = "glob.txt"
	globFields    = 4
	globConfig    = "<psalm><projectFiles><%s name=%q/></projectFiles></psalm>"
	msgGlob       = "%s %s has %s is %t, want %t"
	msgFnmatch    = "fnmatch(%q, %q) is %t, want %t"
	msgPHP        = "%q: PHP %v, %v, want %v"
	msgNoError    = "%s: got %v, want %v"
)

func TestSettings(t *testing.T) {
	for _, name := range [...]string{withPHPStan, withPsalm, withOwnRules} {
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

// TestAccept has an issue left over become a known one, and reads the settings again.
func TestAccept(t *testing.T) {
	for _, c := range casefile.Fixed(t, acceptCases, acceptFields) {
		name, file, code := c[0], c[1], c[2]
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(filepath.Join(projects, name))); err != nil {
			t.Fatal(err)
		}
		for path, src := range map[string]string{c[3]: c[4]} {
			if err := os.WriteFile(filepath.Join(dir, path), []byte(src), fileMode); err != nil {
				t.Fatal(err)
			}
		}
		host := composertest.Host(t, composer.OSHost().FS)
		set, err := settings.Read(host, dir)
		if err != nil {
			t.Fatal(err)
		}
		rule, ok := analyzer.ParseCode(code)
		if !ok {
			t.Fatal(code)
		}
		path := filepath.Join(dir, filepath.FromSlash(file))
		issues := []analyzer.Issue{{Code: rule}, {Code: rule}}
		before := len(set.Filter(path, issues))
		at, known, err := set.Accept(host.FS, path, rule)
		chosen := slices.IndexFunc(known, func(k settings.Known) bool { return k.Name == c[6] })
		if err != nil || (chosen >= 0) != (c[5] != token.TextNone) {
			t.Fatalf(msgAccept, c, known, err)
		}
		if chosen < 0 {
			continue
		}
		edit := known[chosen].Edit
		src, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		if edit.Text != c[5] {
			t.Errorf(msgText, c[:3], edit.Text, c[5])
		}
		written, err := ast.TextEdits{edit}.Apply(string(src))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(written), fileMode); err != nil {
			t.Fatal(err)
		}
		if set, err = settings.Read(host, dir); err != nil {
			t.Fatal(err)
		}
		if after := len(set.Filter(path, issues)); after != before-1 {
			t.Errorf(msgLeft, c[:3], after, before)
		}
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
	s, err := session.Open(project.Root{Host: host, Dir: dir, Version: set.Version}, set.Config(analyzer.DefaultLevel), set.Plugin())
	if err != nil {
		t.Fatal(err)
	}
	err = session.Check(t.Context(), s, func(path, _ string, issues []analyzer.Issue) string {
		var lines strings.Builder
		for _, i := range set.Filter(path, issues) {
			fmt.Fprintf(&lines, issueLine, local.Replace(path), i.Severity, i.Code, i.Message())
		}
		return lines.String()
	}, func(_, lines string) { b.WriteString(lines) })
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

func TestPHP(t *testing.T) {
	for _, c := range casefile.Fixed(t, versionCases, 3) {
		files := fstest.MapFS{}
		if c[1] != token.TextNone {
			files[composer.ManifestName] = &fstest.MapFile{Data: []byte(c[1])}
		}
		var set settings.Settings
		if c[0] != token.TextNone {
			set.Version, set.HasVersion = version(t, c[0]), true
		}
		want := version(t, c[2])
		if got, err := set.PHP(files, string(filepath.Separator)+composer.ManifestName); err != nil || got != want {
			t.Errorf(msgPHP, c, got, err, want)
		}
	}
}

func version(t *testing.T, text string) token.Version {
	t.Helper()
	if text == latest {
		return token.Latest
	}
	v, err := token.ParseVersion(text)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// TestFnmatch compares with what PHP says, which wrote the answers.
func TestFnmatch(t *testing.T) {
	for _, c := range casefile.Fixed(t, fnmatchCases, fnmatchFields) {
		if got, want := settings.Fnmatch(c[0], c[1]), casefile.Bool(t, c[2]); got != want {
			t.Errorf(msgFnmatch, c[0], c[1], got, want)
		}
	}
}

// TestPsalmPatterns compares with what Psalm says, which wrote the answers.
func TestPsalmPatterns(t *testing.T) {
	for _, c := range casefile.Fixed(t, globCases, globFields) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, settings.PsalmFile), fmt.Appendf(nil, globConfig, c[0], c[1]), fileMode); err != nil {
			t.Fatal(err)
		}
		of, err := settings.Psalm(hostfs.OS(), dir)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := of.Covers(filepath.Join(dir, c[2])), casefile.Bool(t, c[3]); got != want {
			t.Errorf(msgGlob, c[0], c[1], c[2], got, want)
		}
	}
}
