package project

import (
	"errors"
	"fmt"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/token"
)

// Root says where a project is and how to read it. Dir is absolute. Every file
// is read through Host.FS.
type Root struct {
	Host    composer.Host
	Dir     string
	Version token.Version
}

// Autoload loads Composer's rules for the project. One without a composer.json has none.
func (r Root) Autoload() (*composer.Autoload, error) {
	autoload, err := composer.Load(r.Host, r.Dir)
	if errors.Is(err, composer.ErrNoManifest) {
		autoload, err = composer.Bare(r.Host, r.Dir)
	}
	if err != nil {
		return nil, fmt.Errorf(errAutoload, r.Dir, err)
	}
	return autoload, nil
}

// Sources loads Composer's autoload rules and lists the PHP files of the
// project and its packages.
func (r Root) Sources() (*composer.Autoload, []string, error) {
	autoload, err := r.Autoload()
	if err != nil {
		return nil, nil, err
	}
	sources, err := r.SourcesOf(autoload)
	return autoload, sources, err
}

// SourcesOf lists the PHP files of the project and its packages.
func (r Root) SourcesOf(autoload *composer.Autoload) ([]string, error) {
	sources, err := Workspace{FS: r.Host.FS, Dir: r.Dir, Autoload: autoload, Version: r.Version}.Sources()
	if err != nil {
		return nil, fmt.Errorf(errSources, r.Dir, err)
	}
	return sources, nil
}

// Index maps every declaration of the project to its file.
func (r Root) Index() (*Index, error) {
	autoload, sources, err := r.Sources()
	if err != nil {
		return nil, err
	}
	index := New(autoload, r.Version)
	if err := index.Parse(r.Host.FS, sources); err != nil {
		return nil, fmt.Errorf(errIndexing, r.Dir, err)
	}
	return index, nil
}
