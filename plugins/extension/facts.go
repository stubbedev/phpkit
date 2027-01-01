package extension

import (
	"strings"

	"github.com/stubbedev/phpkit/codex"
)

// Facts are what a plugin knows of each of some names, as of classes, in which case does not matter. Who learns one is noted to rest on
// it, also where there is none, so that a change of one concerns only these.
type Facts[V any] struct {
	kind string
	of   map[string]V
}

// Learner is who a fact is given to: the codebase that an extension asks, or a class that it got from that.
type Learner interface{ NoteFact(codex.Fact) }

// NewFacts gives those of a kind, which sets them apart from those of any other plugin.
func NewFacts[V any](kind string) Facts[V] { return Facts[V]{kind, map[string]V{}} }

// Tell has the value be known of a name from now on.
func (f Facts[V]) Tell(name string, value V) { f.of[strings.ToLower(name)] = value }

// Of gives what is known of a name.
func (f Facts[V]) Of(by Learner, name string) (V, bool) {
	by.NoteFact(codex.FactOf(f.kind, name))
	value, known := f.of[strings.ToLower(name)]
	return value, known
}

// SumsInto adds the sum of each fact, which is to be another once the value is.
func (f Facts[V]) SumsInto(told map[codex.Fact]uint64, sum func(value V) uint64) {
	for name, value := range f.of {
		told[codex.FactOf(f.kind, name)] += sum(value)
	}
}
