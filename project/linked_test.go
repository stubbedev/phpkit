package project_test

import (
	"io/fs"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/hostfstest"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
)

const (
	linkedDir     = "linked"
	linkedLinks   = "linked_links.txt"
	linkedSources = "linked_sources.txt"
	linkedClasses = "linked_classes.txt"
	linkedWay     = "way"
	dependency    = "dependency"
	includingFile = projectName + "src/Main.php"
	includedFile  = projectName + "packages/lib/functions.php"
	errVendored   = "%s through %s: vendored %t"
	errReached    = "%s through %s: in the index %t"
	errClassFile  = "%s through %s: autoloaded from %s, in %s, declared once %t, want %s"
)

func linkedFS(t *testing.T) fstest.MapFS {
	t.Helper()
	files := hostfstest.FS(load(t, linkedDir))
	for _, l := range casefile.Fixed(t, linkedLinks, 2) {
		files[hostfs.Name(hostfstest.Path(l[0]))] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte(l[1])}
	}
	return files
}

func TestOneFileKnownByTwoPathsIsOneFile(t *testing.T) {
	files := linkedFS(t)
	sources := casefile.Fixed(t, linkedSources, 3)
	want := make([]string, len(sources))
	for i, s := range sources {
		want[i] = hostfstest.Path(s[0])
	}
	for _, dir := range []string{projectDir, hostfstest.Path(linkedWay)} {
		root := project.Root{Host: composertest.Host(t, files), Dir: dir, Version: token.Latest}
		autoload, got, err := root.Sources()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, want) {
			t.Errorf(errSourcesNot, got, want)
		}
		x := project.New(autoload, root.Version)
		if err := x.Parse(files, got); err != nil {
			t.Fatal(err)
		}
		for i, s := range sources {
			if vendored := autoload.Vendored(want[i]); vendored != (s[1] == dependency) {
				t.Errorf(errVendored, s[0], dir, vendored)
			}
			led := filepath.Join(dir, filepath.FromSlash(s[2]))
			if _, found := x.Table(led); !found || x.Physical(led) != want[i] {
				t.Errorf(errReached, led, dir, found)
			}
		}
		for _, c := range casefile.Fixed(t, linkedClasses, 2) {
			file, _ := x.AutoloadFile(c[0])
			declared, _ := class(x, c[0])
			if once := x.OnlyClass(c[0]); !once || file != hostfstest.Path(c[1]) || declared != file {
				t.Errorf(errClassFile, c[0], dir, file, declared, once, c[1])
			}
		}
		checkPaths(t, linkIncludes, x.Includes(hostfstest.Path(includingFile)), []string{hostfstest.Path(includedFile)})
	}
}

func TestExcludedThroughALink(t *testing.T) {
	files := linkedFS(t)
	autoload, err := composer.Load(composertest.Host(t, files), hostfstest.Path(linkedWay))
	if err != nil {
		t.Fatal(err)
	}
	got, err := project.Workspace{FS: files, Dir: projectDir, Autoload: autoload, Excludes: []string{hostfstest.Path(linkedWay)}}.Sources()
	if want := []string{hostfstest.Path(casefile.Fixed(t, linkedSources, 3)[4][0])}; err != nil || !slices.Equal(got, want) {
		t.Errorf(errSourcesNot, got, want)
	}
}
