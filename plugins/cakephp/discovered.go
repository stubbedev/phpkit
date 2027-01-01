package cakephp

import (
	"iter"
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

// Table is a table class with what its code says. Name and Entity are empty when the conventions tell.
type Table struct {
	Class, Name, Entity string
	Behaviors           []string
	Associations        []Association
}

// Association leads to another table. Method is the one that makes it, such as belongsTo, and Property that of the
// entity which holds what is associated.
type Association struct {
	Method, Alias, Target, Property string
	Many                            bool
}

// Column is a column that migrations make, with the type that the ORM gives it.
type Column struct {
	Table, Name string
	Type        types.Type
}

func (app *App) Tables() iter.Seq[Table] {
	return extension.InOrder(app.tables, func(class string, t *table) Table {
		of := Table{Class: class, Name: t.name, Entity: t.entity, Behaviors: t.behaviors, Associations: make([]Association, len(t.associations))}
		for i, a := range t.associations {
			spec := associationKinds[a.kind]
			of.Associations[i] = Association{Method: spec.method, Alias: a.alias, Target: a.target, Property: a.property, Many: spec.many}
		}
		return of
	})
}

// Columns gives the columns of all tables of the database. Their types are made in dst.
func (app *App) Columns(dst *types.Arena) iter.Seq[Column] {
	return func(yield func(Column) bool) {
		for _, table := range slices.Sorted(maps.Keys(app.schemas)) {
			of := func(name string, c column) Column { return Column{Table: table, Name: name, Type: c.of(dst)} }
			for c := range extension.InOrder(app.schemas[table], of) {
				if !yield(c) {
					return
				}
			}
		}
	}
}
