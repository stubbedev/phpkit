package session

import (
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/calling"
)

const (
	edgesOfOne  = 200_000
	errEdges    = "%d edges stand from one place to each code, want %d"
	errStanding = "an edge has the certainty %d, want %d"
)

// TestManyEdgesOfOneCode has one code lead to as many as a long test does, and then to the same again with more certainty. That ends
// in time only where no edge looks at all others.
func TestManyEdgesOfOneCode(t *testing.T) {
	f := &fileEdges{found: newFoundEdges()}
	from := Symbol{Kind: SymbolFunction}
	for _, certainty := range []Certainty{Possible, Certain} {
		for i := range uint32(edgesOfOne) {
			f.prefer(from, graphEdge{to: Code{Symbol: Symbol{Kind: SymbolKind(1 + i%2)}}, at: ast.Span{Start: i / 2, End: i}, by: Framework, certainty: certainty, on: calling.Subject{Open: true}})
		}
	}
	standing := 0
	for _, e := range f.found.from(from).edges {
		if e.end == endDropped {
			continue
		}
		standing++
		if e.certainty != Certain {
			t.Fatalf(errStanding, e.certainty, Certain)
		}
	}
	if standing != edgesOfOne {
		t.Errorf(errEdges, standing, edgesOfOne)
	}
}
