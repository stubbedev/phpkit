package discovery_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/hostfstest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectName      = "proj"
	projectFixture   = "testdata/project"
	replacementsDir  = "testdata/replacements"
	discoverCases    = "discover.txt"
	sourceAliasCases = "source_aliases.txt"
	notStatic        = "not-static"
	notExist         = "not-exist"
	notLaravel       = "not-laravel"
	notClass         = "not-class"
	routeFacade      = `Illuminate\Support\Facades\Route`
	routeAlias       = "Route"
	errFixture       = "reading fixture %s: %v"
	errDiscover      = "%s: error %v, want %v"
	errFailed        = "%s: %v"
	errAliases       = "%s:\n got %v\nwant %v"
	errDeclared      = "declared %v, want %v"
	errRoute         = "Route resolves to %+v, %v"
)

var wantErrors = map[string]error{
	token.TextNone: nil,
	notStatic:      phpfile.ErrNotStatic,
	notExist:       fs.ErrNotExist,
	notLaravel:     discovery.ErrNotLaravel,
	notClass:       discovery.ErrNotClass,
}

func readFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf(errFixture, name, err)
	}
	return data
}

// fixture gives the project with some files replaced, each by one of replacementsDir or by none.
func fixture(t *testing.T, replacing ...string) fstest.MapFS {
	t.Helper()
	files := map[string]*fstest.MapFile{}
	err := fs.WalkDir(os.DirFS(projectFixture), token.TextCurrentDir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[path.Join(projectName, name)] = &fstest.MapFile{Data: readFile(t, filepath.Join(projectFixture, filepath.FromSlash(name)))}
		return nil
	})
	if err != nil {
		t.Fatalf(errFixture, projectFixture, err)
	}
	for pair := range slices.Chunk(replacing, 2) {
		switch replaced, replacement := pair[0], pair[1]; {
		case replaced == token.TextNone:
		case replacement == token.TextNone:
			delete(files, path.Join(projectName, replaced))
		default:
			files[path.Join(projectName, replaced)] = &fstest.MapFile{Data: readFile(t, filepath.Join(replacementsDir, replacement))}
		}
	}
	return hostfstest.FS(files)
}

func pairs(fields []string) discovery.Aliases {
	aliases := discovery.Aliases{}
	for i := 0; i < len(fields); i += 2 {
		aliases[fields[i]] = fields[i+1]
	}
	return aliases
}

func noEnv(string) (string, bool) { return token.TextNone, false }

func discover(t *testing.T, fsys fstest.MapFS) (discovery.Aliases, error) {
	t.Helper()
	installed, err := locate(t, fsys, noEnv)
	if err != nil {
		return nil, err
	}
	return installed.Aliases()
}

func locate(t *testing.T, fsys fs.FS, env func(string) (string, bool)) (discovery.Installation, error) {
	t.Helper()
	return locateIn(t, fsys, hostfstest.Path(projectName), env)
}

func locateIn(t *testing.T, fsys fs.FS, dir string, env func(string) (string, bool)) (discovery.Installation, error) {
	t.Helper()
	project, err := projectIn(t, fsys, dir, env)
	if err != nil {
		return discovery.Installation{}, err
	}
	return project.Installation()
}

func projectIn(t *testing.T, fsys fs.FS, dir string, env func(string) (string, bool)) (discovery.Project, error) {
	t.Helper()
	a, err := composer.Load(composertest.Host(t, fsys), dir)
	if err != nil {
		return discovery.Project{}, err
	}
	packages, err := composer.Installed(fsys, a.VendorDir())
	if err != nil {
		return discovery.Project{}, err
	}
	return discovery.Project{FS: fsys, Autoload: a, Env: env, Packages: packages}, nil
}

func TestDiscover(t *testing.T) {
	for _, c := range casefile.Read(t, discoverCases) {
		name, want, wantErr := c[0], pairs(c[4:]), wantErrors[c[3]]
		got, err := discover(t, fixture(t, c[1], c[2]))
		if wantErr != nil {
			if !errors.Is(err, wantErr) {
				t.Errorf(errDiscover, name, err, wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf(errFailed, name, err)
			continue
		}
		if !maps.Equal(got, want) {
			t.Errorf(errAliases, name, got, want)
		}
	}
}

func TestSourceDeclaresEveryAlias(t *testing.T) {
	aliases := discovery.Aliases{}
	for _, c := range casefile.Fixed(t, sourceAliasCases, 2) {
		aliases[c[0]] = c[1]
	}
	table, err := symbols.Parse(aliases.Source(), token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	got := discovery.Aliases{}
	for a := range table.Aliases() {
		got[a.Name()] = a.Original()
	}
	if !maps.Equal(got, aliases) {
		t.Errorf(errDeclared, got, aliases)
	}
}

func TestCorpusFacadesResolve(t *testing.T) {
	phpref.Corpus(t)
	fsys := hostfs.OS()
	a, err := composer.Load(composertest.Host(t, fsys), phpref.CorpusDir())
	if err != nil {
		t.Fatal(err)
	}
	installed, err := locateIn(t, fsys, phpref.CorpusDir(), noEnv)
	if err != nil {
		t.Fatal(err)
	}
	aliases, err := installed.Aliases()
	if err != nil {
		t.Fatal(err)
	}
	table, err := symbols.Parse(aliases.Source(), token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	x := project.New(a, token.Latest)
	x.Set(discovery.Path, table)
	for facade := range a.Candidates(routeFacade) {
		err := x.Parse(fsys, []string{facade})
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	if d, ok := x.Class(routeAlias); !ok || d.Symbol.Name() != routeFacade {
		t.Errorf(errRoute, d, ok)
	}
}

const (
	installedFile    = "vendor/composer/installed.json"
	noPackagesFile   = "no_packages.json"
	forkedFile       = "forked.json"
	itselfFile       = "itself.json"
	frameworkFixture = "vendor/laravel/framework"
	forkFixture      = "vendor/acme/framework"
	errFramework     = "%q: Locate = %q, %v; want %q, %v"
)

func TestLocate(t *testing.T) {
	for _, c := range [...]struct {
		replacing []string
		dir       string
		err       error
	}{
		{nil, filepath.Join(hostfstest.Path(projectName), filepath.FromSlash(frameworkFixture)), nil},
		{[]string{installedFile, noPackagesFile}, token.TextNone, discovery.ErrNotLaravel},
		{[]string{installedFile, forkedFile}, filepath.Join(hostfstest.Path(projectName), filepath.FromSlash(forkFixture)), nil},
		{[]string{installedFile, noPackagesFile, composer.ManifestName, itselfFile}, hostfstest.Path(projectName), nil},
	} {
		fsys := fixture(t, c.replacing...)
		installed, err := locate(t, fsys, noEnv)
		if installed.Dir != c.dir || !errors.Is(err, c.err) {
			t.Errorf(errFramework, c.replacing, installed.Dir, err, c.dir, c.err)
		}
	}
}
