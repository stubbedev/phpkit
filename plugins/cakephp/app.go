package cakephp

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
)

const (
	configDir    = "config"
	appConfig    = "app.php"
	appKey       = "App"
	namespaceKey = "namespace"
)

type table struct {
	associations []association
	behaviors    []string
	entity       string
	name         string
}

type App struct {
	namespace string
	tables    map[string]*table
	schemas   map[string]map[string]column
}

// Discover reads the tables of an application. A project without a config is a library that
// works with CakePHP, whose classes are found under no namespace but that of the framework.
func Discover(p plugins.Project) (*App, error) {
	app := &App{tables: map[string]*table{}, schemas: map[string]map[string]column{}}
	if err := app.readNamespace(p.Host.FS, filepath.Join(p.Autoload.Dir(), configDir, appConfig)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	reading := coding.Reading[findings]{By: name, Find: find, Code: (*findings).code, Reads: Reads, Take: app.take}
	if err := reading.Over(hostfs.NewReader(p.Host.FS), p.Sources); err != nil {
		return nil, err
	}
	return app, nil
}

func (app *App) readNamespace(fsys fs.FS, path string) error {
	f, err := phpfile.Open(fsys, path)
	if err != nil {
		return err
	}
	return errors.Join(app.namespaceOf(f), f.Close())
}

func (app *App) namespaceOf(f *phpfile.File) error {
	root, err := f.Returned()
	if err != nil {
		return err
	}
	settings, ok := f.ArrayItem(root, appKey)
	if !ok {
		return fmt.Errorf(errNoNamespace, f.Name)
	}
	text, ok := f.TextItem(settings, namespaceKey)
	if !ok {
		return fmt.Errorf(errNoNamespace, f.Name)
	}
	app.namespace = strings.Clone(text)
	return nil
}

func (app *App) table(class string) *table {
	t, ok := app.tables[class]
	if !ok {
		t = &table{}
		app.tables[class] = t
	}
	return t
}

func (app *App) schema(table string) map[string]column {
	s, ok := app.schemas[table]
	if !ok {
		s = map[string]column{}
		app.schemas[table] = s
	}
	return s
}
