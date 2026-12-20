package difftest

import (
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
)

type mapping struct {
	identifiers []string
	codes       map[string][]analyzer.Code
	mapped      []analyzer.Code
}

func newMapping(pairs iter.Seq2[string, []analyzer.Code]) mapping {
	m := mapping{codes: map[string][]analyzer.Code{}}
	for id, cs := range pairs {
		m.identifiers = append(m.identifiers, id)
		m.codes[id] = cs
		m.mapped = append(m.mapped, cs...)
	}
	slices.Sort(m.mapped)
	m.mapped = slices.Compact(m.mapped)
	return m
}
