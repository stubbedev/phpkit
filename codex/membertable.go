package codex

import (
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/symbols"
)

const (
	sharedShare  = 4
	mostLayers   = 8
	missingLayer = -1
)

// memberTable holds the members of a class in order. One that adds little to what its parent
// has holds only what differs, on top of the table of the parent.
type memberTable struct {
	held   []resolved
	places memberPlaces
	below  *layer
}

// layer is what a table lies on: that of the parent, with the owner in the class for each
// one in the parent, all of which the class has. The class has so many members in all, over so many tables.
type layer struct {
	parent *class
	owners []owner
	count  int
	layers int
}

func (t *memberTable) count() int {
	if t.below == nil {
		return len(t.held)
	}
	return t.below.count
}

func (t *memberTable) layers() int {
	if t.below == nil {
		return 1
	}
	return t.below.layers
}

// sharedWith tells whether a class that adds so many members lies on top of the table.
func (t *memberTable) sharedWith(added int) bool {
	return t.count() >= sharedShare*max(added, scannedMembers) && t.layers() < mostLayers
}

func (l *layer) mapped(o owner) owner { return l.owners[o-ownClass] }

func (cl *class) lookup(kind symbols.MemberKind, name string) (resolved, bool) {
	if cl.members.places == nil && cl.members.below == nil {
		return cl.scan(kind, name)
	}
	return cl.find(hashMember(kind, name), kind, name)
}

func (cl *class) find(hash uint32, kind symbols.MemberKind, name string) (resolved, bool) {
	t := &cl.members
	if t.places == nil {
		if r, ok := cl.scan(kind, name); ok {
			return r, true
		}
	} else if r, ok := t.places.find(cl, hash, kind, name); ok {
		return *r, true
	}
	if t.below == nil {
		return resolved{}, false
	}
	r, ok := t.below.parent.find(hash, kind, name)
	if !ok {
		return resolved{}, false
	}
	return r.under(t.below.mapped)
}

func (cl *class) scan(kind symbols.MemberKind, name string) (resolved, bool) {
	for i := range cl.members.held {
		if r := &cl.members.held[i]; cl.names(r, kind, name) {
			return *r, true
		}
	}
	return resolved{}, false
}

// memberCursor goes through the members in order. Of the classes whose tables are on top of
// each other the highest that has a member gives it.
type memberCursor struct {
	classes [mostLayers]*class
	left    [mostLayers][]resolved
	layers  int
}

func (cl *class) cursor() memberCursor {
	var c memberCursor
	for ; ; cl = cl.members.below.parent {
		c.classes[c.layers], c.left[c.layers] = cl, cl.members.held
		c.layers++
		if cl.members.below == nil {
			return c
		}
	}
}

func (c *memberCursor) next() (resolved, bool) {
	first := missingLayer
	for i := range c.layers {
		if len(c.left[i]) == 0 {
			continue
		}
		order := -1
		if first != missingLayer {
			order = c.classes[i].compare(&c.left[i][0], c.classes[first], &c.left[first][0])
		}
		switch {
		case order < 0:
			first = i
		case order == 0:
			c.left[i] = c.left[i][1:]
		}
	}
	if first == missingLayer {
		return resolved{}, false
	}
	r := c.left[first][0]
	c.left[first] = c.left[first][1:]
	for i := first; i > 0; i-- {
		r, _ = r.under(c.classes[i-1].members.below.mapped)
	}
	return r, true
}

// allMembers gives the members in order.
func (cl *class) allMembers() iter.Seq[resolved] {
	return func(yield func(resolved) bool) {
		c := cl.cursor()
		for r, ok := c.next(); ok; r, ok = c.next() {
			if !yield(r) {
				return
			}
		}
	}
}

// membersNamed gives the members of the names that others have, which are of another class.
func (cl *class) membersNamed(of *class, others []resolved) iter.Seq[resolved] {
	return func(yield func(resolved) bool) {
		for i := range others {
			if r, ok := cl.lookup(others[i].kind, of.nameOf(&others[i])); ok && !yield(r) {
				return
			}
		}
	}
}

// addParent adds members of the parent, each where the passes over the others left a place
// for it. The owners are those of the parent.
func (s *memberSet) addParent(p *class, places [len(memberPasses)]int, members iter.Seq[resolved]) {
	for i := range s.parents {
		s.parents[i] = s.parents[i][:0]
	}
	for r := range members {
		record := p.memberOf(&r).r()
		r, ok := r.under(s.mapped)
		if !ok {
			continue
		}
		for i, pass := range memberPasses {
			if pass.parent(record) {
				s.parents[i] = append(s.parents[i], r)
			}
		}
	}
	for i, at := range slices.Backward(places[:]) {
		s.out = slices.Insert(s.out, at, s.parents[i]...)
	}
}

// table keeps the settled members. On top of the table of a parent these are the ones of the
// names that not only the parent gives.
func (s *memberSet) table(below *class) memberTable {
	held := slices.Clone(s.out)
	if below == nil {
		return memberTable{held: held, places: s.cl.placeMembers(held)}
	}
	l := &layer{parent: below, owners: slices.Clone(s.owners), count: below.members.count(), layers: below.members.layers() + 1}
	for i := range held {
		if _, ok := below.lookup(held[i].kind, s.cl.nameOf(&held[i])); !ok {
			l.count++
		}
	}
	return memberTable{held: held, places: s.cl.placeMembers(held), below: l}
}
