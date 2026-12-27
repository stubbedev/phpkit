package codex

// AccessorsLooked tells how many names were gone through to find the classes of which
// SubclassAccesses tells, since a declaration changed.
func (c *Codebase) AccessorsLooked() int { return c.unsetting().looked }
