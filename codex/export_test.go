package codex

import (
	"reflect"

	"github.com/stubbedev/phpkit/internal/namehash"
)

// WithoutEach takes each kind of fact in turn from what is held of the body, and gives it back
// once visit is done. Held tells whether the body had any of it.
func (m Member) WithoutEach(visit func(fact string, held bool)) {
	facts := reflect.ValueOf(Body{m}.r()).Elem()
	for i := range facts.NumField() {
		fact := (*list)(facts.Field(i).Addr().UnsafePointer())
		held := *fact
		*fact = list{}
		visit(facts.Type().Field(i).Name, held.count > 0)
		*fact = held
	}
}

// AccessorsLooked tells how many names were gone through to find the classes of which
// SubclassAccesses tells, since a declaration changed.
func (c *Codebase) AccessorsLooked() int { return c.d.unsetting().looked }

// MembersHeld tells how many records the class keeps of its members.
func (k Class) MembersHeld() int { return len(k.c.settled().members.held) }

// AncestorsLooked tells how many ancestors are looked at to find each one of the class, and how
// many it has.
func (k Class) AncestorsLooked() (looked, held int) {
	for i := range k.c.ancestors {
		if k.c.places == nil {
			looked += i + 1
			continue
		}
		looked++
		for at := startOf(k.c.places, namehash.Of(0, k.c.ancestors[i].cls.decl.Name())); int(k.c.places[at]) != i+1; at = after(k.c.places, at) {
			looked++
		}
	}
	return looked, len(k.c.ancestors)
}
