package types

import "iter"

// Steps tells how many pairs of types were related since the relation was opened.
func (r Relation) Steps() int { return r.checker.related.steps - r.checker.related.forgotten }

// SharedInScratch intersects two types the way joining what two types lack does,
// and the way comparing them does.
func (a *Arena) SharedInScratch(x, y Type, exactly bool) Type {
	c := a.normalizer()
	shared := func() Type { return c.intersect(c.scratch, x, y) }
	if exactly {
		return c.scratch.exactly(shared)
	}
	return shared()
}

const SharedAfter = sharedAfter

var IDsTell = idsTell

// Parts gives every type a type is made of.
func (t Type) Parts() iter.Seq[Type] { return t.children(everyPart) }
