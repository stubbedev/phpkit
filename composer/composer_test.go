package composer_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/hostfstest"
	"github.com/stubbedev/phpkit/token"
)

const (
	testdataDir = "testdata"
	projectName = "proj"
	firstClass  = `App\A`
	emptyJSON   = "{}"
	invalidJSON = "{"

	manifestFixture          = "manifest.json"
	locationsPSR4Fixture     = "php/locations_psr4.php"
	emptyMapFixture          = "php/empty.php"
	realFixture              = "php/real.php"
	authoritativeFixture     = "php/real_authoritative.php"
	returnArrayFixture       = "php/return_array.php"
	returnIntFixture         = "php/return_int.php"
	pharPSR4Fixture          = "php/phar_psr4.php"
	dynamicFixture           = "php/dynamic.php"
	includePathsFixture      = "php/include_paths.php"
	generatedPSR4Fixture     = "php/generated_psr4.php"
	generatedPSR0Fixture     = "php/generated_namespaces.php"
	generatedClassMapFixture = "php/generated_classmap.php"
	generatedFilesFixture    = "php/generated_files.php"
	classMapFixture          = "php/classmap_generated.php"

	manifestCandidateCases      = "manifest_candidates.txt"
	manifestClassCases          = "manifest_classes.txt"
	manifestListCases           = "manifest_lists.txt"
	projectLocationCases        = "locations_project.txt"
	manifestLocationCases       = "locations_manifest.txt"
	generatedLocationCases      = "locations_generated.txt"
	globalLocationCases         = "locations_global.txt"
	includePathCases            = "include_paths.txt"
	generatedCandidateCases     = "generated_candidates.txt"
	authoritativeCandidateCases = "authoritative_candidates.txt"
	generatedListCases          = "generated_lists.txt"
	generatedShapeCases         = "generated_shapes.txt"
	generatedClassCases         = "generated_classes.txt"
	installedCases              = "installed.txt"
	addedRuleCases              = "added_rules.txt"
	addedCandidateCases         = "added_candidates.txt"
	addedClassCases             = "added_classes.txt"
	invalidRuleCases            = "invalid_rules.txt"
	classMapShapeCases          = "classmap_shapes.txt"
	classMapReplacedCases       = "classmap_replaced.txt"
	classMapMalformedCases      = "classmap_malformed.txt"

	rulePSR4     = "psr-4"
	ruleClassMap = "classmap"

	listFiles          = "files"
	listRoots          = "roots"
	includeFromSources = "manifest"
	includeFromMaps    = "generated"
	includeManifest    = `{"include-path": ["lib/", "/usr/share/php"]}`

	globalDir       = "/c"
	isolatedHome    = "/isolated"
	passwdVar       = "passwd"
	msgNoPasswd     = "no passwd entry"
	otherManifest   = "x.json"
	relativeDir     = "relative"
	badPSR4         = `{"autoload": {"psr-4": {"A\\": 1}}}`
	extraManifest   = `{"extra": {"laravel": {"dont-discover": ["*"]}}}`
	replaceManifest = `{"replace": {"acme/d": "self.version", "acme/c": "*"}}`
	extra           = `{"laravel": {"dont-discover": ["*"]}}`
	packageA        = "acme/a"
	packageB        = "acme/b"
	packageC        = "acme/c"
	packageD        = "acme/d"
	packageADir     = "vendor/acme/a"
	packageBDir     = "/opt/b"
	platformPHP     = "php"
	packageAExtra   = `{"x": 1}`
	noManifest      = "no manifest"
	missingOther    = "other manifest missing"
	envDir          = "env names a directory"
	paddedEnvDir    = "padded env names a directory"
	manifestSubdir  = "sub"
	paddedSubdir    = " sub\t"
	notAMap         = "not a map"
	pharEntry       = "phar entry"
	dynamicEntry    = "dynamic entry"
	partGenerated   = "partly generated"
	invalidJSONFor  = "invalid json"
	badGlobal       = "bad global config"
	badPSR4For      = "bad psr-4"

	errCheck         = "%s:\n got %q\nwant %q"
	errFixture       = "reading fixture %s: %v"
	errSource        = "unknown source %q"
	errLocationShape = "%s: case %q has %d fields, want %d and pairs of environment variables"
	errManifestState = "source %s, vendor %s, authoritative %t"
	errLocation      = "%s: vendor %s, source %s, first %q"
	errNotAuthor     = "not authoritative"
	errLoad          = "%s: %v, want %v"
	errLoaded        = "%s: loaded"
	errLoadedRel     = "loaded a relative project dir"
	errInstalled     = "%s: %v"
	errInstalledWant = "%s: %+v, want %+v"
	errNoInstalled   = "missing installed.json: %v"
	errExtra         = "extra %s"
	errReplaces      = "replaces %q"
	errAddRule       = "adding %q: %v"
	errRuleAccepted  = "adding %q: %v, want %v"
	errScans         = "%s: want scanned %t"
	errScanned       = "%s: scanned %d classes, want scanned %t"
	errReplaced      = "%s replaced by %s: %s %q"
	errLocate        = "%s: located %+v, %v, Load found %+v"
	errLocateFailed  = "%s: Locate succeeded where Load fails on the manifest"
)

