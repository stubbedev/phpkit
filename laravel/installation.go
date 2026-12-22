package laravel

import (
	"io/fs"
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/composer"
)

// Installation is the laravel/framework a project installed, in Dir.
type Installation struct {
	Dir      string
	fsys     fs.FS
	autoload *composer.Autoload
	env      func(name string) (string, bool)
	packages []composer.Package
}

// Locate finds laravel/framework among the packages Composer installed. The
// error is ErrNotLaravel when it is not one of them.
func Locate(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool), packages []composer.Package) (Installation, error) {
	i := slices.IndexFunc(packages, func(p composer.Package) bool { return p.Name == FrameworkPackage })
	if i < 0 {
		return Installation{}, ErrNotLaravel
	}
	return Installation{Dir: packages[i].Dir, fsys: fsys, autoload: autoload, env: env, packages: packages}, nil
}

// Aliases gives the configured aliases with those of the discovered packages.
func (r Installation) Aliases() (Aliases, error) {
	aliases, err := r.ConfiguredAliases()
	if err != nil {
		return nil, err
	}
	manifest, err := r.manifest()
	if err != nil {
		return nil, err
	}
	discovered, err := manifest.aliases()
	if err != nil {
		return nil, err
	}
	maps.Copy(aliases, discovered)
	return aliases, nil
}

// Providers gives the service providers package discovery registers.
func (r Installation) Providers() ([]string, error) {
	manifest, err := r.manifest()
	if err != nil {
		return nil, err
	}
	return manifest.providers()
}
