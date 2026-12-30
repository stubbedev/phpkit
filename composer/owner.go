package composer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

// PackageOf gives the name of the package that a file is of: a dependency, or the project itself. It
// is empty where the package has no name.
func (a *Autoload) PackageOf(fsys fs.FS, path string) (string, error) {
	if !a.Vendored(path) {
		return a.name(fsys)
	}
	packages, err := Installed(fsys, a.VendorDir())
	if err != nil {
		return token.TextNone, err
	}
	for _, p := range packages {
		if _, inside := hostfs.Within(a.Physical(p.Dir), path); inside {
			return p.Name, nil
		}
	}
	return token.TextNone, nil
}

func (a *Autoload) name(fsys fs.FS) (string, error) {
	path := a.layout.Manifest
	data, err := hostfs.ReadFile(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return token.TextNone, nil
	}
	if err != nil {
		return token.TextNone, hostfs.ReadError(path, err)
	}
	var manifest struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return token.TextNone, fmt.Errorf(errDecoding, path, err)
	}
	return manifest.Name, nil
}

// Outermost gives the highest directory with a composer.json among dir and those above it, up to top,
// or up to the root of the file system where top is empty.
func Outermost(fsys fs.FS, top, dir string) (found string, ok bool) {
	for last := token.TextNone; dir != last; dir, last = filepath.Dir(dir), dir {
		if info, err := fs.Stat(fsys, hostfs.Name(filepath.Join(dir, ManifestName))); err == nil && !info.IsDir() {
			found, ok = dir, true
		}
		if top != token.TextNone && hostfs.Same(filepath.Clean(top), dir) {
			break
		}
	}
	return found, ok
}
