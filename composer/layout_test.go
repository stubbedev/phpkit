package composer_test

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	manifestLayoutCases = "layout_manifest.txt"
	globalLayoutCases   = "layout_global.txt"
	locateErrorCases    = "locate_errors.txt"
	fileErrorCases      = "locate_file_errors.txt"
	configSourceError   = "source"
	schemaError         = "schema"
	settingError        = "setting"
	environmentError    = "environment"
	rootPackageError    = "package"
	rootPackageCases    = "root_packages.txt"
	globalComposerCases = "global_composer.txt"
	globalLinkCases     = "global_composer_links.txt"
	linkedGlobalDir     = "/linked"
	errManifestLayout   = "%s: manifest %s, lock %s, dir %s"
	errGlobalLayout     = "%s: global config %q, want %q"
	errLoadLayout       = "%s: Load has layout %+v, Locate %+v"
	errOpened           = "%s: Load opened %q, inputs %q"
	errEnvRead          = "%s: Locate read %+v, EnvInputs %+v"
	errInputsSource     = "%s: source %s with every input present"
	errLocateFailure    = "%s: %v, want %v"
	errUnknownError     = "unknown error %q"
	symlinkTree         = "symlink_tree.txt"
	credentialCases     = "credentials.txt"
	tlsCases            = "tls.txt"
	tlsFixtures         = "tls"
	errCredentialLoaded = "%s / %s: %v"
	symlinkLayoutCases  = "symlink_layouts.txt"
	entryFile           = "file"
	entryLink           = "link"
	errUnknownEntry     = "%s: unknown entry kind %q"
	errSymlinkLayout    = "%s: dir %s, manifest %s, lock %s, vendor %s"
	binDirCases         = "bin_dirs.txt"
	errBinDir           = "%s: %s, %v"
	errSymlinkLocate    = "%s: %v"
)

type layoutCase struct {
	envCase
	fsys fstest.MapFS
}

func manifestLayouts(t *testing.T) []layoutCase {
	t.Helper()
	var out []layoutCase
	for _, c := range envCases(t, manifestLayoutCases, 4) {
		out = append(out, layoutCase{c, fstest.MapFS{c.fields[1]: file(emptyJSON)}})
	}
	return out
}

func globalLayouts(t *testing.T) []layoutCase {
	t.Helper()
	var out []layoutCase
	for _, c := range envCases(t, globalLayoutCases, 4) {
		fsys := fstest.MapFS{composer.ManifestFile: file(c.fields[1])}
		if config := c.fields[2]; config != token.TextNone {
			fsys[c.fields[3]] = file(config)
		}
		out = append(out, layoutCase{c, fsys})
	}
	return out
}

func locate(t *testing.T, fsys fstest.MapFS, env map[string]string) composer.Layout {
	t.Helper()
	layout, err := composer.Locate(host(fsys, env), projectDir)
	if err != nil {
		t.Fatal(err)
	}
	return layout
}

func TestLayoutManifest(t *testing.T) {
	for _, c := range manifestLayouts(t) {
		name, manifest, lock := c.fields[0], abs(c.fields[2]), abs(c.fields[3])
		layout := locate(t, c.fsys, c.env)
		if layout.Manifest != manifest || layout.Lock() != lock || layout.Dir != projectDir {
			t.Errorf(errManifestLayout, name, layout.Manifest, layout.Lock(), layout.Dir)
		}
	}
}

func TestLayoutGlobalConfig(t *testing.T) {
	for _, c := range globalLayouts(t) {
		name, global := c.fields[0], abs(c.fields[3])
		if got := locate(t, c.fsys, c.env).GlobalConfig; got != global {
			t.Errorf(errGlobalLayout, name, got, global)
		}
	}
}

type recordingFS struct {
	fsys   fstest.MapFS
	opened []string
}

func (r *recordingFS) ReadLink(name string) (string, error) { return r.fsys.ReadLink(name) }

func (r *recordingFS) Lstat(name string) (fs.FileInfo, error) { return r.fsys.Lstat(name) }

func (r *recordingFS) Open(name string) (fs.File, error) {
	r.opened = append(r.opened, hostfs.Abs(name))
	return r.fsys.Open(name)
}

func loadRecorded(t *testing.T, name string, files fstest.MapFS, env map[string]string, layout composer.Layout) (*composer.Autoload, []string) {
	t.Helper()
	rec := &recordingFS{fsys: files}
	a, err := composer.Load(withEnv(rec, env), projectDir)
	if err != nil {
		t.Fatal(err)
	}
	if a.Layout() != layout {
		t.Errorf(errLoadLayout, name, a.Layout(), layout)
	}
	return a, rec.opened
}

func TestInputs(t *testing.T) {
	for _, c := range slices.Concat(manifestLayouts(t), globalLayouts(t)) {
		checkInputs(t, c.fields[0], c.fsys, c.env)
	}
}

