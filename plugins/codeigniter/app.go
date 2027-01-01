package codeigniter

import (
	"slices"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
)

type App struct {
	namespace string
	models    []string
	schemas   map[string][]field
}

// Discover reads the models and tables of an application. A project that names no
// APP_NAMESPACE is a library that works with CodeIgniter, and has none.
func Discover(p plugins.Project) (*App, error) {
	app := &App{schemas: map[string][]field{}}
	reading := coding.Reading[findings]{By: name, Find: find, Code: (*findings).code, Reads: Reads, Take: app.take}
	if err := reading.Over(hostfs.NewReader(p.Host.FS), p.Sources); err != nil {
		return nil, err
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