var (
	projectDir  = hostfstest.Path(projectName)
	errNoPasswd = errors.New(msgNoPasswd)
)

func host(fsys fstest.MapFS, vars map[string]string) composer.Host {
	return withEnv(hostFiles(fsys), vars)
}

func withEnv(fsys fs.FS, vars map[string]string) composer.Host {
	env := map[string]string{composer.HomeEnv: isolatedHome}
	maps.Copy(env, vars)
	passwd, found := env[passwdVar]
	delete(env, passwdVar)
	return composer.Host{FS: fsys, Environ: composer.Environ(environ(env)), PasswdHome: func() (string, error) {
		if !found {
			return token.TextNone, errNoPasswd
		}
		return hostPath(passwd), nil
	}}
}

func hostFiles(fsys fstest.MapFS) fstest.MapFS {
	files := make(fstest.MapFS, len(fsys))
	for name, f := range fsys {
		files[hostfs.Name(abs(name))] = f
	}
	return files
}

func environ(vars map[string]string) []string {
	out := make([]string, 0, len(vars))
	for name, v := range vars {
		out = append(out, name+composer.EnvAssign+hostPath(v))
	}
	return out
}

func hostPath(v string) string {
	if strings.HasPrefix(v, token.TextPathSeparator) {
		return hostfstest.Path(v)
	}
	return v
}

func abs(p string) string {
	if inArchive, ok := strings.CutPrefix(p, composer.PharScheme); ok {
		return composer.PharScheme + abs(inArchive)
	}
	switch {
	case p == token.TextNone:
		return token.TextNone
	case strings.HasPrefix(p, token.TextPathSeparator):
		return hostfstest.Path(p)
	}
	return hostfstest.Path(path.Join(projectName, p))
}

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdataDir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf(errFixture, name, err)
	}
	return string(data)
}

func load(t *testing.T, fsys fstest.MapFS, vars map[string]string) *composer.Autoload {
	t.Helper()
	a, err := composer.Load(host(fsys, vars), projectDir)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func check(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) && (len(got) > 0 || len(want) > 0) {
		t.Errorf(errCheck, what, got, want)
	}
}

func checkPaths(t *testing.T, what string, got, want []string) {
	t.Helper()
	full := make([]string, len(want))
	for i, w := range want {
		full[i] = abs(w)
	}
	check(t, what, got, full)
}

func lists(t *testing.T, cases string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, c := range casefile.Read(t, cases) {
		out[c[0]] = c[1:]
	}
	return out
}

func checkCandidates(t *testing.T, a *composer.Autoload, cases string) {
	t.Helper()
	for _, c := range casefile.Read(t, cases) {
		checkPaths(t, c[0], slices.Collect(a.Candidates(c[1])), c[2:])
	}
}