type recordingEnv struct {
	env  composer.Environment
	read composer.EnvInputs
}

func (r *recordingEnv) Lookup(name string) (string, bool) {
	r.read.Names = append(r.read.Names, name)
	return r.env.Lookup(name)
}

func (r *recordingEnv) HasPrefix(prefix string) bool {
	r.read.Prefixes = append(r.read.Prefixes, prefix)
	return r.env.HasPrefix(prefix)
}

func distinct(names []string) []string {
	slices.Sort(names)
	return slices.Compact(names)
}

func checkEnvInputs(t *testing.T, name string, fsys fstest.MapFS, env map[string]string) {
	t.Helper()
	h := host(fsys, env)
	rec := &recordingEnv{env: h.Environ}
	h.Environ = rec
	layout, err := composer.Locate(h, projectDir)
	if err != nil {
		t.Fatal(err)
	}
	read := composer.EnvInputs{Names: distinct(rec.read.Names), Prefixes: distinct(rec.read.Prefixes)}
	if got := layout.EnvInputs(); !slices.Equal(got.Names, read.Names) || !slices.Equal(got.Prefixes, read.Prefixes) {
		t.Errorf(errEnvRead, name, read, got)
	}
}

func checkInputs(t *testing.T, name string, fsys fstest.MapFS, env map[string]string) {
	t.Helper()
	checkEnvInputs(t, name, fsys, env)
	layout := locate(t, fsys, env)
	inputs := layout.Inputs()
	files := hostFiles(fsys)
	if _, opened := loadRecorded(t, name, files, env, layout); len(opened) == 0 || len(opened) > len(inputs) || !slices.Equal(opened, inputs[:len(opened)]) {
		t.Errorf(errOpened, name, opened, inputs)
	}
	emptyMap := file(fixture(t, emptyMapFixture))
	maps := filepath.Join(layout.VendorDir, composer.GeneratedDir)
	for _, p := range inputs {
		if filepath.Dir(p) == maps {
			files[hostfs.Name(p)] = emptyMap
		}
	}
	a, opened := loadRecorded(t, name, files, env, layout)
	if !slices.Equal(opened, inputs) {
		t.Errorf(errOpened, name, opened, inputs)
	}
	if a.Source() != composer.Generated {
		t.Errorf(errInputsSource, name, a.Source())
	}
}

func locateError(t *testing.T, name string) error {
	t.Helper()
	switch name {
	case settingError:
		return composer.ErrSetting
	case environmentError:
		return composer.ErrEnvironment
	case configSourceError:
		return composer.ErrConfigSource
	case schemaError:
		return composer.ErrSchema
	case rootPackageError:
		return composer.ErrRootPackage
	}
	t.Fatalf(errUnknownError, name)
	return nil
}

func TestLocateErrors(t *testing.T) {
	for _, c := range envCases(t, locateErrorCases, 4) {
		want := locateError(t, c.fields[1])
		fsys := fstest.MapFS{composer.ManifestFile: file(c.fields[2])}
		if global := c.fields[3]; global != token.TextNone {
			fsys[path.Join(isolatedHome, composer.GlobalConfigFile)] = file(global)
		}
		checkLocateError(t, c.fields[0], want, host(fsys, c.env))
	}
	for _, c := range envCases(t, fileErrorCases, 4) {
		fsys := fstest.MapFS{composer.ManifestFile: file(emptyJSON), c.fields[2]: file(c.fields[3])}
		checkLocateError(t, c.fields[0], locateError(t, c.fields[1]), host(fsys, c.env))
	}
}

func checkLocateError(t *testing.T, name string, want error, h composer.Host) {
	t.Helper()
	if _, err := composer.Locate(h, projectDir); !errors.Is(err, want) {
		t.Errorf(errLocateFailure, name, err, want)
	}
	if _, err := composer.Load(h, projectDir); !errors.Is(err, want) {
		t.Errorf(errLocateFailure, name, err, want)
	}
}

func symlinkFS(t *testing.T) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{}
	for _, e := range casefile.Fixed(t, symlinkTree, 3) {
		switch e[1] {
		case entryFile:
			files[hostfs.Name(abs(e[0]))] = file(e[2])
		case entryLink:
			files[hostfs.Name(abs(e[0]))] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte(e[2])}
		default:
			t.Fatalf(errUnknownEntry, symlinkTree, e[1])
		}
	}
	return files
}

