package yii

import (
	"cmp"
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/plugins/extension"
)

// Component is one of the application's components, with each class that a configuration gives it.
type Component struct {
	ID      string
	Classes []string
}

// Definition is the class that the container makes for an id.
type Definition struct{ ID, Class string }

// Behaviors are the classes that behaviors() of a class attaches to it.
type Behaviors struct {
	Class   string
	Classes []string
}

// Relation is a getter of an active record that leads to one or, with Many, to several of another.
type Relation struct {
	Class, Getter, Model string
	Many                 bool
}

func (app *App) Components() iter.Seq[Component] {
	return extension.InOrder(app.components, func(id string, classes []string) Component { return Component{ID: id, Classes: classes} })
}

func (app *App) Definitions() iter.Seq[Definition] {
	return extension.InOrder(app.definitions, func(id, class string) Definition { return Definition{ID: id, Class: class} })
}

// Identities gives the classes of the users that the configurations name.
func (app *App) Identities() iter.Seq[string] { return slices.Values(app.identities) }

func (app *App) Behaviors() iter.Seq[Behaviors] {
	return extension.InOrder(app.behaviors, func(class string, classes []string) Behaviors { return Behaviors{Class: class, Classes: classes} })
}

func (app *App) Relations() iter.Seq[Relation] {
	relations := make([]Relation, 0, len(app.relations))
	for of, r := range app.relations {
		relations = append(relations, Relation{Class: of.Class, Getter: r.getter, Model: r.model, Many: r.many})
	}
	slices.SortFunc(relations, func(a, b Relation) int {
		return cmp.Or(strings.Compare(a.Class, b.Class), strings.Compare(a.Getter, b.Getter))
	})
	return slices.Values(relations)
}