func checkClasses(t *testing.T, a *composer.Autoload, cases string) {
	t.Helper()
	for _, c := range casefile.Read(t, cases) {
		check(t, c[0], a.ClassesAt(abs(c[0])), c[1:])
	}
}

func checkLists(t *testing.T, a *composer.Autoload, cases string) {
	t.Helper()
	want := lists(t, cases)
	checkPaths(t, listFiles, a.Files(), want[listFiles])
	checkPaths(t, listRoots, a.Roots(), want[listRoots])
}

func TestManifest(t *testing.T) {
	a := load(t, fstest.MapFS{composer.ManifestFile: file(fixture(t, manifestFixture))}, nil)
	if a.Source() != composer.Manifest || a.VendorDir() != abs(composer.VendorDir) || a.Authoritative() {
		t.Errorf(errManifestState, a.Source(), a.VendorDir(), a.Authoritative())
	}
	for _, c := range casefile.Read(t, manifestCandidateCases) {
		checkPaths(t, c[0], slices.Collect(a.Candidates(c[0])), c[1:])
	}
	checkLists(t, a, manifestListCases)
	checkClasses(t, a, manifestClassCases)
}

type location struct {
	name   string
	fsys   fstest.MapFS
	env    map[string]string
	vendor string
	source composer.Source
	first  string
}

func source(t *testing.T, name string) composer.Source {
	t.Helper()
	for _, s := range []composer.Source{composer.Generated, composer.Manifest} {
		if s.String() == name {
			return s
		}
	}
	t.Fatalf(errSource, name)
	return 0
}

type envCase struct {
	fields []string
	env    map[string]string
}

func envCases(t *testing.T, cases string, fields int) []envCase {
	t.Helper()
	var out []envCase
	for _, c := range casefile.Read(t, cases) {
		if len(c) < fields || (len(c)-fields)%2 != 0 {
			t.Fatalf(errLocationShape, cases, c, len(c), fields)
		}
		env := make(map[string]string, (len(c)-fields)/2)
		for i := fields; i < len(c); i += 2 {
			env[c[i]] = c[i+1]
		}
		out = append(out, envCase{c[:fields], env})
	}
	return out
}

func locations(t *testing.T, cases string, fixtureFields int, build func(args []string) fstest.MapFS) []location {
	t.Helper()
	var out []location
	for _, c := range envCases(t, cases, 1+fixtureFields+3) {
		want := c.fields[1+fixtureFields:]
		out = append(out, location{c.fields[0], build(c.fields[1 : 1+fixtureFields]), c.env, want[0], source(t, want[1]), want[2]})
	}
	return out
}

func globalLocations(t *testing.T, cases string) []location {
	t.Helper()
	return locations(t, cases, 3, func(args []string) fstest.MapFS { return withGlobal(args[0], args[1], args[2]) })
}

func checkLocations(t *testing.T, cases []location) {
	t.Helper()
	for _, c := range cases {
		a := load(t, c.fsys, c.env)
		first, _ := firstOf(a, firstClass)
		if a.VendorDir() != abs(c.vendor) || a.Source() != c.source || first != abs(c.first) {
			t.Errorf(errLocation, c.name, a.VendorDir(), a.Source(), first)
		}
		layout, err := composer.Locate(host(c.fsys, c.env), projectDir)
		if err != nil || layout != a.Layout() {
			t.Errorf(errLocate, c.name, layout, err, a.Layout())
		}
		checkInputs(t, c.name, c.fsys, c.env)
	}
}

func TestLocations(t *testing.T) {
	manifest := fixture(t, manifestFixture)
	psr4 := fixture(t, locationsPSR4Fixture)
	checkLocations(t, slices.Concat(
		locations(t, projectLocationCases, 1, func(args []string) fstest.MapFS {
			return fstest.MapFS{args[0]: file(manifest)}
		}),
		locations(t, manifestLocationCases, 1, func(args []string) fstest.MapFS {
			return fstest.MapFS{composer.ManifestFile: file(args[0])}
		}),
		locations(t, generatedLocationCases, 2, func(args []string) fstest.MapFS {
			return generatedFS(t, args[0], psr4, args[1])
		}),
		globalLocations(t, globalLocationCases),
	))
}

