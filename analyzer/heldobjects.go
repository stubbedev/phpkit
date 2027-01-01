package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// reachesUnnamed tells whether an object of a known class may hold, in its properties and in
// theirs, one of which it is not known what its destructor does.
func (a *Analyzer) reachesUnnamed(atom types.Type) bool {
	if atom.Kind() != types.KindNamed {
		return false
	}
	k, ok := a.classNamed(atom.Class())
	if !ok {
		return true
	}
	if a.strict&StrictAliases != 0 && !atom.Instance() && a.mayBeExtended(k) {
		return true
	}
	if reaches, known := a.foreign.reaches[k.Name()]; known {
		return reaches
	}
	walk := heldClasses{a: a, seen: []codex.Class{k}}
	reaches := false
	for at := 0; at < len(walk.seen) && !reaches; at++ {
		held := walk.seen[at]
		reaches = at > 0 && destructs(held) || walk.holdsUnnamed(held)
	}
	if reaches {
		a.foreign.reaches[k.Name()] = true
		return true
	}
	for _, held := range walk.seen {
		a.foreign.reaches[held.Name()] = false
	}
	return false
}

// destructibleWithin gives the classes with a destructor of which an object of the class may
// hold one, in its properties and in theirs, as far as those are known.
func (a *Analyzer) destructibleWithin(k codex.Class) spread {
	if found, known := a.foreign.destructible[k.Name()]; known {
		return found
	}
	walk := heldClasses{a: a, seen: append(a.foreign.held[:0], k)}
	walk.addsProperties(k)
	from := int32(len(a.foreign.destructors))
	for at := 1; at < len(walk.seen); at++ {
		held := walk.seen[at]
		if destructs(held) {
			a.foreign.destructors = append(a.foreign.destructors, held)
		}
		walk.addsProperties(held)
	}
	found := spread{from, int32(len(a.foreign.destructors))}
	a.foreign.held, a.foreign.destructible[k.Name()] = walk.seen, found
	return found
}

// addsProperties adds the classes that the properties of a class name.
func (h *heldClasses) addsProperties(k codex.Class) {
	a := h.a
	for look := range k.MembersOf(symbols.Property) {
		m := look.Member()
		if m.Flags()&symbols.Static != 0 {
			continue
		}
		held := h.typeOf(look)
		for depth := 0; depth <= deepestLeaves && !held.IsNil(); depth++ {
			for atom := range held.Atoms() {
				if atom.Kind() == types.KindNamed {
					h.addNamed(atom.Class())
				}
			}
			held = a.itemTypes(held)
		}
	}
}

// mayBeExtended tells whether an object of the class may be of a subclass that is not builtin.
func (a *Analyzer) mayBeExtended(k codex.Class) bool {
	return !a.cb.Final(k.Name()) && (!a.cb.Builtin(k.Decl().File()) || a.cb.Extended(k.Name()))
}

// heldClasses collects the classes of the objects that an object may reach.
type heldClasses struct {
	a    *Analyzer
	seen []codex.Class
	// known has the names of those seen, once they are many.
	known map[string]struct{}
	many  bool
	// apart tells that rests is to have what is asked to read the types that name more than classes, and not who asks.
	apart bool
	rests *codex.Asks
	// named are the classes that the types name, if apart.
	named []string
}

// fewClasses are so few that looking at each is less work than a map of them.
const fewClasses = 16

// begin has it start from one class, and serve again.
func (h *heldClasses) begin(a *Analyzer, k codex.Class) {
	h.a, h.seen = a, append(h.seen[:0], k)
	clear(h.known)
	h.many = false
}

func (h *heldClasses) takes(held heldNames) (unnamed bool) {
	for _, name := range held.classes {
		if k, ok := h.a.classNamed(name); ok {
			h.add(k)
		}
	}
	return held.unnamed
}

func (h *heldClasses) add(k codex.Class) {
	if !h.many {
		if slices.ContainsFunc(h.seen, func(seen codex.Class) bool { return seen.Name() == k.Name() }) {
			return
		}
		if h.seen = append(h.seen, k); len(h.seen) > fewClasses {
			if h.many = true; h.known == nil {
				h.known = make(map[string]struct{}, 2*len(h.seen))
			}
			for _, seen := range h.seen {
				h.known[seen.Name()] = struct{}{}
			}
		}
		return
	}
	if _, twice := h.known[k.Name()]; !twice {
		h.known[k.Name()] = struct{}{}
		h.seen = append(h.seen, k)
	}
}

