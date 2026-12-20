package composer_test

import (
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/composer"
)

const (
	manifestLayoutCases = "layout_manifest.txt"
	errManifestLayout   = "%s: manifest %s, lock %s, dir %s"
)

func locate(t *testing.T, fsys fstest.MapFS, env map[string]string) composer.Layout {
	t.Helper()
	layout, err := composer.Locate(host(fsys, env), projectDir)
	if err != nil {
		t.Fatal(err)
	}
	return layout
}

func TestLayoutManifest(t *testing.T) {
	for _, c := range envCases(t, manifestLayoutCases, 4) {
		name, at, manifest, lock := c.fields[0], c.fields[1], abs(c.fields[2]), abs(c.fields[3])
		layout := locate(t, fstest.MapFS{at: file(emptyJSON)}, c.env)
		if layout.Manifest != manifest || layout.Lock() != lock || layout.Dir != filepath.Dir(manifest) {
			t.Errorf(errManifestLayout, name, layout.Manifest, layout.Lock(), layout.Dir)
		}
	}
}
