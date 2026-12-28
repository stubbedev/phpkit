package codex

// AccessorsLooked tells how many names were gone through to find the classes of which
// SubclassAccesses tells, since a declaration changed.
func (c *Codebase) AccessorsLooked() int { return c.unsetting().looked }

// MembersHeld tells how many records the class keeps of its members.
func (k Class) MembersHeld() int { return len(k.c.table().members) }

// AncestorsLooked tells how many ancestors are looked at to find each one of the class, and how
// many it has.
func (k Class) AncestorsLooked() (looked, held int) {
	for i := range k.c.ancestors {
		if k.c.places == nil {
			looked += i + 1
			continue
		}
		looked++
		for at := startOf(k.c.places, hashName(nameHashStart, k.c.ancestors[i].cls.decl.Name())); int(k.c.places[at]) != i+1; at = after(k.c.places, at) {
			looked++
		}
	}
	return looked, len(k.c.ancestors)
}
