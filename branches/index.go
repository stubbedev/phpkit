package branches

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/ast"
)

// Index finds the branches of a Table by the nodes that decide them.
type Index struct {
	of     *Table
	byNode []uint32
}

// NewIndex makes the index of a table, which must not change meanwhile.
func NewIndex(of *Table) Index {
	x := Index{of: of, byNode: make([]uint32, len(of.Branches))}
	for i := range x.byNode {
		x.byNode[i] = uint32(i)
	}
	slices.SortFunc(x.byNode, func(l, r uint32) int {
		return cmp.Or(cmp.Compare(of.Branches[l].Node, of.Branches[r].Node), cmp.Compare(l, r))
	})
	return x
}

// At gives the place in Branches of what a node decides as one of some kinds.
func (x Index) At(node ast.NodeID, kinds ...Kind) (uint32, bool) {
	all := x.of.Branches
	i, _ := slices.BinarySearchFunc(x.byNode, node, func(b uint32, node ast.NodeID) int { return cmp.Compare(all[b].Node, node) })
	for ; i < len(x.byNode) && all[x.byNode[i]].Node == node; i++ {
		if slices.Contains(kinds, all[x.byNode[i]].Kind) {
			return x.byNode[i], true
		}
	}
	return 0, false
}
