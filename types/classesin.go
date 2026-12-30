package types

import "iter"

// ClassesIn gives the classes of the objects that a value of a type may be or hold, and of those
// that a string names, each once: of array<string, list<User>|null> the class User.
func ClassesIn(t Type) iter.Seq[string] {
	return func(yield func(string) bool) {
		given := map[string]struct{}{}
		classesIn(t, func(class string) bool {
			if _, twice := given[class]; twice {
				return true
			}
			given[class] = struct{}{}
			return yield(class)
		})
	}
}

func classesIn(t Type, yield func(string) bool) bool {
	if t.IsNil() {
		return true
	}
	for atom := range t.Atoms() {
		more := true
		switch atom.Kind() {
		case KindNamed, KindEnumCase, KindClassStringLit:
			more = yield(atom.Class())
		case KindArray, KindList, KindIterable:
			more = classesIn(atom.Value(), yield)
		case KindShape:
			for item := range atom.Elems() {
				if more = classesIn(item.Value(), yield); !more {
					return false
				}
			}
			more = classesIn(atom.Value(), yield)
		case KindIntersection:
			for part := range atom.Elems() {
				if more = classesIn(part, yield); !more {
					return false
				}
			}
		case KindTemplate:
			more = classesIn(atom.Bound(), yield)
		case KindClassString:
			more = classesIn(atom.Of(), yield)
		}
		if !more {
			return false
		}
	}
	return true
}
