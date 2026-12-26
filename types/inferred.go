package types

import "github.com/stubbedev/phpkit/token"

// Inferred is the type to keep of what a body gives: what code writes as one
// value is not taken as the only one, and a union accepts what any member of it
// accepts, as nobody declared the others.
func (a *Arena) Inferred(t Type) Type {
	if t.Kind() == KindTrue || t.Kind() == KindFalse {
		return a.Bool()
	}
	defer a.Relate().Done()
	return a.inferredPart(t)
}

func (a *Arena) inferredPart(t Type) Type {
	return a.mapped(t, mapping{replace: a.inferredAtom, lenient: true, shared: &shared{}})
}

func (a *Arena) inferredAtom(atom Type) (Type, bool) {
	switch atom.Kind() {
	case KindIntLit:
		return a.Int(), true
	case KindFloatLit:
		return a.Float(), true
	case KindStringLit:
		if atom.Literal() == token.TextNone {
			return a.String(Literal), true
		}
		return a.String(literalFlags(atom.Literal()) &^ decimalFlags), true
	case KindShapeItem:
		return a.withValue(atom, a.inferredPart(atom.Value())), true
	case KindCallable:
		return atom, true
	}
	return Type{}, false
}

func holdsKeys(k Kind) bool { return k == KindArray || k == KindShape }

// withDecimalKeys adds the integers that PHP makes of strings like '1' when they
// are keys, which only code that declares the key a string can leave out.
func (a *Arena) withDecimalKeys(written, key Type) Type {
	for atom := range written.Atoms() {
		if atom.Kind() == KindString && atom.StringFlags()&NonDecimalInt == 0 {
			return a.Benevolent(key, a.Int())
		}
	}
	return key
}