func withGlobal(config, global, project string) fstest.MapFS {
	return fstest.MapFS{composer.ManifestFile: file(project), config: file(global)}
}

func TestIncludePaths(t *testing.T) {
	want := lists(t, includePathCases)
	a := load(t, fstest.MapFS{composer.ManifestFile: file(includeManifest)}, nil)
	checkPaths(t, includeFromSources, a.IncludePaths(), want[includeFromSources])
	fsys := generatedFS(t, composer.VendorDir, fixture(t, returnArrayFixture), token.TextNone)
	fsys[generatedFile(composer.VendorDir, composer.IncludePathsFile)] = file(fixture(t, includePathsFixture))
	checkPaths(t, includeFromMaps, load(t, fsys, nil).IncludePaths(), want[includeFromMaps])
}

func TestNoAutoloadedFiles(t *testing.T) {
	fsys := generatedMaps(t, generatedPSR4Fixture, generatedFilesFixture)
	delete(fsys, generatedFile(composer.VendorDir, composer.FilesFile))
	a := load(t, fsys, nil)
	if a.Source() != composer.Generated {
		t.Errorf(errInputsSource, t.Name(), a.Source())
	}
	check(t, composer.FilesFile, a.Files(), nil)
}

func firstOf(a *composer.Autoload, class string) (string, bool) {
	for c := range a.Candidates(class) {
		return c, true
	}
	return token.TextNone, false
}

func generatedFile(vendor, name string) string {
	return path.Join(vendor, composer.GeneratedDir, name)
}

func generatedFS(t *testing.T, vendor, psr4, manifest string) fstest.MapFS {
	t.Helper()
	if manifest == token.TextNone {
		manifest = emptyJSON
	}
	empty := fixture(t, emptyMapFixture)
	return fstest.MapFS{
		composer.ManifestFile:                        file(manifest),
		generatedFile(vendor, composer.PSR4File):     file(psr4),
		generatedFile(vendor, composer.PSR0File):     file(empty),
		generatedFile(vendor, composer.ClassMapFile): file(empty),
		generatedFile(vendor, composer.FilesFile):    file(empty),
		generatedFile(vendor, composer.RealFile):     file(fixture(t, realFixture)),
	}
}

func generatedMaps(t *testing.T, psr4, files string) fstest.MapFS {
	t.Helper()
	fsys := generatedFS(t, composer.VendorDir, fixture(t, psr4), token.TextNone)
	fsys[generatedFile(composer.VendorDir, composer.PSR0File)] = file(fixture(t, generatedPSR0Fixture))
	fsys[generatedFile(composer.VendorDir, composer.ClassMapFile)] = file(fixture(t, generatedClassMapFixture))
	fsys[generatedFile(composer.VendorDir, composer.FilesFile)] = file(fixture(t, files))
	return fsys
}

func TestGenerated(t *testing.T) {
	for _, c := range casefile.Fixed(t, generatedShapeCases, 4) {
		psr4, files := c[0], c[2]
		a := load(t, generatedMaps(t, psr4, files), nil)
		checkCandidates(t, a, generatedCandidateCases)
		checkLists(t, a, generatedListCases)
		checkClasses(t, a, generatedClassCases)
		for _, scan := range []struct {
			name string
			does func(string) bool
			want string
		}{{psr4, composer.ScansRules, c[1]}, {files, composer.ScansFiles, c[3]}} {
			if want := casefile.Bool(t, scan.want); scan.does(fixture(t, scan.name)) != want {
				t.Errorf(errScans, scan.name, want)
			}
		}
	}

	fsys := generatedMaps(t, generatedPSR4Fixture, generatedFilesFixture)
	fsys[generatedFile(composer.VendorDir, composer.RealFile)] = file(fixture(t, authoritativeFixture))
	a := load(t, fsys, nil)
	if !a.Authoritative() {
		t.Error(errNotAuthor)
	}
	checkCandidates(t, a, authoritativeCandidateCases)
}

