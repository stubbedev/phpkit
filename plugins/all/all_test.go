package all_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/discovertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	pluginsRoot       = ".."
	nameDrupal        = "drupal"
	nameLaravel       = "laravel"
	fixtureCases      = "fixtures.txt"
	packageCases      = "packages.txt"
	replacedCases     = "replaced.txt"
	replacedProjects  = "testdata/replaced"
	manifest          = "composer.json"
	noManifest        = "testdata/composer.json"
	fileMode          = 0o600
	dirMode           = 0o700
	installedPackages = "vendor/composer/installed.json"
	noAppPackages     = "testdata/installed.json"
	packageLaravel    = "laravel/framework"
	packageYii        = "yiisoft/yii2"
	packageMark       = "PACKAGE"
	labelBase         = "base"
	separator         = " "
	errSelected       = "%q installed, with %q, without %q: selected %q, want %q"
	environments      = "testdata/environment.txt"
	errReplaced       = "%s: selected %q, want %q"
	errUnknown        = "no plugin is named %s"
)

type fixture struct {
	plugin   plugins.Plugin
	dir      string
	golden   string
	base     bool
	analysed []string
}

var readPackages = [...]string{packageLaravel, packageYii}

func named(tb testing.TB, name string) plugins.Plugin {
	tb.Helper()
	for _, p := range all.Plugins() {
		if p.Name == name {
			return p
		}
	}
	tb.Fatalf(errUnknown, name)
	return plugins.Plugin{}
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
	if f.plugin.Name == nameDrupal {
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

// choosing leaves the sources the plugin does not read out of its project.
func choosing(tb testing.TB, p plugins.Plugin) plugins.Plugin {
	tb.Helper()
	if p.Reads == nil {
		return p
	}
	discover := p.Discover
	p.Discover = func(to plugins.Project) (plugins.Facts, error) {
		to.Sources = slices.DeleteFunc(slices.Clone(to.Sources), func(path string) bool {
			src, err := os.ReadFile(path)
			if err != nil {
				tb.Fatal(err)
			}
			return !p.Reads(src)
		})
		return discover(to)
	}
	return p
}

// withoutNameChecks leaves out the reports of unknown names, which only a session makes.
func withoutNameChecks(p plugins.Plugin) plugins.Plugin {
	discover := p.Discover
	p.Discover = func(of plugins.Project) (plugins.Facts, error) {
		facts, err := discover(of)
		facts.Names.Checks = nil
		return facts, err
	}
	return p
}

func TestSessionReportsWhatTheHandWiredPluginDoes(t *testing.T) {
	for _, f := range fixtures(t) {
		t.Run(f.golden, func(t *testing.T) {
			root := f.root(t)
			p := project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.Latest}
			for _, plugin := range [...]plugins.Plugin{choosing(t, f.plugin), discovertest.Again(f.plugin)} {
				s, err := session.Open(p, f.config(root), withoutNameChecks(plugin).Always())
				if err != nil {
					t.Fatal(err)
				}
				golden.Check(t, f.golden, f.report(t, root, s))
			}
		})
	}
}

func TestEnvironment(t *testing.T) {
	var lines []string
	for _, f := range fixtures(t) {
		root := f.root(t)
		p := project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.Latest}
		s, err := session.Open(p, f.config(root), f.plugin.Always())
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, strings.Join(append([]string{f.plugin.Name}, s.Environment()...), separator)+token.TextNewline)
	}
	golden.Check(t, environments, strings.Join(slices.Compact(lines), token.TextNone))
}

func installed(names string) []composer.Package {
	var out []composer.Package
	for name := range strings.FieldsSeq(names) {
		out = append(out, composer.Package{Name: name})
	}
	return out
}

// recorded notes the names of the plugins that are discovered, which happens side by side.
func recorded(into *[]string, set plugins.Set) plugins.Set {
	var lock sync.Mutex
	out := slices.Clone(set)
	for i, p := range out {
		out[i].Discover = func(plugins.Project) (plugins.Facts, error) {
			lock.Lock()
			defer lock.Unlock()
			*into = append(*into, p.Name)
			return plugins.Facts{}, nil
		}
	}
	return out
}

func TestSelection(t *testing.T) {
	for _, c := range casefile.Fixed(t, packageCases, 4) {
		set := all.Plugins()
		for name := range strings.FieldsSeq(c[1]) {
			set = set.With(named(t, name).Always())
		}
		for name := range strings.FieldsSeq(c[2]) {
			set = set.Without(named(t, name))
		}
		var got []string
		if _, err := recorded(&got, set).Discover(plugins.Project{Packages: installed(c[0])}); err != nil {
			t.Fatal(err)
		}
		slices.Sort(got)
		if text := strings.Join(got, separator); text != c[3] {
			t.Errorf(errSelected, c[0], c[1], c[2], text, c[3])
		}
	}
}

// TestReplaced has projects with a package that is only within another one.
func TestReplaced(t *testing.T) {
	for _, c := range casefile.Fixed(t, replacedCases, 2) {
		dir, err := filepath.Abs(filepath.Join(replacedProjects, c[0]))
		if err != nil {
			t.Fatal(err)
		}
		p, err := plugins.Read(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		if _, err := recorded(&got, all.Plugins()).Discover(p); err != nil {
			t.Fatal(err)
		}
		slices.Sort(got)
		if text := strings.Join(got, separator); text != c[1] {
			t.Errorf(errReplaced, c[0], text, c[1])
		}
	}
}

func TestAPluginThatCannotBeDiscoveredIsNamed(t *testing.T) {
	root, err := filepath.Abs(filepath.Dir(noManifest))
	if err != nil {
		t.Fatal(err)
	}
	p := project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.Latest}
	application := named(t, nameLaravel).Always()
	_, err = session.Open(p, analyzer.Configure(analyzer.DefaultLevel), application)
	if !errors.Is(err, discovery.ErrNotLaravel) || !strings.Contains(err.Error(), application.Name) || !strings.Contains(err.Error(), root) {
		t.Error(err)
	}
}

// TestAProjectThatIsNoApp opens a project that only installs a package, as a library does
// that works with a framework. The plugins of readPackages read the files of the package.
func TestAProjectThatIsNoApp(t *testing.T) {
	read := func(path string) []byte {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	for _, p := range all.Plugins() {
		for _, name := range p.Packages {
			if slices.Contains(readPackages[:], name) {
				continue
			}
			t.Run(p.Name+separator+name, func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				at := filepath.Join(dir, filepath.FromSlash(installedPackages))
				if err := os.MkdirAll(filepath.Dir(at), dirMode); err != nil {
					t.Fatal(err)
				}
				packages := strings.ReplaceAll(string(read(noAppPackages)), packageMark, name)
				if err := errors.Join(os.WriteFile(at, []byte(packages), fileMode), os.WriteFile(filepath.Join(dir, manifest), read(noManifest), fileMode)); err != nil {
					t.Fatal(err)
				}
				root := project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}
				if _, err := session.Open(root, analyzer.Configure(analyzer.DefaultLevel), p); err != nil {
					t.Error(err)
				}
			})
		}
	}
}
