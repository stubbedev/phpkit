package analyzer

import (
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/internal/packed"
	"github.com/stubbedev/phpkit/types"
)

func (s *scope) shareReferences(t *referenceTable) {
	if t == nil {
		s.vars.touched, s.vars.followed = s.vars.touched[:0], false
	} else {
		t.owners++
	}
	s.referred.leave(s.references)
	s.references = t
}

// ownReferences gives the references of the scope to change.
func (s *scope) ownReferences() *referenceTable {
	switch t := s.references; {
	case t == nil:
		s.references, s.vars.followed = s.referred.take(), true
	case t.owners > 1:
		s.references = t.copied()
		s.referred.leave(t)
	}
	return s.references
}

func (s *scope) stateOf(number int) variableState {
	if !s.vars.holds(number) {
		return variableState{}
	}
	return variableState{valued: s.vars.at(number).valued, held: true}
}

func (s *scope) addReference(r slotReference) {
	t, names := s.ownReferences(), s.vars.names
	at, name := t.add(r), names.number(r.name)
	t.link(linkNamed, &t.noted(name, s.stateOf(name)).named, at)
	s.enterSlots(at, r.slot)
	if !r.property.IsNil() {
		t.properties = append(t.properties, int32(at))
		return
	}
	variable := names.number(r.variable)
	v := t.noted(variable, s.stateOf(variable))
	v.items = v.items || r.toCertainItem()
	t.link(linkWithin, &v.within, at)
}

// packReferences leaves the dropped references behind.
func (s *scope) packReferences() {
	t := s.references
	s.references = s.referred.take()
	for _, r := range t.all() {
		s.addReference(*r)
	}
	s.referred.leave(t)
}

// eachSlot visits the places of the slots a reference is in, from the outermost
// one to the first whose key is not literal.
func (s *scope) eachSlot(x slot, visit func(place, depth int)) {
	names := s.vars.names
	names.key = append(names.key[:0], x.base()...)
	for depth, key := range x.keys[:min(len(x.keys), slotDepthLimit)] {
		names.appendItem(itemText(key))
		visit(names.keyPlace(), depth)
		if !literalKey(key) {
			return
		}
	}
}

func (s *scope) enterSlots(at int, x slot) {
	s.eachSlot(x, func(place, depth int) { s.references.linkSlot(at, place, depth) })
}

func (s *scope) leaveSlots(at int, x slot) {
	s.eachSlot(x, func(place, depth int) { s.references.unlinkSlot(at, place, depth) })
}

func (s *scope) findReference(r slotReference) int {
	name := s.vars.names.find(r.name)
	if s.references.variable(name) == nil {
		return missing
	}
	if len(r.keys) == 0 {
		for i, held := range s.references.named(name) {
			if held.refersAs(r) {
				return i
			}
		}
		return missing
	}
	innermost, within := missing, 0
	s.eachSlot(r.slot, func(place, depth int) { innermost, within = place, depth })
	return s.references.find(r, name, innermost, within)
}

// beneath gives the places of the references that a slot may cover, in order,
// until it is asked again.
func (s *scope) beneath(at slot) []int32 {
	if s.references == nil || slices.ContainsFunc(at.keys, types.Type.IsNil) {
		return nil
	}
	found := s.referred.found[:0]
	take := func(references iter.Seq2[int, *slotReference]) {
		for i := range references {
			found = append(found, int32(i))
		}
	}
	names := s.vars.names
	names.key = append(names.key[:0], at.base()...)
	depth := 0
	for ; depth < min(len(at.keys), slotDepthLimit) && literalKey(at.keys[depth]); depth++ {
		outer := len(names.key)
		names.appendItem(everyItem)
		take(s.references.slot(names.places.find(packed.Text(names.key)), depth))
		names.key = names.key[:outer]
		names.appendItem(itemText(at.keys[depth]))
	}
	switch {
	case depth > 0:
		take(s.references.slot(names.places.find(packed.Text(names.key)), depth-1))
	case at.property.IsNil():
		take(s.references.within(names.find(at.variable)))
	default:
		take(s.references.toProperties())
	}
	slices.Sort(found)
	s.referred.found = found
	return found
}

// noteTouched makes the references pending whose variables hold something else
// than what is noted of them.
func (s *scope) noteTouched() {
	for _, at := range s.vars.touched {
		number := int(at)
		held := s.stateOf(number)
		if v := s.references.variable(number); v == nil || v.held == held {
			continue
		}
		own := s.ownReferences()
		own.variable(number).held = held
		for i := range own.named(number) {
			own.pending = append(own.pending, int32(i))
		}
		for i := range own.within(number) {
			own.pending = append(own.pending, int32(i))
		}
	}
	s.vars.touched = s.vars.touched[:0]
}

// unsettled adds the places of the references that following may change, in order.
func (s *scope) unsettled(places []int32) []int32 {
	s.noteTouched()
	places = append(append(places, s.references.pending...), s.references.properties...)
	slices.Sort(places)
	return slices.Compact(places)
}

// unsettledAfter adds what became pending to the places that come after the one
// at hand. Those before it stay pending.
func (s *scope) unsettledAfter(places []int32, at int) []int32 {
	s.noteTouched()
	if len(s.references.pending) == 0 {
		return places
	}
	own := s.ownReferences()
	before := own.pending[:0]
	for _, i := range own.pending {
		if i > places[at] {
			places = append(places, i)
		} else {
			before = append(before, i)
		}
	}
	own.pending = before
	slices.Sort(places[at+1:])
	return places[:at+1+len(slices.Compact(places[at+1:]))]
}

func (s *scope) settleAll() {
	if len(s.references.pending) > 0 {
		own := s.ownReferences()
		own.pending = own.pending[:0]
	}
}
