package csfixer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type orderedAttributes struct {
	onKind
	// order has the place of each whole name, or is nil to order the names as they are written.
	order map[string]int
}

const (
	msgOrderNeeded = optionSortAlgorithm + " " + valueCustom + " needs " + optionOrder
	msgOrderTwice  = optionOrder + " has %s twice"
)

func newOrderedAttributes(o *options) fixer {
	names := o.texts(optionOrder, nil, nil)
	order := make(map[string]int, len(names))
	for i, name := range names {
		if slices.Contains(names[:i], name) {
			o.refuse(msgOrderTwice, name)
		}
		order[strings.TrimLeft(name, token.TextNamespaceSeparator)] = i
	}
	r := orderedAttributes{onKind: onKind(token.Attribute)}
	if o.choice(optionSortAlgorithm, valueAlpha, valueAlpha, valueCustom) == valueAlpha {
		return r
	}
	if len(names) == 0 {
		o.refuse(msgOrderNeeded)
	}
	r.order = order
	return r
}

type namedSpan struct {
	tokens.Span
	name string
}

func (r orderedAttributes) fix(f *file) {
	for i := f.NextOf(0, attributes); i != tokens.None; i = f.NextOf(i, attributes) {
		groups := f.AttributeGroups(i)
		spans := make([]namedSpan, len(groups))
		for g, group := range groups {
			spans[g] = namedSpan{group.Span, r.sortGroup(f, group.Attributes)}
		}
		r.sort(f, spans)
		i = groups[len(groups)-1].End
	}
}

// sortGroup sorts the attributes of a group and gives the name of the one that is first then.
func (r orderedAttributes) sortGroup(f *file, group []tokens.Attribute) string {
	spans := make([]namedSpan, len(group))
	for i, a := range group {
		name := strings.TrimLeft(a.Name, token.TextNamespaceSeparator)
		if r.order != nil {
			name = f.Resolve(a.Name, a.Start, tokens.ImportClass)
		}
		spans[i] = namedSpan{a.Span, name}
	}
	return r.sort(f, spans, tokens.Of(token.Comma))[0].name
}

// sort puts spans that follow each other, with the same tokens between any two, in order.
func (r orderedAttributes) sort(f *file, spans []namedSpan, between ...tokens.Token) []namedSpan {
	if slices.IsSortedFunc(spans, r.compare) {
		return spans
	}
	start, end := spans[0].Start, spans[len(spans)-1].End
	sorted := slices.SortedStableFunc(slices.Values(spans), r.compare)
	all := make([]tokens.Token, 0, end-start+1)
	for i, s := range sorted {
		if i > 0 {
			all = append(all, between...)
		}
		all = append(all, f.Copy(s.Start, s.End)...)
	}
	f.Override(start, end, all)
	return sorted
}

func (r orderedAttributes) compare(a, b namedSpan) int {
	if r.order == nil {
		return strings.Compare(a.name, b.name)
	}
	return cmp.Compare(r.rank(a.name), r.rank(b.name))
}

func (r orderedAttributes) rank(name string) int {
	if at, ok := r.order[name]; ok {
		return at
	}
	return len(r.order)
}
