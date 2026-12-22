package detect_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/laravel"
	"github.com/stubbedev/phpkit/plugins/detect"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	pluginsRoot  = ".."
	fixtureCases = "fixtures.txt"
	packageCases = "packages.txt"
	manifest     = "composer.json"
	noManifest   = "testdata/composer.json"
	fileMode     = 0o600
	labelBase    = "base"
	separator    = " "
	errSelected  = "%q installed, with %q, without %q: selected %q, want %q"
	errUnknown   = "no plugin is named %s"
)

type fixture struct {
	plugin   detect.Plugin
	dir      string
	golden   string
	base     bool
	analysed []string
}

func plugins() []detect.Plugin {
	var out []detect.Plugin
	for p := range detect.NumPlugins {
		out = append(out, p)
	}
	return out
}

func named(tb testing.TB, name string) detect.Plugin {
	tb.Helper()
	for _, p := range plugins() {
		if p.String() == name {
			return p
		}
	}
	tb.Fatalf(errUnknown, name)
	return 0
}

func fixtures(tb testing.TB) []fixture {
	tb.Helper()
	var out []fixture
	for _, c := range casefile.Read(tb, fixtureCases) {
		out = append(out, fixture{
			plugin: named(tb, c[0]), dir: filepath.Join(pluginsRoot, filepath.FromSlash(c[1])),
			golden: filepath.Join(pluginsRoot, filepath.FromSlash(c[2])), base: c[3] == labelBase, analysed: c[4:],
		})
	}
	return out
}

func (f fixture) root(tb testing.TB) string {
	tb.Helper()
	root, err := filepath.Abs(f.dir)
	if err != nil {
		tb.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, manifest)); err == nil {
		return root
	}
	copied := tb.TempDir()
	if err := os.CopyFS(copied, os.DirFS(root)); err != nil {
		tb.Fatal(err)
	}
	data, err := os.ReadFile(noManifest)
	if err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(copied, manifest), data, fileMode); err != nil {
		tb.Fatal(err)
	}
	return copied
}

func (f fixture) config(root string) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	if f.plugin == detect.Drupal {
		cfg.Severities[analyzer.UnusedParameter] = analyzer.Error
	}
	cfg.Analysed = func(path string) bool {
		return slices.ContainsFunc(f.analysed, func(name string) bool {
			at := filepath.Join(root, filepath.FromSlash(name))
			_, within := hostfs.Within(at, path)
			return within || hostfs.Same(at, path)
		})
	}
	return cfg
}

func (f fixture) report(tb testing.TB, root string, s *session.Session) string {
	tb.Helper()
	var lines []string
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			tb.Fatal(err)
		}
		name := codextest.Rel(tb, root, path)
		if f.base {
			name = filepath.Base(path)
		}
		lines = codextest.AppendResult(lines, name, seen.Tree, seen.Src, seen.Result, seen.Issues())
	}
	return strings.Join(lines, token.TextNewline)
}

func TestSessionReportsWhatTheHandWiredPluginDoes(t *testing.T) {
	for _, f := range fixtures(t) {
		t.Run(f.golden, func(t *testing.T) {
			root := f.root(t)
			p := project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.Latest}
			selected := detect.Installed().Without(plugins()...).With(f.plugin)
			s, err := session.Open(p, f.config(root), selected.Frameworks()...)
			if err != nil {
				t.Fatal(err)
			}
			golden.Check(t, f.golden, f.report(t, root, s))
		})
	}
}

func installed(names string) []composer.Package {
	var out []composer.Package
	for name := range strings.FieldsSeq(names) {
		out = append(out, composer.Package{Name: name})
	}
	return out
}

func selection(tb testing.TB, with, without string) detect.Selection {
	tb.Helper()
	s := detect.Installed()
	for name := range strings.FieldsSeq(with) {
		s = s.With(named(tb, name))
	}
	for name := range strings.FieldsSeq(without) {
		s = s.Without(named(tb, name))
	}
	return s
}

func TestSelection(t *testing.T) {
	for _, c := range casefile.Fixed(t, packageCases, 4) {
		var got []string
		for _, p := range selection(t, c[1], c[2]).Selected(installed(c[0])) {
			got = append(got, p.String())
		}
		if text := strings.Join(got, separator); text != c[3] {
			t.Errorf(errSelected, c[0], c[1], c[2], text, c[3])
		}
	}
}

func TestAPluginThatCannotBeDiscoveredIsNamed(t *testing.T) {
	root, err := filepath.Abs(filepath.Dir(noManifest))
	if err != nil {
		t.Fatal(err)
	}
	p := project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.Latest}
	_, err = session.Open(p, analyzer.Configure(analyzer.DefaultLevel), detect.Installed().With(detect.Laravel).Frameworks()...)
	if !errors.Is(err, laravel.ErrNotLaravel) || !strings.Contains(err.Error(), detect.Laravel.String()) || !strings.Contains(err.Error(), root) {
		t.Error(err)
	}
}
