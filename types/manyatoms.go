package types

import (
	"slices"

	"github.com/stubbedev/phpkit/token"
)

const (
	manyAtoms    = 64
	shapesJoined = 2048
)

var (
	heldLiterals = kinds(KindIntLit, KindStringLit, KindClassStringLit, KindEnumCase)
	meets        = meeting()
)

func meeting() [numKinds]kindSet {
	var met [numKinds]kindSet
	for x := range numKinds {
		met[x] = relations[x].within | relations[x].over | kinds(KindMixed)
		for y := range numKinds {
			if merges[y].has(x) {
				met[x] |= 1 << y
			}
		}
		met[x] &^= 1 << x
	}
	return met
}

// joinedValues tells what a union holds by hash, to add what surely meets
// nothing in it without comparing: two hashes that agree only cost the
// comparison. Classes meet when one extends the other. An intersection of
// classes is held as one of them and lies below all: whatever it extends or is
// extended by meets that one or lies below it too.
type joinedValues struct {
	ids     map[uint64]ID
	classes map[uint64]lineage
	joins   shapeIndex
	present kindSet
	parted  bool
	shapes  int
}

type lineage uint8

const (
	heldClass lineage = 1 << iota
	heldBelow
)

func (a *Arena) insertMany(j joining, ts []Type, held int) {
	joined := joinedValues{ids: a.valueIDs, classes: a.lineages, joins: a.shapeJoins}
	a.valueIDs, a.lineages, a.shapeJoins = nil, nil, shapeIndex{}
	if joined.ids == nil {
		joined.ids, joined.classes, joined.joins = map[uint64]ID{}, map[uint64]lineage{}, newShapeIndex()
	}
	j.outlined = true
	for _, id := range a.scratch[j.mark:] {
		if heldLiterals.has(a.nodes[id].kind) {
			joined.ids[a.valueHash(id)] = id
		}
		if t := a.Type(id); t.Kind() == KindNamed || classesOnly(t) {
			joined.meetsClasses(a, t)
		}
	}
	gathered := a.joinClassStrings(j, ts, held)
	joined.survey(a, j)
	for i, t := range ts {
		if i == held {
			continue
		}
		for at := range t.NumAtoms() {
			x := a.Import(t.Atom(at))
			if gathered && joinsClassString(x) {
				continue
			}
			if !joined.takes(a, j, x) {
				a.insert(j, x)
				joined.survey(a, j)
			}
			if joined.shapes > shapesJoined {
				a.degradeShapes(j)
				joined.survey(a, j)
			}
		}
	}
	clear(joined.ids)
	clear(joined.classes)
	joined.joins.reset()
	a.valueIDs, a.lineages, a.shapeJoins = joined.ids, joined.classes, joined.joins
}

func joinsClassString(t Type) bool {
	return t.Kind() == KindClassString && !HasTemplate(t) && !t.Of().IsNil()
}

// joinClassStrings adds the strings that name classes as one for each filter,
// for they join into one: adding them singly rebuilds it for each.
func (a *Arena) joinClassStrings(j joining, ts []Type, held int) bool {
	var of [numClassFilters + 1][]Type
	gather := func(t Type) bool {
		if !joinsClassString(t) {
			return false
		}
		of[t.Filter()] = append(of[t.Filter()], a.Import(t.Of()))
		return true
	}
	for i, t := range ts {
		if i == held {
			continue
		}
		for at := range t.NumAtoms() {
			gather(t.Atom(at))
		}
	}
	if !slices.ContainsFunc(of[:], func(classes []Type) bool { return len(classes) > 0 }) {
		return false
	}
	kept := a.scratch[:j.mark]
	for _, id := range a.scratch[j.mark:] {
		if !gather(a.Type(id)) {
			kept = append(kept, id)
		}
	}
	a.scratch = kept
	for filter, classes := range of {
		if len(classes) > 0 {
			a.insert(j, a.ClassString(ClassFilter(filter), a.Union(classes...)))
		}
	}
	return true
}

// classesOnly tells whether t is an intersection of classes and nothing else.
func classesOnly(t Type) bool {
	if t.Kind() != KindIntersection {
		return false
	}
	for part := range t.Elems() {
		if part.Kind() != KindNamed {
			return false
		}
	}
	return true
}

