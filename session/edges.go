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
	to        Code
	fan       *fan
	node      ast.NodeID
	open      analyzer.Use
	at        ast.Span
	certainty Certainty
	by        Cause
	kind      calling.Kind
	on        calling.Subject
}

func (e graphEdge) isOpen() bool { return e.to == Code{} && e.fan == nil }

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
	codes numbered[Code]
	at    map[Symbol]int
	lists []symbolEdges
	// asked are the fans that the file asked for, by the numbers of their keys.
	asked map[uint32]struct{}
	// itself are those that a framework makes without any code.
	itself []packedEdge
}

type symbolEdges struct {
	of    Symbol
	edges []packedEdge
}

func newFoundEdges() *foundEdges {
	return &foundEdges{at: map[Symbol]int{}, asked: map[uint32]struct{}{}}
}

// reset has it serve for another file.
func (f *foundEdges) reset() {
	clear(f.at)
	clear(f.asked)
	f.numbering.reset()
	f.codes.reset()
	for i := range f.lists {
		f.lists[i].edges = f.lists[i].edges[:0]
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

func (f *foundEdges) add(of Symbol, e graphEdge) {
	list := f.from(of)
	list.edges = append(list.edges, f.pack(e))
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
func (n *numbering) unpack(p *packedEdge, code func(uint32) Code) graphEdge {
	e := graphEdge{node: p.node, at: p.at, certainty: p.certainty, by: p.by, kind: p.kind}
	switch p.end {
	case endCode:
		e.to = code(p.to)
	case endFan:
		e.fan = n.fans.all[p.to]
	case endOpen:
		e.open = n.uses.all[p.to]
	}
	if p.on != 0 {
		e.on = n.subjects.all[p.on-1]
	}
	return e
}

func (f *foundEdges) unpack(p *packedEdge) graphEdge {
	return f.numbering.unpack(p, func(id uint32) Code { return f.codes.all[id] })
}

func (g *graphEdges) unpack(p *packedEdge) graphEdge { return g.numbering.unpack(p, g.codes.at) }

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

func (p *packedEdge) says(certainty Certainty) telling { return telling{certainty, p.by, p.on != 0} }

// edgeRange are the edges from some code, one after the other.
type edgeRange struct {
	from       uint32
	first, end edgeID
}

// edgeList holds edges by their number in blocks, so that it grows without being copied.
type edgeList struct {
	blocks [][]packedEdge
	count  edgeID
}

const edgesPerBlock = 1 << 14

func (l *edgeList) at(id edgeID) *packedEdge { return &l.blocks[id/edgesPerBlock][id%edgesPerBlock] }

func (l *edgeList) add(e packedEdge) {
	in := int(l.count / edgesPerBlock)
	if in == len(l.blocks) {
		var block []packedEdge
		if in > 0 {
			block = make([]packedEdge, 0, edgesPerBlock)
		}
		l.blocks = append(l.blocks, block)
	}
	l.blocks[in] = append(l.blocks[in], e)
	l.count++
}

// cut leaves the edges up to one.
func (l *edgeList) cut(from edgeID) {
	whole, rest := int(from/edgesPerBlock), from%edgesPerBlock
	if rest > 0 {
		l.blocks[whole] = l.blocks[whole][:rest:rest]
		whole++
	}
	clear(l.blocks[whole:])
	l.blocks, l.count = l.blocks[:whole], from
}

func (l *edgeList) all() iter.Seq2[edgeID, *packedEdge] {
	return func(yield func(edgeID, *packedEdge) bool) {
		id := edgeID(0)
		for _, block := range l.blocks {
			for i := range block {
				if !yield(id, &block[i]) {
					return
				}
				id++
			}
		}
	}
}

// graphEdges are all edges that a Graph read.
type graphEdges struct {
	numbering
	codes codeTable
	edges edgeList
	files map[string][]edgeRange
	// own are those that a framework makes without any code, by the file that says so, which they are from.
	own map[string][]packedEdge
}

// take adds the edges of a file, sorted by the code that they are from.
func (g *graphEdges) take(path string, found *foundEdges) {
	slices.SortFunc(found.lists, func(x, y symbolEdges) int { return compareSymbols(x.of, y.of) })
	ranges := g.files[path]
	var known renumbering
	for _, list := range found.lists {
		if len(list.edges) == 0 {
			continue
		}
		in := edgeRange{from: g.codes.number(Code{Symbol: list.of, Path: path}), first: g.edges.count}
		for _, e := range list.edges {
			e = g.renumber(e, found, &known)
			e.from = in.from
			g.edges.add(e)
		}
		in.end = g.edges.count
		ranges = append(ranges, in)
	}
	g.files[path] = ranges
	if len(found.itself) == 0 {
		return
	}
	own, from := make([]packedEdge, len(found.itself)), g.codes.number(Code{Path: path})
	for i, e := range found.itself {
		own[i] = g.renumber(e, found, &known)
		own[i].from = from
	}
	g.own[path] = own
}

// cut takes away the edges from one on, which are the last ones of their files.
func (g *graphEdges) cut(from edgeID) {
	g.edges.cut(from)
	for path, ranges := range g.files {
		g.files[path] = slices.DeleteFunc(ranges, func(r edgeRange) bool { return r.first >= from })
	}
}

// arrange puts the edges in the order of the files, without those of a file that is gone.
func (g *graphEdges) arrange(paths []string) {
	var arranged edgeList
	for _, path := range paths {
		ranges := g.files[path]
		for i, r := range ranges {
			ranges[i].first = arranged.count
			for id := r.first; id < r.end; id++ {
				arranged.add(*g.edges.at(id))
			}
			ranges[i].end = arranged.count
		}
	}
	g.edges = arranged
}

func (g *graphEdges) edge(id edgeID) graphEdge { return g.unpack(g.edges.at(id)) }

func (g *graphEdges) inward(id edgeID) inward {
	from := g.codes.at(g.edges.at(id).from)
	return inward{from: from, path: from.Path, graphEdge: g.edge(id)}
}

// from gives the edges from some code.
func (g *graphEdges) from(code Code) func(yield func(edgeID) bool) {
	return func(yield func(edgeID) bool) {
		of, known := g.codes.find(code)
		if !known {
			return
		}
		for _, in := range g.files[code.Path] {
			for id := in.first; in.from == of && id < in.end; id++ {
				if !yield(id) {
					return
				}
			}
		}
	}
}

// inwardEdges are the edges of all files by what they lead to, and what a framework runs by itself.
type inwardEdges struct {
	itself map[uint32][]packedEdge
	// direct are the edges to each code, and fanned what it is of the fans that are used.
	direct grouped[edgeID]
	fanned grouped[fanMember]
	// fans are the uses of each fan.
	fans grouped[edgeID]
	// open are the uses of what is not all known. Those that may be of a member of one name are
	// in named, by the name in lower case, and the others in unnamed, by their places in open.
	open    []edgeID
	named   map[string][]uint32
	unnamed []openUses
}

// fanMember is a place among the members of the fan of a number.
type fanMember struct{ fan, at uint32 }

// openUses are the uses that say the same.
type openUses struct {
	use analyzer.Use
	in  []uint32
}

// turn finds the edges by what they lead to, in the order of the files that are given.
func (g *graphEdges) turn(paths []string) *inwardEdges {
	in := &inwardEdges{itself: map[uint32][]packedEdge{}, direct: groups[edgeID](g.codes.len()), fanned: groups[fanMember](g.codes.len()), named: map[string][]uint32{}, fans: groups[edgeID](len(g.fans.all))}
	for _, path := range paths {
		for _, one := range g.own[path] {
			if !slices.Contains(in.itself[one.to], one) {
				in.itself[one.to] = append(in.itself[one.to], one)
			}
		}
	}
	waiting := make([]bool, len(g.fans.all))
	for _, e := range g.edges.all() {
		switch e.end {
		case endCode:
			in.direct.count(e.to)
		case endFan:
			in.fans.count(e.to)
			if waiting[e.to] {
				continue
			}
			waiting[e.to] = true
			for _, to := range g.fans.all[e.to].members {
				in.fanned.count(to.code)
			}
		}
	}
	in.direct.arrange()
	in.fans.arrange()
	in.fanned.arrange()
	unnamed := map[analyzer.Use]int{}
	for _, path := range paths {
		for _, of := range g.files[path] {
			for id := of.first; id < of.end; id++ {
				switch e := g.edges.at(id); e.end {
				case endCode:
					in.direct.put(e.to, id)
				case endFan:
					in.fans.put(e.to, id)
					if !waiting[e.to] {
						continue
					}
					waiting[e.to] = false
					for i, to := range g.fans.all[e.to].members {
						in.fanned.put(to.code, fanMember{e.to, uint32(i)})
					}
				case endOpen:
					in.opened(g.uses.all[e.to], id, unnamed)
				}
			}
		}
	}
	return in
}

func (in *inwardEdges) opened(use analyzer.Use, id edgeID, unnamed map[analyzer.Use]int) {
	at := uint32(len(in.open))
	in.open = append(in.open, id)
	if name, ok := oneName(use); ok {
		in.named[name] = append(in.named[name], at)
		return
	}
	use.Closure, use.Leading = 0, 0
	i, known := unnamed[use]
	if !known {
		i, unnamed[use] = len(in.unnamed), len(in.unnamed)
		in.unnamed = append(in.unnamed, openUses{use: use})
	}
	in.unnamed[i].in = append(in.unnamed[i].in, at)
}

func (g *graphEdges) directly(in *inwardEdges, code Code) []edgeID {
	of, known := g.codes.find(code)
	if !known || int(of) >= in.direct.len() {
		return nil
	}
	return in.direct.of(of)
}

// among gives where some code is among the members of the fans that are used.
func (g *graphEdges) among(in *inwardEdges, code Code) []fanMember {
	of, known := g.codes.find(code)
	if !known || int(of) >= in.fanned.len() {
		return nil
	}
	return in.fanned.of(of)
}

// used tells whether anything uses some code. A fan is only among those of its members when something uses it.
func (in *inwardEdges) used(g *graphEdges, code Code) bool {
	return len(g.itself(in, code))+len(g.directly(in, code))+len(g.among(in, code)) > 0
}

// itself gives the uses of some code that no code of the project has a part in.
func (g *graphEdges) itself(in *inwardEdges, code Code) []packedEdge {
	of, known := g.codes.find(code)
	if !known {
		return nil
	}
	return in.itself[of]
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

func (p *packedEdge) place() usePlace { return usePlace{p.from, p.at} }

// add finds the uses of some code. Of several from one place to it, of which one is of a fan, the one
// stands that says the most.
func (a *arrivals) add(code Code) {
	itself := a.g.itself(a.in, code)
	for i := range itself {
		one := &itself[i]
		a.uses = append(a.uses, arrived{itself: one, node: one.node, certainty: one.certainty, kind: one.kind})
	}
	first := len(a.uses)
	for _, id := range a.g.directly(a.in, code) {
		e := a.g.edges.at(id)
		a.uses = append(a.uses, arrived{edge: id, node: e.node, certainty: e.certainty, kind: e.kind})
	}
	fanned := a.g.among(a.in, code)
	if len(fanned) == 0 {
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
	a.fans = a.g.inOrder(a.in, fanned, a.fans[:0])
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
		one = inward{path: g.codes.path(use.itself.from), graphEdge: g.unpack(use.itself)}
	} else {
		one = g.inward(use.edge)
	}
	one.node, one.certainty, one.kind = use.node, use.certainty, use.kind
	return one
}

// at tells where an arrival is.
func (a *arrivals) at(use *arrived) (path string, start uint32) {
	e := use.itself
	if e == nil {
		e = a.g.edges.at(use.edge)
	}
	return a.g.codes.path(e.from), e.at.Start
}

// sorted gives the uses that were found by file and place.
func (a *arrivals) sorted() iter.Seq[inward] {
	slices.SortStableFunc(a.uses, func(x, y arrived) int {
		xPath, xStart := a.at(&x)
		yPath, yStart := a.at(&y)
		return cmp.Or(cmp.Compare(xPath, yPath), cmp.Compare(xStart, yStart), cmp.Compare(x.certainty, y.certainty))
	})
	return func(yield func(inward) bool) {
		for i := range a.uses {
			if !yield(a.g.edgeOf(&a.uses[i])) {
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
func (g *graphEdges) inOrder(in *inwardEdges, fanned []fanMember, uses []fanUse) []fanUse {
	for _, of := range fanned {
		member := &g.fans.all[of.fan].members[of.at]
		for _, id := range in.fans.of(of.fan) {
			uses = append(uses, fanUse{id, member})
		}
	}
	slices.SortFunc(uses, func(x, y fanUse) int { return cmp.Compare(x.id, y.id) })
	return uses
}
