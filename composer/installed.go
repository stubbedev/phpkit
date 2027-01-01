package composer

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	installedFile  = "installed.json"
	emptyJSONArray = "[]"
)

// Package is a package that is installed.
type Package struct {
	Name string
	Dir  string
	// Version is as its authors write it, such as v1.2.3 or dev-main.
	Version string
	// Requires are the names of the packages and extensions that it says it needs, sorted.
	Requires []string
	// Replaces are the names of the packages that it says it has within itself, sorted. They are not installed on their own.
	Replaces []string
	Extra    json.RawMessage
}

// Has tells whether the package is the one of a name, or has that within itself.
func (p Package) Has(name string) bool { return p.Name == name || slices.Contains(p.Replaces, name) }

// linked reads the names of an object, and none where PHP wrote an empty array.
type linked []string

func (r *linked) UnmarshalJSON(data []byte) error {
	if string(data) == emptyJSONArray {
		return nil
	}
	var versions map[string]json.RawMessage
	if err := json.Unmarshal(data, &versions); err != nil {
		return err
	}
	*r = slices.Sorted(maps.Keys(versions))
	return nil
}

type installedPackage struct {
	Name        string          `json:"name"`
	Version     string          `json:"version"`
	InstallPath string          `json:"install-path"`
	Require     linked          `json:"require"`
	Replace     linked          `json:"replace"`
	Extra       json.RawMessage `json:"extra"`
}

type installed []installedPackage

func (p *installed) UnmarshalJSON(data []byte) error {
	var current struct {
		Packages []installedPackage `json:"packages"`
	}
	if err := json.Unmarshal(data, &current); err == nil {
		*p = current.Packages
		return nil
	}
	var legacy []installedPackage
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	*p = legacy
	return nil
}

// Installed reads the packages that Composer lists in the vendor directory, with where each
// of them is.
func Installed(fsys fs.FS, vendorDir string) ([]Package, error) {
	name := Layout{VendorDir: vendorDir}.Installed()
	dir := filepath.Dir(name)
	data, err := hostfs.ReadFile(fsys, name)
	if err != nil {
		return nil, hostfs.ReadError(name, err)
	}
	var list installed
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf(errDecoding, name, err)
	}
	packages := make([]Package, len(list))
	for i, p := range list {
		pkgDir := filepath.Join(vendorDir, filepath.FromSlash(p.Name))
		if p.InstallPath != token.TextNone {
			pkgDir = resolve(dir, p.InstallPath)
		}
		packages[i] = Package{Name: p.Name, Dir: pkgDir, Version: p.Version, Requires: p.Require, Replaces: p.Replace, Extra: p.Extra}
	}
	return packages, nil
}
