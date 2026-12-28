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

// mayBeExtended tells whether an object of the class may be of a subclass that is not builtin.
func (a *Analyzer) mayBeExtended(k codex.Class) bool {
	return !a.cb.Final(k.Name()) && (!a.cb.Builtin(k.Decl().File()) || a.cb.Extended(k.Name()))
}

// heldClasses collects the classes of the objects that an object may reach.
type heldClasses struct {
	a    *Analyzer
	seen []codex.Class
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
	for look := range k.Members() {
		m := look.Member()
		if m.Kind() == symbols.Property && m.Flags()&symbols.Static == 0 && h.adds(a.expand(a.memberType(look)), 0) {
			return true
		}
	}
	return false
}

// takesUnnamed tells whether a method of a builtin class is given a value that may be or hold
// an object of a class that is not known, which the object may keep.
func (h *heldClasses) takesUnnamed(k codex.Class) bool {
	for look := range k.Members() {
		m := look.Member()
		if m.Kind() != symbols.Method || m.Flags()&symbols.Static != 0 || slices.Contains(restoringMethods[:], token.ToLowerASCII(m.Name())) {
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
	unknown := !all
	for _, sub := range subclasses {
		unknown = h.addNamed(sub.Name()) || unknown
	}
	return unknown
}

func (h *heldClasses) addNamed(class string) bool {
	k, ok := h.a.classNamed(class)
	if !ok || h.a.strict&StrictAliases != 0 && h.a.mayBeExtended(k) && k.Decl().Kind() != symbols.Interface {
		return true
	}
	if !slices.ContainsFunc(h.seen, func(seen codex.Class) bool { return seen.Name() == k.Name() }) {
		h.seen = append(h.seen, k)
	}
	return false
}