func TestSymlinkLayouts(t *testing.T) {
	files := symlinkFS(t)
	for _, c := range envCases(t, symlinkLayoutCases, 7) {
		name, dir := c.fields[0], abs(c.fields[1])
		h := withEnv(files, c.env)
		if c.fields[2] != token.TextNone {
			want := locateError(t, c.fields[2])
			if _, err := composer.Locate(h, dir); !errors.Is(err, want) {
				t.Errorf(errLocateFailure, name, err, want)
			}
			continue
		}
		layout, err := composer.Locate(h, dir)
		if err != nil {
			t.Errorf(errSymlinkLocate, name, err)
			continue
		}
		if layout.Dir != abs(c.fields[3]) || layout.Manifest != abs(c.fields[4]) || layout.Lock() != abs(c.fields[5]) || layout.VendorDir != abs(c.fields[6]) {
			t.Errorf(errSymlinkLayout, name, layout.Dir, layout.Manifest, layout.Lock(), layout.VendorDir)
		}
	}
}

func TestBinDirs(t *testing.T) {
	for _, c := range envCases(t, binDirCases, 3) {
		layout, err := composer.Locate(host(fstest.MapFS{composer.ManifestFile: file(c.fields[1])}, c.env), projectDir)
		if err != nil || layout.BinDir != abs(c.fields[2]) {
			t.Errorf(errBinDir, c.fields[0], layout.BinDir, err)
		}
	}
	bare, err := composer.Bare(host(fstest.MapFS{}, nil), projectDir)
	if err != nil || bare.Layout().BinDir != abs(composer.BinDir) {
		t.Errorf(errBinDir, binDirCases, bare.Layout().BinDir, err)
	}
}

func TestCredentials(t *testing.T) {
	for _, c := range casefile.Fixed(t, credentialCases, 3) {
		fsys := fstest.MapFS{composer.ManifestFile: file(emptyJSON), path.Join(isolatedHome, composer.AuthFile): file(c[1])}
		if c[2] != token.TextNone {
			fsys[composer.AuthFile] = file(c[2])
		}
		h := host(fsys, nil)
		if c[0] != token.TextNone {
			checkLocateError(t, c[1]+c[2], locateError(t, c[0]), h)
			continue
		}
		if _, err := composer.Load(h, projectDir); err != nil {
			t.Errorf(errCredentialLoaded, c[1], c[2], err)
		}
	}
}

func TestTLS(t *testing.T) {
	for _, c := range envCases(t, tlsCases, 5) {
		name := c.fields[0]
		fsys := fstest.MapFS{composer.ManifestFile: file(c.fields[2])}
		if p := c.fields[3]; p != token.TextNone {
			contents := token.TextNone
			if f := c.fields[4]; f != token.TextNone {
				contents = fixture(t, path.Join(tlsFixtures, f))
			}
			fsys[p] = file(contents)
		}
		if c.fields[1] != token.TextNone {
			checkLocateError(t, name, locateError(t, c.fields[1]), host(fsys, c.env))
			continue
		}
		checkInputs(t, name, fsys, c.env)
	}
}

func TestRootPackages(t *testing.T) {
	for _, c := range envCases(t, rootPackageCases, 2) {
		h := host(fstest.MapFS{composer.ManifestFile: file(c.fields[1])}, c.env)
		if c.fields[0] != token.TextNone {
			checkLocateError(t, c.fields[1], locateError(t, c.fields[0]), h)
			continue
		}
		if _, err := composer.Load(h, projectDir); err != nil {
			t.Errorf(errLocateFailure, c.fields[1], err, nil)
		}
	}
}

func TestGlobalComposer(t *testing.T) {
	for _, c := range envCases(t, globalComposerCases, 4) {
		name := c.fields[0]
		fsys := fstest.MapFS{composer.ManifestFile: file(emptyJSON)}
		for _, f := range [...][2]string{{composer.ManifestFile, c.fields[2]}, {composer.GlobalConfigFile, c.fields[3]}} {
			if f[1] != token.TextNone {
				fsys[path.Join(isolatedHome, f[0])] = file(f[1])
			}
		}
		if c.fields[1] != token.TextNone {
			checkLocateError(t, name, locateError(t, c.fields[1]), host(fsys, c.env))
			continue
		}
		checkInputs(t, name, fsys, c.env)
	}
}

func TestLinkedGlobalComposer(t *testing.T) {
	for _, c := range casefile.Fixed(t, globalLinkCases, 4) {
		name := c[0]
		target := path.Join(linkedGlobalDir, composer.ManifestFile)
		fsys := fstest.MapFS{
			composer.ManifestFile:                          file(emptyJSON),
			path.Join(isolatedHome, composer.ManifestFile): &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte(path.Join(token.TextParentDir, target))},
			target: file(c[2]),
		}
		if c[3] != token.TextNone {
			fsys[path.Join(linkedGlobalDir, composer.AuthFile)] = file(c[3])
		}
		if c[1] != token.TextNone {
			checkLocateError(t, name, locateError(t, c[1]), host(fsys, nil))
			continue
		}
		checkInputs(t, name, fsys, nil)
	}
}
