package composer_test

import (
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	outermostCases = "outermost.txt"
	ownerCases     = "owners.txt"
	ownerInstalled = "owners_installed.json"
	ownerManifest  = "owners_composer.json"
	noDirectory    = "none"
	errOutermost   = "%s up to %q: %q, want %q"
	errOwner       = "%s is of %q, want %q"
)

func TestPackageOf(t *testing.T) {
	h := host(fstest.MapFS{composer.ManifestFile: file(fixture(t, ownerManifest)), generatedFile(composer.VendorDir, composer.InstalledFile): file(fixture(t, ownerInstalled))}, nil)
	a, err := composer.Load(h, projectDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range casefile.Fixed(t, ownerCases, 2) {
		got, err := a.PackageOf(h.FS, abs(c[0]))
		if err != nil {
			t.Fatal(err)
		}
		if got != c[1] {
			t.Errorf(errOwner, c[0], got, c[1])
		}
	}
}

func TestOutermost(t *testing.T) {
	for _, c := range casefile.Read(t, outermostCases) {
		files := fstest.MapFS{}
		for _, name := range c[3:] {
			files[name] = file(token.TextNone)
		}
		want := token.TextNone
		if c[2] != noDirectory {
			want = abs(c[2])
		}
		got, ok := composer.Outermost(hostFiles(files), abs(c[0]), abs(c[1]))
		if got != want || ok != (want != token.TextNone) {
			t.Errorf(errOutermost, c[1], c[0], got, want)
		}
	}
}
