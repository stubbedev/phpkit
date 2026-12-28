package soundness

import "slices"

const (
	reductionRounds  = 60
	variantsPerRound = 40
)

// change replaces parts of a program: each node by the nodes given for it, of which
// there is one unless the node is in a list.
type change map[*tree][]*tree

func (c change) apply(n *tree) *tree {
	out := &tree{by: n.by, number: n.number}
	for _, child := range n.children {
		with, ok := c[child]
		if !ok {
			with = []*tree{c.apply(child)}
		}
		out.children = append(out.children, with...)
	}
	return out
}

// changes gives what may be left out of a program, or be written shorter, the largest
// parts first.
func (g grammar) changes(program *tree) []change {
	var out []change
	for level := []*tree{program}; len(level) > 0; {
		var next []*tree
		for _, n := range level {
			next = append(next, n.children...)
			if n.isList() {
				out = append(out, shorterLists(n)...)
				continue
			}
			for _, child := range n.children {
				if !child.isList() {
					out = append(out, g.shorter(child)...)
				}
			}
		}
		level = next
	}
	return out
}

func shorterLists(list *tree) []change {
	var out []change
	if n := len(list.children); n > 3 {
		out = append(out, leavingOut(list.children[:n/2]), leavingOut(list.children[n/2:]))
	}
	for _, item := range list.children {
		out = append(out, leavingOut([]*tree{item}))
		var inner []*tree
		for _, child := range item.children {
			if child.isList() && len(child.children) > 0 && child.children[0].isA(item.by.symbol) {
				inner = append(inner, child.children...)
				out = append(out, change{item: child.children})
			}
		}
		if len(inner) > 0 {
			out = append(out, change{item: inner})
		}
	}
	return out
}

func leavingOut(items []*tree) change {
	c := change{}
	for _, item := range items {
		c[item] = nil
	}
	return c
}

// shorter gives what may take the place of a part that is not in a list: parts of the
// same symbol within it, and the shortest production that has no parts.
func (g grammar) shorter(n *tree) []change {
	var out []change
	for _, within := range withinOf(n, n.by.symbol) {
		out = append(out, change{n: {within}})
	}
	if n.by.references() == 0 {
		return out
	}
	var shortest *tree
	for _, p := range g.productions[n.by.symbol] {
		plain := &tree{by: p, number: n.number}
		if p.references() == 0 && len(p.conditions) == 0 && (shortest == nil || len(plain.text(p.symbol)) < len(shortest.text(p.symbol))) {
			shortest = plain
		}
	}
	if shortest != nil {
		out = append(out, change{n: {shortest}})
	}
	return out
}

func withinOf(n *tree, symbol string) []*tree {
	var out []*tree
	for _, child := range n.children {
		if child.isA(symbol) {
			out = append(out, child)
			continue
		}
		out = append(out, withinOf(child, symbol)...)
	}
	return out
}

// reduction makes a program smaller for as long as it keeps its fault.
type reduction struct {
	program *tree
	fault   found
	// kept are the changes of the last round that each kept the fault, and failed is how many
	// of the changes that there are to the program did not.
	kept   []change
	failed int
	done   bool
}

func (r *reduction) variants(g grammar) []change {
	if len(r.kept) == 0 {
		all := g.changes(r.program)
		return all[min(r.failed, len(all)):min(r.failed+variantsPerRound, len(all))]
	}
	together := func(changes []change) change {
		all := change{}
		for _, c := range changes {
			for n, with := range c {
				if _, taken := all[n]; !taken {
					all[n] = with
				}
			}
		}
		return all
	}
	out := []change{together(r.kept)}
	for size := len(r.kept) / 2; size > 0; size /= 2 {
		for part := range slices.Chunk(r.kept, size) {
			out = append(out, together(part))
		}
	}
	return out
}

// took goes on from those of the variants tried that kept the fault.
func (r *reduction) took(tried int, kept []change) {
	switch {
	case tried == 0:
		r.done = true
	case len(r.kept) > 0:
		shortest := shortestOf(r.program, kept)
		if r.failed += variantsPerRound; shortest != r.program {
			r.failed = 0
		}
		r.program, r.kept = shortest, nil
	case len(kept) == 0:
		r.failed += tried
	default:
		r.kept = kept
	}
}

func shortestOf(program *tree, variants []change) *tree {
	best := program
	for _, c := range variants {
		if made := c.apply(program); len(made.text(programSymbol)) < len(best.text(programSymbol)) {
			best = made
		}
	}
	return best
}

// reduce makes programs with faults smaller. It tries what it can leave out of all of them
// at once, for starting PHP and reading the declarations takes longer than a program does.
func (g grammar) reduce(check func(programs []*tree) [][]found, reductions []*reduction) {
	for range reductionRounds {
		var programs []*tree
		tried := map[*tree]change{}
		of, tries := map[*tree]*reduction{}, map[*reduction]int{}
		for _, r := range reductions {
			if r.done {
				continue
			}
			variants := r.variants(g)
			tries[r] = len(variants)
			for _, c := range variants {
				made := c.apply(r.program)
				programs, tried[made], of[made] = append(programs, made), c, r
			}
		}
		kept := map[*reduction][]change{}
		for some := range slices.Chunk(programs, programsAtOnce) {
			for i, faults := range check(some) {
				if r := of[some[i]]; slices.ContainsFunc(faults, r.fault.like) {
					kept[r] = append(kept[r], tried[some[i]])
				}
			}
		}
		for _, r := range reductions {
			if !r.done {
				r.took(tries[r], kept[r])
			}
		}
	}
}
