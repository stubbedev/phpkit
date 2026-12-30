package types

import "iter"

// KnownKey is one that an array is known to have, or may have if Optional is set.
type KnownKey struct {
	Name     string
	Value    Type
	Optional bool
}

// KnownKeys gives the string keys that a value of a type is known to have, each once, with the type that
// it has first.
func KnownKeys(t Type) iter.Seq[KnownKey] {
	return func(yield func(KnownKey) bool) {
		if t.IsNil() {
			return
		}
		given := map[string]struct{}{}
		for atom := range t.Atoms() {
			if atom.Kind() != KindShape {
				continue
			}
			for item := range atom.Elems() {
				name, ok := item.Key().StringValue()
				if _, twice := given[name]; !ok || twice {
					continue
				}
				given[name] = struct{}{}
				if !yield(KnownKey{Name: name, Value: item.Value(), Optional: item.Optional()}) {
					return
				}
			}
		}
	}
}
