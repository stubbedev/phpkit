package analyzer

import (
	"iter"
	"math/bits"
	"slices"
)

// propertySet holds names of properties by their numbers. It never changes, so that the
// methods of a class that call each other share what they come to write.
type propertySet struct {
	names *numbering
	words []uint64
}

func (s propertySet) empty() bool { return len(s.words) == 0 }

func (s propertySet) has(name string) bool {
	if s.empty() {
		return false
	}
	n := s.names.find(name)
	return n != missing && s.holds(n)
}

func (s propertySet) holds(n int) bool {
	return n/bits.UintSize < len(s.words) && s.words[n/bits.UintSize]&(1<<(n%bits.UintSize)) != 0
}

func (s propertySet) covers(x propertySet) bool {
	if len(x.words) > len(s.words) {
		return false
	}
	for i, word := range x.words {
		if word&^s.words[i] != 0 {
			return false
		}
	}
	return true
}

func (s propertySet) meets(x propertySet) bool {
	for i := range min(len(s.words), len(x.words)) {
		if s.words[i]&x.words[i] != 0 {
			return true
		}
	}
	return false
}

func (s propertySet) equal(x propertySet) bool { return slices.Equal(s.words, x.words) }

func (s propertySet) with(x propertySet) propertySet {
	switch {
	case s.covers(x):
		return s
	case x.covers(s):
		return x
	case len(s.words) < len(x.words):
		s, x = x, s
	}
	joined := propertySet{names: s.names, words: slices.Clone(s.words)}
	for i, word := range x.words {
		joined.words[i] |= word
	}
	return joined
}

// all gives the names in the order they were first asked for.
func (s propertySet) all() iter.Seq[string] {
	return func(yield func(string) bool) {
		for i, word := range s.words {
			for ; word != 0; word &= word - 1 {
				if !yield(s.names.names[i*bits.UintSize+bits.TrailingZeros64(word)]) {
					return
				}
			}
		}
	}
}

func (a *Analyzer) withProperty(s propertySet, name string) propertySet {
	return a.withProperties(s, slices.Values([]string{name}))
}

func (a *Analyzer) withProperties(s propertySet, added iter.Seq[string]) propertySet {
	own := false
	for name := range added {
		n := a.propertyNames.number(name)
		if s.holds(n) {
			continue
		}
		if words := n/bits.UintSize + 1; !own || words > len(s.words) {
			grown := make([]uint64, max(words, len(s.words)))
			copy(grown, s.words)
			s, own = propertySet{names: &a.propertyNames, words: grown}, true
		}
		s.words[n/bits.UintSize] |= 1 << (n % bits.UintSize)
	}
	return s
}
