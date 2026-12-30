package laminas

import (
	"iter"

	"github.com/stubbedev/phpkit/plugins/extension"
)

// Entry is what the configuration registers with a manager of services, which Manager names by its class. Value is
// the name that an alias stands for, or else a class. It is empty for a factory that is no name of a class.
type Entry struct {
	Manager     string
	Kind        EntryKind
	Name, Value string
}

// Entries gives what is registered, by manager, kind and name.
func (app *App) Entries() iter.Seq[Entry] {
	return func(yield func(Entry) bool) {
		for s := range app.registries {
			for kind, entries := range app.registries[s] {
				of := func(name, value string) Entry {
					return Entry{Manager: sections[s].manager, Kind: EntryKind(kind), Name: name, Value: value}
				}
				for e := range extension.InOrder(entries, of) {
					if !yield(e) {
						return
					}
				}
			}
		}
	}
}
