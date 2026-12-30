package doctrine

import (
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

// Entity is a class that is mapped, by attributes, annotations or XML. A Document is one of the ODM, and a
// Superclass has fields for its heirs and no table.
type Entity struct {
	Class, Repository    string
	Document, Superclass bool
	Fields               []Field
}

// Field is a mapped property. Type is as the mapping writes it: a name, or a constant such as
// Doctrine\DBAL\Types\Types::STRING. It is empty when the type of the property tells. Target is the class that
// an association leads to.
type Field struct {
	Name, Type, Enum, Target string
	Many, Nullable           bool
}

// Entities gives what is mapped, in the order of the classes. The fields of ancestors are with those.
func (m *App) Entities() iter.Seq[Entity] {
	mapped := slices.SortedStableFunc(slices.Values(m.entities), func(a, b entity) int { return strings.Compare(a.class, b.class) })
	return func(yield func(Entity) bool) {
		for _, e := range mapped {
			of := Entity{Class: e.class, Repository: e.repository, Document: e.manager == odm, Superclass: e.superclass, Fields: make([]Field, len(e.fields))}
			for i, f := range e.fields {
				of.Fields[i] = Field{Name: f.name, Type: f.typ.text(), Enum: f.enum, Target: f.target, Many: f.link == toMany, Nullable: f.nullable}
			}
			if !yield(of) {
				return
			}
		}
	}
}

func (c constRef) text() string {
	if c.class == token.TextNone {
		return c.name
	}
	return c.class + token.TextDoubleColon + c.name
}
