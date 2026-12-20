package types

func (a *Arena) Unfold(t Type) Type {
	if t.Kind() != KindRecursive {
		return a.Import(t)
	}
	return a.substitute(t.Body(), t, 1)
}

func (a *Arena) substitute(body, with Type, level uint32) Type {
	return a.Map(body, func(atom Type) (Type, bool) {
		switch atom.Kind() {
		case KindRecursive:
			return a.Recursive(a.substitute(atom.Body(), with, level+1)), true
		case KindRecursion:
			switch l := atom.Level(); {
			case l == level:
				return a.shift(with, level-1, 0), true
			case l > level:
				return a.Recursion(l - 1), true
			}
		}
		return Type{}, false
	})
}

func (a *Arena) shift(t Type, by, bound uint32) Type {
	if by == 0 {
		return a.Import(t)
	}
	return a.Map(t, func(atom Type) (Type, bool) {
		switch atom.Kind() {
		case KindRecursive:
			return a.Recursive(a.shift(atom.Body(), by, bound+1)), true
		case KindRecursion:
			if l := atom.Level(); l > bound {
				return a.Recursion(l + by), true
			}
		}
		return Type{}, false
	})
}

func (a *Arena) RecursiveOver(body Type, self func(Type) bool) (Type, bool) {
	return a.enclose(a.bindSelf(body, self, 1))
}

func (a *Arena) bindSelf(t Type, self func(Type) bool, level uint32) Type {
	return a.Map(t, func(atom Type) (Type, bool) {
		switch {
		case self(atom):
			return a.Recursion(level), true
		case atom.Kind() == KindRecursive:
			return a.Recursive(a.bindSelf(atom.Body(), self, level+1)), true
		}
		return Type{}, false
	})
}

func (a *Arena) enclose(body Type) (Type, bool) {
	switch {
	case !refersTo(body, 1):
		return a.Import(body), true
	case !guarded(body):
		return Type{}, false
	}
	return a.Recursive(body), true
}

func refersTo(t Type, level uint32) bool {
	found := false
	t.Walk(func(atom Type) bool {
		switch atom.Kind() {
		case KindRecursion:
			found = found || atom.Level() == level
		case KindRecursive:
			found = found || refersTo(atom.Body(), level+1)
			return false
		}
		return !found
	})
	return found
}

func guarded(body Type) bool {
	for atom := range body.Atoms() {
		switch atom.Kind() {
		case KindRecursion:
			if atom.Level() == 1 {
				return false
			}
		case KindIntersection, KindConditional, KindOperator:
			for part := range atom.Elems() {
				if !guarded(part) {
					return false
				}
			}
		}
	}
	return true
}
