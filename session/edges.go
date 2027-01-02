package session

import (
	"cmp"
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/calling"
)

// graphEdge is what a node leads to: Code or any of a fan, or, without both, a use of what is not all
// known. At is what names it, or else the node.
type graphEdge struct {
	to  Code
	fan *fan
	// several tells that the edge is of a batch.
	several   bool
	node      ast.NodeID
	open      analyzer.Use
	at        ast.Span
	certainty Certainty
	by        Cause
	kind      calling.Kind
	on        calling.Subject
}

func (e graphEdge) isOpen() bool { return e.to == Code{} && e.fan == nil && !e.several }

// telling is what an edge says of how it comes about. On tells whether it has what makes a framework do so.
type telling struct {
	certainty Certainty
	by        Cause
	on        bool
}

// stands tells whether an edge stands where a framework tells of another one from the same place to the same code. That
// says more, unless the edge is of a framework too and surer, or the other one says less.
func (t telling) stands(other telling) bool {
	return t.by == Framework && (t.certainty < other.certainty || !other.on)
}

func (e *graphEdge) says() telling { return telling{e.certainty, e.by, e.on != (calling.Subject{})} }

// inPlaceOf gives what stands of two edges from one place to the same code, the later one of a framework.
func (e graphEdge) inPlaceOf(before graphEdge) graphEdge {
	if before.says().stands(e.says()) {
		return before
	}
	e.node, e.certainty = before.node, min(e.certainty, before.certainty)
	return e
}

// foundEdges are the edges of one file while it is read, by the code that they lead from. They number what they name
// for themselves, until graphEdges takes them.
type foundEdges struct {
	numbering
	codes  numbered[Code]
	at     map[Symbol]int
	lists  []symbolEdges
	places edgePlaces
	// asked are the fans that the file asked for, by the numbers of their keys.
	asked map[uint32]struct{}
	// itself are those that a framework makes without any code.
	itself []packedEdge
}

type symbolEdges struct {
	of    Symbol
	edges []packedEdge
	// placed is how many of the edges the places have.
	placed int
}

func newFoundEdges() *foundEdges {
	return &foundEdges{at: map[Symbol]int{}, places: edgePlaces{last: map[edgePlace]uint32{}}, asked: map[uint32]struct{}{}}
}

// reset has it serve for another file.
func (f *foundEdges) reset() {
	clear(f.at)
	clear(f.asked)
	f.places.reset()
	f.numbering.reset()
	f.codes.reset()
	for i := range f.lists {
		f.lists[i].edges, f.lists[i].placed = f.lists[i].edges[:0], 0
	}
	f.lists, f.itself = f.lists[:0], f.itself[:0]
}

func (f *foundEdges) from(of Symbol) *symbolEdges {
	i, known := f.at[of]
	if !known {
		i = len(f.lists)
		f.at[of] = i
		f.lists = slices.Grow(f.lists, 1)[:i+1]
		f.lists[i].of = of
	}
	return &f.lists[i]
}

// add leaves out what the same node leads to already, as two things it uses may have one class. Of edges without a node a
// later one stands before the others.
func (f *foundEdges) add(of Symbol, e graphEdge) {
	list, p := f.from(of), f.pack(e)
	for i := len(list.edges) - 1; p.node != 0 && i >= 0 && list.edges[i].node == p.node; i-- {
		if list.edges[i] == p {
			return
		}
	}
	list.edges = append(list.edges, p)
}

// numbering has what edges name next to code.
type numbering struct {
	uses     numbered[analyzer.Use]
	subjects numbered[calling.Subject]
	fans     numbered[*fan]
}

func (n *numbering) reset() {
	n.uses.reset()
	n.subjects.reset()
	n.fans.reset()
}