func checkLocate(t *testing.T, name string, h composer.Host, locates bool) {
	t.Helper()
	layout, err := composer.Locate(h, projectDir)
	if locates && err != nil {
		t.Errorf(errLocate, name, layout, err, nil)
	}
	if !locates && err == nil {
		t.Errorf(errLocateFailed, name)
	}
}

func TestLoadFails(t *testing.T) {
	broken := generatedFS(t, composer.VendorDir, fixture(t, returnIntFixture), token.TextNone)
	partial := generatedFS(t, composer.VendorDir, fixture(t, returnArrayFixture), token.TextNone)
	delete(partial, generatedFile(composer.VendorDir, composer.ClassMapFile))
	dynamic := generatedFS(t, composer.VendorDir, fixture(t, dynamicFixture), token.TextNone)
	globalConfig := path.Join(globalDir, composer.GlobalConfigFile)
	inSubdir := fstest.MapFS{path.Join(manifestSubdir, composer.ManifestFile): file(emptyJSON)}
	for _, c := range []struct {
		name    string
		fsys    fstest.MapFS
		env     map[string]string
		want    error
		locates bool
	}{
		{noManifest, fstest.MapFS{}, nil, fs.ErrNotExist, false},
		{missingOther, fstest.MapFS{composer.ManifestFile: file(emptyJSON)}, map[string]string{composer.ManifestEnv: otherManifest}, fs.ErrNotExist, false},
		{envDir, inSubdir, map[string]string{composer.ManifestEnv: manifestSubdir}, composer.ErrManifestDir, false},
		{paddedEnvDir, inSubdir, map[string]string{composer.ManifestEnv: paddedSubdir}, composer.ErrManifestDir, false},
		{notAMap, broken, nil, composer.ErrFormat, true},
		{dynamicEntry, dynamic, nil, composer.ErrFormat, true},
		{pharEntry, generatedFS(t, composer.VendorDir, fixture(t, pharPSR4Fixture), token.TextNone), nil, composer.ErrFormat, true},
		{partGenerated, partial, nil, fs.ErrNotExist, true},
	} {
		h := host(c.fsys, c.env)
		if _, err := composer.Load(h, projectDir); !errors.Is(err, c.want) {
			t.Errorf(errLoad, c.name, err, c.want)
		}
		checkLocate(t, c.name, h, c.locates)
	}
	for _, c := range []struct {
		name string
		fsys fstest.MapFS
		env  map[string]string
	}{
		{invalidJSONFor, fstest.MapFS{composer.ManifestFile: file(invalidJSON)}, nil},
		{badGlobal, withGlobal(globalConfig, invalidJSON, emptyJSON), map[string]string{composer.HomeEnv: globalDir}},
		{badPSR4For, fstest.MapFS{composer.ManifestFile: file(badPSR4)}, nil},
	} {
		h := host(c.fsys, c.env)
		if _, err := composer.Load(h, projectDir); err == nil {
			t.Errorf(errLoaded, c.name)
		}
		checkLocate(t, c.name, h, false)
	}
	for _, c := range casefile.Fixed(t, classMapMalformedCases, 2) {
		if _, err := composer.Load(host(classMapFS(t, c[1]), nil), projectDir); !errors.Is(err, composer.ErrFormat) {
			t.Errorf(errLoad, c[0], err, composer.ErrFormat)
		}
	}
	relative := host(fstest.MapFS{composer.ManifestFile: file(emptyJSON)}, nil)
	if _, err := composer.Load(relative, filepath.Join(relativeDir, projectName)); err == nil {
		t.Error(errLoadedRel)
	}
	if _, err := composer.Locate(relative, filepath.Join(relativeDir, projectName)); err == nil {
		t.Error(errLoadedRel)
	}
}

func classMapFS(t *testing.T, classMap string) fstest.MapFS {
	t.Helper()
	fsys := generatedFS(t, composer.VendorDir, fixture(t, emptyMapFixture), token.TextNone)
	fsys[generatedFile(composer.VendorDir, composer.ClassMapFile)] = file(fixture(t, classMap))
	return fsys
}

