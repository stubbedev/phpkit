package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type orderedInterfaces struct {
	compare func(a, b string) int
}

func newOrderedInterfaces(o *options) fixer {
	compare := textOrder(o)
	if o.choice(optionOrder, valueAlpha, valueAlpha, valueLength) == valueLength {
		compare = func(a, b string) int { return len(a) - len(b) }
	}
	if o.choice(optionDirection, valueAscend, valueAscend, valueDescend) == valueDescend {
		ascending := compare
		compare = func(a, b string) int { return ascending(b, a) }
	}
	return orderedInterfaces{compare}
}

func (orderedInterfaces) candidate(l *tokens.List) bool {
	return l.Found(token.Implements) || l.FoundAll(token.Interface, token.Extends)
}

func (r orderedInterfaces) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).Is(token.Implements) || f.At(i).Is(token.Extends) && f.At(f.Prev(f.Prev(i))).Is(token.Interface) {
			r.sort(f, i+1, f.Prev(f.NextOf(i, leftBrace)))
		}
	}
}

type interfaceName struct {
	tokens []tokens.Token
	order  string
}

func (r orderedInterfaces) sort(f *file, start, end int) {
	var names []interfaceName
	from := start
	for i := start; i <= end+1; i++ {
		if i > end || f.At(i).Is(token.Comma) {
			name := f.Copy(from, i-1)
			names = append(names, interfaceName{tokens: name, order: interfaceOrder(name)})
			from = i + 1
		}
	}
	if len(names) == 1 {
		return
	}
	slices.SortStableFunc(names, func(a, b interfaceName) int { return r.compare(a.order, b.order) })
	sorted := make([]tokens.Token, 0, end-start+1)
	for i, n := range names {
		if i > 0 {
			sorted = append(sorted, tokens.Of(token.Comma))
		}
		sorted = append(sorted, n.tokens...)
	}
	f.Override(start, end, sorted)
}

// interfaceOrder gives what an interface is ordered by: its name, with what sorts before any letter
// between the parts.
func interfaceOrder(name []tokens.Token) string {
	var order strings.Builder
	for _, t := range name {
		switch {
		case !t.IsWhitespace() && !t.IsComment():
			order.WriteString(strings.ReplaceAll(t.Text, token.TextNamespaceSeparator, oneSpace))
		case order.Len() > 0:
			return order.String()
		}
	}
	return order.String()
}
