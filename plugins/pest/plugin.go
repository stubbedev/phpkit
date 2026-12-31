// Package pest finds the tests of Pest: what test(), it(), describe() and their like declare, with
// what tests/Pest.php and the hooks and settings of a file add to them.
//
// Pest makes a class of each file and hands it to PHPUnit, so the settings of a project and the IDs
// of its tests are PHPUnit's. A test class that a project has beside them is found by the plugin
// for PHPUnit.
package pest

import (
	"errors"
	"io/fs"
	"path/filepath"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/tests"
)

const (
	name           = "pest"
	packagePest    = "pestphp/pest"
	testsDirectory = "tests"
	fileConfig     = "Pest.php"
	fileDatasets   = "Datasets.php"
	dirDatasets    = "Datasets"
)

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packagePest}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Tests: NewRunner(p)}, nil
	}}
}

// Runner reads tests as Pest does.
type Runner struct {
	phpunit.Runner
	project plugins.Project
}

func NewRunner(p plugins.Project) Runner {
	return Runner{Runner: phpunit.NewRunner(p), project: p}
}

func (r Runner) Open(cb *codex.Codebase, files tests.Files) (tests.Finder, error) {
	f := &finder{cb: cb, files: files, dir: r.project.Autoload.Dir(), version: r.project.Version}
	config, err := f.read(filepath.Join(f.dir, testsDirectory, fileConfig))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	f.shared = config.uses
	f.sharedUnread = config.unread
	return f, nil
}