// pack gives an edge without what it is from.
func (f *foundEdges) pack(e graphEdge) packedEdge {
	p := packedEdge{node: e.node, at: e.at, certainty: e.certainty, by: e.by, kind: e.kind}
	switch {
	case e.fan != nil:
		p.end, p.to = endFan, f.fans.number(e.fan)
	case e.isOpen():
		p.end, p.to = endOpen, f.uses.number(e.open)
	default:
		p.to = f.codes.number(e.to)
	}
	if e.on != (calling.Subject{}) {
		p.on = f.subjects.number(e.on) + 1
	}
	return p
}

// unpack gives an edge back, of which code tells what its number is of.
func (n *numbering) unpack(p packedEdge, code func(uint32) Code) graphEdge {
	e := graphEdge{node: p.node, at: p.at, certainty: p.certainty, by: p.by, kind: p.kind}
	switch p.end {
	case endCode:
		e.to = code(p.to)
	case endFan:
		e.fan = n.fans.all[p.to]
	case endOpen:
		e.open = n.uses.all[p.to]
	case endBatch:
		e.several = true
	}
	if p.on != 0 {
		e.on = n.subjects.all[p.on-1]
	}
	return e
}

func (f *foundEdges) unpack(p packedEdge) graphEdge {
	return f.numbering.unpack(p, func(id uint32) Code { return f.codes.all[id] })
}

func (g *graphEdges) unpack(p packedEdge) graphEdge { return g.numbering.unpack(p, g.codes.at) }

// renumbering takes what one numbering has into another, each once and only what is asked for.
type renumbering struct{ codes, uses, subjects, fans []uint32 }

func renumbered[T comparable](number func(T) uint32, from *numbered[T], known *[]uint32, id uint32) uint32 {
	if *known == nil {
		*known = make([]uint32, len(from.all))
	}
	if (*known)[id] == 0 {
		(*known)[id] = number(from.all[id]) + 1
	}
	return (*known)[id] - 1
}

func (g *graphEdges) renumber(p packedEdge, from *foundEdges, known *renumbering) packedEdge {
	switch p.end {
	case endCode:
		p.to = renumbered(g.codes.number, &from.codes, &known.codes, p.to)
	case endFan:
		p.to = renumbered(g.fans.number, &from.fans, &known.fans, p.to)
	case endOpen:
		p.to = renumbered(g.uses.number, &from.uses, &known.uses, p.to)
	}
	if p.on != 0 {
		p.on = renumbered(g.subjects.number, &from.subjects, &known.subjects, p.on-1) + 1
	}
	return p
}

// edgeEnd is of what the end of a packedEdge is the number.
type edgeEnd uint8

const (
	endCode edgeEnd = iota
	endFan
	endOpen
	// endBatch is of several codes, as batches number them.
	endBatch
	// endDropped is of an edge that another one took the place of.
	endDropped
)

type edgeID uint32

// packedEdge is a graphEdge that numbers what it names. On is one more than the number of the
// subject, and none where there is none.
type packedEdge struct {
	from, to, on uint32
	node         ast.NodeID
	at           ast.Span
	end          edgeEnd
	certainty    Certainty
	by           Cause
	kind         calling.Kind
}

func (p packedEdge) says(certainty Certainty) telling { return telling{certainty, p.by, p.on != 0} }

// edgeRange are the edges from some code, one after the other.
type edgeRange struct {
	from       uint32
	first, end edgeID
}

// graphEdges are all edges that a Graph read.
type graphEdges struct {
	numbering
	codes   codeTable
	edges   edgeList
	batches batches
	files   map[string][]edgeRange
	// triggered are the edges to what frameworks run where the code of each file has them do so.
	triggered map[string][]edgeRange
	// own are those that a framework makes without any code, by the file that says so, which they are from.
	own    map[string][]packedEdge
	turned turned
}

