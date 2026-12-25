package types

const joinedOrigin = flagJoined | flagJoinedItems

var itemless = kinds(KindNamed, KindObject, KindObjectShape, KindCallable, KindIntersection, KindTemplate, KindVoid, KindNever)

func (t Type) Joined() bool { return t.Kind() == KindMixed && t.has(flagJoined) }

func (a *Arena) Union(ts ...Type) Type { return a.joinedFrom(a.union(ts), ts...) }

func (a *Arena) joinedFrom(u Type, ts ...Type) Type {
	if !a.apart || u.Kind() != KindMixed {
		return u
	}
	var beside flag
	for _, t := range ts {
		beside |= besideMixed(t)
	}
	return a.joinedMixed(u, beside)
}

func (a *Arena) UnionInMixed(ts ...Type) Type { return a.union(ts) }

func (a *Arena) Unjoined(t Type) Type {
	if !t.Joined() {
		return t
	}
	return a.add(node{kind: KindMixed, aux: uint8(t.Mixed()), flags: t.n().flags & mixedOrigin &^ joinedOrigin, a: t.n().a})
}

func (a *Arena) MixedItem(item, container Type) Type {
	if !container.Joined() || !container.has(flagJoinedItems) {
		return item
	}
	return a.joinedMixed(item, flagJoined)
}

func (a *Arena) joinedMixed(m Type, joined flag) Type {
	if m.n().flags|joined == m.n().flags {
		return m
	}
	return a.add(node{kind: KindMixed, aux: uint8(m.Mixed()), flags: m.n().flags&mixedOrigin | joined, a: m.n().a})
}

func besideMixed(t Type) flag {
	var beside flag
	for atom := range t.Atoms() {
		switch {
		case atom.Kind() == KindMixed:
			beside |= atom.n().flags & joinedOrigin
		case atom.Kind() == KindNever:
		case typedItems(atom):
			beside |= joinedOrigin
		default:
			beside |= flagJoined
		}
	}
	return beside
}

func typedItems(atom Type) bool {
	switch {
	case atom.Kind() == KindShape:
		for item := range atom.Elems() {
			if !unknownValue(item.Value()) {
				return true
			}
		}
		return false
	case elementKinds.has(atom.Kind()):
		return !unknownValue(atom.Value())
	}
	return !itemless.has(atom.Kind())
}

func unknownValue(t Type) bool { return t.IsNil() || t.Kind() == KindMixed && !t.Joined() }
