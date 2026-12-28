package codex

// AccessorsLooked tells how many names were gone through to find the classes of which
// SubclassAccesses tells, since a declaration changed.
func (c *Codebase) AccessorsLooked() int { return c.unsetting().looked }

// MembersHeld tells how many records the class keeps of its members.
func (k Class) MembersHeld() int { return len(k.c.table().members) }