// take adds the edges of a file to those of files or triggered, sorted by the code that they are from.
func (g *graphEdges) take(to map[string][]edgeRange, path string, found *foundEdges) {
	slices.SortFunc(found.lists, func(x, y symbolEdges) int { return compareSymbols(x.of, y.of) })
	var ranges []edgeRange
	var known renumbering
	batched := batching{g: g}
	for _, list := range found.lists {
		if len(list.edges) == 0 {
			continue
		}
		in := edgeRange{from: g.codes.number(Code{Symbol: list.of, Path: path}), first: g.edges.count}
		for _, e := range list.edges {
			if e.end == endDropped {
				continue
			}
			e = g.renumber(e, found, &known)
			e.from = in.from
			batched.add(e)
		}
		batched.end()
		in.end = g.edges.count
		ranges = append(ranges, in)
	}
	to[path] = ranges
	if g.turned.edges != nil {
		g.turned.read[path] = struct{}{}
	}
	if len(found.itself) == 0 {
		return
	}
	own, from := make([]packedEdge, len(found.itself)), g.codes.number(Code{Path: path})
	for i, e := range found.itself {
		own[i] = g.renumber(e, found, &known)
		own[i].from = from
	}
	g.own[path], g.turned.itself = own, true
}

// arrange puts the edges in the order of the files, without those of a file that is gone.
func (g *graphEdges) arrange(paths []string) {
	count := 0
	for _, of := range [...]map[string][]edgeRange{g.files, g.triggered} {
		for _, ranges := range of {
			count += len(ranges)
		}
	}
	arranged, all := newArranging(&g.edges), make([]edgeRange, 0, count)
	for _, of := range [...]map[string][]edgeRange{g.files, g.triggered} {
		for _, path := range paths {
			from := len(all)
			for _, r := range of[path] {
				all = append(all, arranged.take(r))
			}
			if len(all) > from {
				of[path] = all[from:len(all):len(all)]
			}
		}
	}
	g.edges = arranged.done()
}

func (g *graphEdges) edge(id edgeID) graphEdge { return g.unpack(g.edges.at(id)) }

func (g *graphEdges) inward(id edgeID) inward {
	from := g.codes.at(g.edges.at(id).from)
	return inward{from: from, path: from.Path, graphEdge: g.edge(id)}
}

// ranges gives all edges of a file.
func (g *graphEdges) ranges(path string) iter.Seq[edgeRange] {
	return func(yield func(edgeRange) bool) {
		for _, ranges := range [...][]edgeRange{g.files[path], g.triggered[path]} {
			for _, r := range ranges {
				if !yield(r) {
					return
				}
			}
		}
	}
}

// from gives the edges from some code.
func (g *graphEdges) from(code Code) func(yield func(edgeID) bool) {
	return func(yield func(edgeID) bool) {
		of, known := g.codes.find(code)
		if !known {
			return
		}
		for in := range g.ranges(code.Path) {
			for id := in.first; in.from == of && id < in.end; id++ {
				if !yield(id) {
					return
				}
			}
		}
	}
}

// arrived is an edge as one of what it may lead to has it: a member of a fan has a certainty and a kind of its own, and
// the node may be that of another edge from the same place. Itself is set in place of the edge where no code of the
// project has a part in it.
type arrived struct {
	edge      edgeID
	itself    *packedEdge
	node      ast.NodeID
	certainty Certainty
	kind      calling.Kind
}

// arrivals finds the uses of one code after the other, in the same memory.
type arrivals struct {
	g     *graphEdges
	in    *inwardEdges
	uses  []arrived
	fans  []fanUse
	known map[usePlace]uint32
}

type usePlace struct {
	from uint32
	at   ast.Span
}

func (p usePlace) compare(other usePlace) int {
	return cmp.Or(cmp.Compare(p.at.Start, other.at.Start), cmp.Compare(p.at.End, other.at.End), cmp.Compare(p.from, other.from))
}

func (p packedEdge) place() usePlace { return usePlace{p.from, p.at} }