// typeOf gives the type of a property.
func (h *heldClasses) typeOf(look codex.Lookup) types.Type {
	a := h.a
	if m := look.Member(); h.apart && (!a.namesClassesOnly(m.Native()) || !a.namesClassesOnly(m.DocType())) {
		if h.rests == nil {
			h.rests = codex.NewAsks()
		}
		defer a.notingIn(h.rests)()
	}
	return a.expand(a.memberType(look))
}

// namesClassesOnly tells whether a type as it is written names nothing but classes that there are, and not a constant or an
// alias.
func (a *Analyzer) namesClassesOnly(t types.Type) bool {
	only := true
	t.Walk(func(part types.Type) bool {
		switch part.Kind() {
		case types.KindNamed:
			_, known := a.cb.Class(part.Class())
			only = only && known
		case types.KindUnion, types.KindIntersection, types.KindArray, types.KindList, types.KindIterable, types.KindNull, types.KindMixed, types.KindObject:
		default:
			only = only && isScalar(part)
		}
		return only
	})
	return only
}

func (h *heldClasses) holdsUnnamed(k codex.Class) bool {
	a := h.a
	switch {
	case k.Decl().Kind() == symbols.Enum:
		return false
	case k.Decl().Kind() == symbols.Interface:
		permitted, sealed := nativelySealed[k.Name()]
		return !sealed || slices.ContainsFunc(permitted, func(class string) bool { return h.addNamed(class) })
	case a.inheritsUnknown(k), k.Extends(token.TextThrowable), !a.declaresProperties(a.arena.Named(k.Name(), types.Exact)):
		return true
	case a.cb.Builtin(k.Decl().File()):
		return h.takesUnnamed(k)
	}
	for look := range k.MembersOf(symbols.Property) {
		m := look.Member()
		if m.Flags()&symbols.Static == 0 && h.adds(h.typeOf(look), 0) {
			return true
		}
	}
	return false
}

// takesUnnamed tells whether a method of a builtin class is given a value that may be or hold
// an object of a class that is not known, which the object may keep.
func (h *heldClasses) takesUnnamed(k codex.Class) bool {
	for look := range k.MembersOf(symbols.Method) {
		m := look.Member()
		if m.Flags()&symbols.Static != 0 || slices.Contains(restoringMethods[:], token.ToLowerASCII(m.Name())) {
			continue
		}
		for p := range m.Params() {
			if h.adds(h.a.expand(h.a.arena.Import(p.Type())), 0) {
				return true
			}
		}
	}
	return false
}

// restoringMethods are given what an object held when it was serialized.
var restoringMethods = [...]string{token.TextUnserializeMethod, token.TextWakeup}

// adds adds the classes of the objects that a value may be or hold, and tells whether one of
// them is not known.
func (h *heldClasses) adds(t types.Type, depth int) bool {
	a := h.a
	if h.apart && !t.IsNil() {
		t.Walk(func(part types.Type) bool {
			if part.Kind() == types.KindNamed {
				h.named = append(h.named, part.Class())
			}
			return true
		})
	}
	if t.IsNil() || a.anyUnnamedObject(t) {
		return true
	}
	for atom := range t.Atoms() {
		if atom.Kind() == types.KindNamed && h.addNamed(atom.Class()) {
			return true
		}
	}
	if items := a.itemTypes(t); !items.IsNil() {
		return depth == deepestLeaves || h.adds(items, depth+1)
	}
	return false
}

// addsSubclasses adds the classes of the project that extend or implement a class, and tells
// whether there may be others.
func (h *heldClasses) addsSubclasses(k codex.Class) bool {
	if h.a.cb.Final(k.Name()) {
		return false
	}
	subclasses, all := h.a.cb.Subtypes(k.Name())
	for _, sub := range subclasses {
		h.add(sub)
	}
	return !all
}

func (h *heldClasses) addNamed(class string) bool {
	k, ok := h.a.classNamed(class)
	if !ok || h.a.strict&StrictAliases != 0 && h.a.mayBeExtended(k) && k.Decl().Kind() != symbols.Interface {
		return true
	}
	h.add(k)
	return false
}