// meetsClasses notes a class or an intersection of classes as held, and tells
// whether it may extend one that is held or the other way around.
func (v *joinedValues) meetsClasses(a *Arena, t Type) bool {
	if t.Kind() == KindNamed {
		return v.meetsClass(a, t.Class(), heldClass)
	}
	as := 0
	for i := range t.Len() {
		if v.classes[classHash(t.At(i).Class())] == 0 {
			as = i
			break
		}
	}
	meets := v.meetsClass(a, t.At(as).Class(), heldClass)
	for i := range t.Len() {
		if i != as {
			meets = v.meetsClass(a, t.At(i).Class(), heldBelow) || meets
		}
	}
	return meets
}

func (v *joinedValues) meetsClass(a *Arena, class string, held lineage) bool {
	own := classHash(class)
	known := v.classes[own]
	meets := known&heldClass != 0 || known != 0 && held == heldClass
	v.classes[own] |= held
	for ancestor := range a.normalizer().h.Ancestors(class) {
		h := classHash(ancestor)
		meets = meets || v.classes[h]&heldClass != 0
		v.classes[h] |= heldBelow
	}
	return meets
}

func (v *joinedValues) takes(a *Arena, j joining, x Type) bool {
	k := a.nodes[x.id].kind
	if k == KindShape {
		return v.takesShape(a, j, x)
	}
	if k == KindNamed || classesOnly(x) {
		if v.meetsClasses(a, x) || v.parted || v.present&meets[KindNamed]&^kinds(KindIntersection, KindNamed) != 0 {
			return false
		}
		v.present |= 1 << k
		a.scratch = append(a.scratch, x.id)
		return true
	}
	if !heldLiterals.has(k) {
		return false
	}
	h := a.valueHash(x.id)
	id, known := v.ids[h]
	if known {
		return id == x.id
	}
	v.ids[h] = x.id
	if v.present&meets[k] != 0 {
		return false
	}
	v.present |= 1 << k
	a.scratch = append(a.scratch, x.id)
	return true
}

func (v *joinedValues) takesShape(a *Arena, j joining, x Type) bool {
	if a.signed || j.emptyShape || v.present&meets[KindShape] != 0 {
		return false
	}
	for again := true; again; {
		candidates, few := v.joins.candidates(a, x.id)
		if !few || a.nodes[x.id].kind != KindShape {
			a.insert(j, x)
			v.survey(a, j)
			return true
		}
		x, again = v.joinAmong(a, j, candidates, x)
	}
	return true
}

// joinAmong joins the shape with those of the held ones it may join with.
func (v *joinedValues) joinAmong(a *Arena, j joining, candidates []ID, x Type) (Type, bool) {
	among := j
	among.mark = len(a.scratch)
	a.scratch = append(a.scratch, candidates...)
	x, again := a.join(among, x)
	left := a.scratch[among.mark:]
	a.scratch = a.scratch[:among.mark]
	for _, id := range candidates {
		if slices.Contains(left, id) {
			continue
		}
		at := j.mark + slices.Index(a.scratch[j.mark:], id)
		a.scratch = slices.Delete(a.scratch, at, at+1)
		v.joins.drop(id)
		if a.nodes[id].joinsShapes() {
			v.shapes--
		}
	}
	for _, id := range left {
		if !v.joins.holds(id) {
			a.scratch = append(a.scratch, id)
			v.holds(a, id)
		}
	}
	return x, again
}

func (v *joinedValues) survey(a *Arena, j joining) {
	v.present, v.parted, v.shapes = 0, false, 0
	v.joins.surveys++
	for _, id := range a.scratch[j.mark:] {
		v.holds(a, id)
	}
	v.joins.dropUnsurveyed()
}

func (v *joinedValues) holds(a *Arena, id ID) {
	n := &a.nodes[id]
	v.present |= 1 << n.kind
	v.parted = v.parted || n.kind == KindIntersection && !classesOnly(a.Type(id))
	if n.kind == KindShape && n.d > 0 {
		v.joins.add(a, id)
	}
	if n.joinsShapes() {
		v.shapes++
	}
}

func (n *node) joinsShapes() bool {
	return n.kind == KindShape && n.d > 0 && n.flags&flagTemplate == 0
}

func classHash(class string) uint64 {
	h := uint64(0)
	for _, c := range []byte(class) {
		h = mix(h, uint64(token.LowerASCII(c)))
	}
	return h
}

func (a *Arena) valueHash(id ID) uint64 {
	n := a.nodes[id]
	if n.kind != KindEnumCase && n.kind != KindClassStringLit {
		return uint64(id)
	}
	h := mix(classHash(a.str(n.a, n.b)), uint64(n.kind))
	if n.kind == KindEnumCase {
		h = mix(h, uint64(n.c)|uint64(n.d)<<halfWord)
	}
	return h
}
