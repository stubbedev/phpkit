package magento

import (
	"iter"

	named "github.com/stubbedev/phpkit/plugins/extension"
)

// Preference is the class that the object manager makes for another class or an interface.
type Preference struct{ For, Type string }

// ExtensionAttribute is what a module adds to a data interface. Name is that of the accessors without get and set.
type ExtensionAttribute struct{ Of, Name, Type string }

func (app *App) Preferences() iter.Seq[Preference] {
	return named.InOrder(app.preferences, func(_ string, p preference) Preference { return Preference{For: p.of, Type: p.typ} })
}

func (app *App) ExtensionAttributes() iter.Seq[ExtensionAttribute] {
	return func(yield func(ExtensionAttribute) bool) {
		for e := range named.InOrder(app.extended, func(_ string, e extension) extension { return e }) {
			for _, a := range e.attributes {
				if !yield(ExtensionAttribute{Of: e.of, Name: a.method, Type: a.typ}) {
					return
				}
			}
		}
	}
}