func TestClassMapShapes(t *testing.T) {
	for _, c := range casefile.Fixed(t, classMapShapeCases, 4) {
		a := load(t, classMapFS(t, c[0]), nil)
		if scanned := casefile.Bool(t, c[1]); (a.ScannedClasses() > 0) != scanned {
			t.Errorf(errScanned, c[0], a.ScannedClasses(), scanned)
		}
		checkCandidates(t, a, c[2])
		checkClasses(t, a, c[3])
	}
}

func TestClassMapReplaced(t *testing.T) {
	for _, indexFirst := range []bool{false, true} {
		a := load(t, classMapFS(t, classMapFixture), nil)
		if indexFirst {
			a.ClassesAt(projectDir)
		}
		for _, r := range casefile.Fixed(t, classMapReplacedCases, 3) {
			class, replacement, old := r[0], abs(r[1]), abs(r[2])
			if err := a.AddClassMap(class, replacement); err != nil {
				t.Fatalf(errAddRule, r, err)
			}
			checkPaths(t, class, slices.Collect(a.Candidates(class)), r[1:2])
			check(t, replacement, a.ClassesAt(replacement), r[:1])
			if slices.Contains(a.ClassesAt(old), class) {
				t.Errorf(errReplaced, class, replacement, old, a.ClassesAt(old))
			}
			if roots := a.Roots(); slices.Contains(roots, old) || !slices.Contains(roots, replacement) {
				t.Errorf(errReplaced, class, replacement, listRoots, roots)
			}
		}
	}
}

func TestInstalled(t *testing.T) {
	installed := generatedFile(composer.VendorDir, composer.InstalledFile)
	for _, c := range casefile.Fixed(t, installedCases, 2) {
		name := c[0]
		h := host(fstest.MapFS{installed: file(fixture(t, c[1]))}, nil)
		got, err := composer.Installed(h.FS, abs(composer.VendorDir))
		if err != nil {
			t.Fatalf(errInstalled, name, err)
		}
		want := []composer.Package{{Name: packageA, Dir: abs(packageADir), Requires: []string{packageB, platformPHP}, Replaces: []string{packageC, packageD}, Extra: []byte(packageAExtra)}, {Name: packageB, Dir: abs(packageBDir)}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf(errInstalledWant, name, got, want)
		}
	}
	if _, err := composer.Installed(host(fstest.MapFS{}, nil).FS, abs(composer.VendorDir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf(errNoInstalled, err)
	}
	a := load(t, fstest.MapFS{composer.ManifestFile: file(extraManifest)}, nil)
	if string(a.Extra()) != extra {
		t.Errorf(errExtra, a.Extra())
	}
	if got := a.Replaces(); len(got) != 0 {
		t.Errorf(errReplaces, got)
	}
	if got := load(t, fstest.MapFS{composer.ManifestFile: file(replaceManifest)}, nil).Replaces(); !slices.Equal(got, []string{packageC, packageD}) {
		t.Errorf(errReplaces, got)
	}
}

func addRule(a *composer.Autoload, rule []string, path func(string) string) error {
	if rule[0] == rulePSR4 {
		return a.AddPSR4(rule[1], path(rule[2]))
	}
	return a.AddClassMap(rule[1], path(rule[2]))
}

func TestAddedRules(t *testing.T) {
	a := load(t, fstest.MapFS{composer.ManifestFile: file(fixture(t, manifestFixture))}, nil)
	for _, c := range casefile.Fixed(t, addedRuleCases, 3) {
		if err := addRule(a, c, abs); err != nil {
			t.Fatalf(errAddRule, c, err)
		}
	}
	checkCandidates(t, a, addedCandidateCases)
	checkClasses(t, a, addedClassCases)
	for _, c := range casefile.Fixed(t, invalidRuleCases, 3) {
		if err := addRule(a, c, func(p string) string { return p }); !errors.Is(err, composer.ErrRule) {
			t.Errorf(errRuleAccepted, c, err, composer.ErrRule)
		}
	}
}
