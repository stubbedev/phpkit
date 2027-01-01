package codex

import (
	"slices"

	"github.com/stubbedev/phpkit/internal/namehash"
)

// Fact names something that is known beside the declarations, as what a framework makes of a class. It is a hash, which means the
// same in each process of one build. Two that share one are taken for the same.
type Fact uint32

// FactOf gives that of a kind about a name, in which case does not matter.
func FactOf(kind, name string) Fact { return Fact(namehash.Of(uint32(ofFact.about(kind)), name)) }

func (f Fact) ask() ask { return ofFact.of(ask(f)) }

// NoteFact notes that what is found rests on a fact, also where nothing is known.
func (c *Codebase) NoteFact(f Fact) { c.note(f.ask()) }

// NoteFact is that of the codebase that gave the class.
func (k Class) NoteFact(f Fact) { k.by.NoteFact(f) }

// FactsChanged is Changed for facts that are others now.
func FactsChanged(facts []Fact) Changed {
	asks := make([]ask, len(facts))
	for i, f := range facts {
		asks[i] = f.ask()
	}
	slices.Sort(asks)
	return Changed{asks: asks}
}
