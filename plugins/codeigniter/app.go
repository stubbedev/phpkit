package codeigniter

import (
	"errors"
	"io/fs"
	"slices"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

type App struct {
	namespace string
	models    []string
	schemas   map[string][]field
}

func Discover(fsys fs.FS, sources []string) (*App, error) {
	app := &App{schemas: map[string][]field{}}
	if err := phpfile.Scan(hostfs.NewReader(fsys), sources, interesting, app.scan); err != nil {
		return nil, err
	}
	if app.namespace == token.TextNone {
		return nil, errors.New(errNoNamespace)
	}
	slices.Sort(app.models)
	app.models = slices.Compact(app.models)
	return app, nil
}

func (app *App) field(table, name string) (column, bool) {
	for _, f := range app.schemas[table] {
		if f.name == name {
			return f.column, true
		}
	}
	return column{}, false
}