// add finds the uses of some code. Of several from one place to it, of which one is of a fan, the one
// stands that says the most.
func (a *arrivals) add(code Code) {
	of, known := a.g.codes.find(code)
	if !known {
		return
	}
	itself := a.in.itself[of]
	for i := range itself {
		one := &itself[i]
		a.uses = append(a.uses, arrived{itself: one, node: one.node, certainty: one.certainty, kind: one.kind})
	}
	first := len(a.uses)
	for id := range a.in.directly(of) {
		e := a.g.edges.at(id)
		a.uses = append(a.uses, arrived{edge: id, node: e.node, certainty: e.certainty, kind: e.kind})
	}
	slices.SortFunc(a.uses[first:], func(x, y arrived) int { return cmp.Compare(x.edge, y.edge) })
	a.fans = a.g.inOrder(a.in, of, a.fans[:0])
	if len(a.fans) == 0 {
		return
	}
	if a.known == nil {
		a.known = map[usePlace]uint32{}
	}
	clear(a.known)
	for i, use := range a.uses[first:] {
		at := a.g.edges.at(use.edge).place()
		if before, twice := a.known[at]; !twice || use.certainty < a.uses[before].certainty {
			a.known[at] = uint32(first + i)
		}
	}
	for _, one := range a.fans {
		use, at := a.g.ofFan(one.id, one.member), a.g.edges.at(one.id).place()
		before, twice := a.known[at]
		switch {
		case !twice:
			a.known[at] = uint32(len(a.uses))
			a.uses = append(a.uses, use)
		default:
			a.uses[before] = a.g.merged(a.uses[before], use)
		}
	}
}

// merged gives what stands of two arrivals from one place at the same code, the later one of a fan.
func (g *graphEdges) merged(before, use arrived) arrived {
	e := g.edges.at(use.edge)
	switch {
	case e.by != Framework:
		before.certainty = min(before.certainty, use.certainty)
	case !g.edges.at(before.edge).says(before.certainty).stands(e.says(use.certainty)):
		use.node, use.certainty = before.node, min(use.certainty, before.certainty)
		return use
	}
	return before
}

// ofFan gives the arrival at a member of a fan.
func (g *graphEdges) ofFan(id edgeID, to *member) arrived {
	e := g.edges.at(id)
	use := arrived{edge: id, node: e.node, certainty: max(e.certainty, to.certainty), kind: e.kind}
	if e.by == Framework {
		use.kind = to.kind
	}
	return use
}

// edgeOf gives an arrival as the edge that it is.
func (g *graphEdges) edgeOf(use *arrived) inward {
	var one inward
	if use.itself != nil {
		one = inward{path: g.codes.path(use.itself.from), graphEdge: g.unpack(*use.itself)}
	} else {
		one = g.inward(use.edge)
	}
	one.node, one.certainty, one.kind = use.node, use.certainty, use.kind
	return one
}

// at tells where an arrival is.
func (a *arrivals) at(use *arrived) (path string, start uint32) {
	if e := use.itself; e != nil {
		return a.g.codes.path(e.from), e.at.Start
	}
	e := a.g.edges.at(use.edge)
	return a.g.codes.path(e.from), e.at.Start
}

// sorted gives the uses that were found by file and place.
func (a *arrivals) sorted() iter.Seq[*arrived] {
	slices.SortStableFunc(a.uses, func(x, y arrived) int {
		xPath, xStart := a.at(&x)
		yPath, yStart := a.at(&y)
		return cmp.Or(cmp.Compare(xPath, yPath), cmp.Compare(xStart, yStart), cmp.Compare(x.certainty, y.certainty))
	})
	return func(yield func(*arrived) bool) {
		for i := range a.uses {
			if !yield(&a.uses[i]) {
				return
			}
		}
	}
}

type fanUse struct {
	id edgeID
	*member
}

// inOrder gives the uses of the fans in the order in which they were read.
func (g *graphEdges) inOrder(in *inwardEdges, code uint32, uses []fanUse) []fanUse {
	for of := range in.among(code) {
		member := &g.fans.all[of.fan].members[of.at]
		for id := range in.fan(of.fan) {
			uses = append(uses, fanUse{id, member})
		}
	}
	slices.SortFunc(uses, func(x, y fanUse) int { return cmp.Compare(x.id, y.id) })
	return uses
}
