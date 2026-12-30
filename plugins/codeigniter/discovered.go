package codeigniter

import (
	"iter"
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/types"
)

// Column is a column that migrations make, with the type that a query gives it.
type Column struct {
	Table, Name string
	Type        types.Type
}

// Models gives the classes that extend the model of the framework, its own among them.
func (app *App) Models() iter.Seq[string] { return slices.Values(app.models) }

// Columns gives the columns of all tables of the database, in their order there. Their types are made in dst.
func (app *App) Columns(dst *types.Arena) iter.Seq[Column] {
	return func(yield func(Column) bool) {
		for _, table := range slices.Sorted(maps.Keys(app.schemas)) {
			for _, f := range app.schemas[table] {
				if !yield(Column{Table: table, Name: f.name, Type: f.of(dst)}) {
					return
				}
			}
		}
	}
}
