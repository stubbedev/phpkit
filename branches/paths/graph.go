package paths

import "github.com/stubbedev/phpkit/ast"

// graph is what control may do in a unit, without cycles.
type graph struct {
	nodes []node
	edges []edge
	// starts are the nodes that a path may begin at, that of the unit last.
	starts []uint32
}

type nodeKind uint8

const (
	// goesOn is of a node with edges. One without any is never got to.
	goesOn nodeKind = iota
	returns
	leaves
)

type node struct {
	first, edges uint32
	// tested has the variables of which something is asked from here on.
	tested uint64
	kind   nodeKind
}

type edge struct {
	fact fact
	to   uint32
	// outcome is one more than its place in the table, and 0 where a path tells of none.
	outcome uint32
}

type factKind uint8

const (
	nothing factKind = iota
	// holds is of a condition, and holdsNot when it does not.
	holds
	holdsNot
	// isSet is of what is there and not null.
	isSet
	isUnset
	// hasItems is of what a foreach goes through.
	hasItems
	hasNone
	// equals is of what === finds the same as with, and matches what == does.
	equals
	differs
	matches
	mismatches
	// writes gives variables the value of an expression, and sets some that is not known.
	writes
	sets
	// unsets takes variables away, and mayWrite is when any of this may have come about.
	unsets
	mayWrite
)

// fact is what is known, or comes about, as control takes an edge.
type fact struct {
	variables uint64
	of, with  ast.NodeID
	kind      factKind
}

func (g *graph) add(n node, edges ...edge) uint32 {
	n.first = uint32(len(g.edges))
	for _, e := range edges {
		if to := g.nodes[e.to]; to.kind != goesOn || to.edges > 0 {
			g.edges = append(g.edges, e)
			n.tested |= to.tested
			n.edges++
		}
	}
	if n.edges == 0 && n.kind == goesOn {
		return dead
	}
	g.nodes = append(g.nodes, n)
	return uint32(len(g.nodes) - 1)
}

func (g *graph) of(n uint32) []edge {
	at := g.nodes[n]
	return g.edges[at.first : at.first+at.edges]
}

// dead is the node that is never got to.
const dead = 0

const (
	returned = iota + 1
	left
)

func newGraph() graph {
	return graph{nodes: []node{dead: {}, returned: {kind: returns}, left: {kind: leaves}}}
}
