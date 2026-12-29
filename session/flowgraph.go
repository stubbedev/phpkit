package session

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
)

type cellKind uint8

// A cell is a place that a value may be in. Path is the file of those that are at a node or an
// offset, and the class of a member and of what an object holds.
const (
	// cellValue is an expression, or a node that gives a variable its value.
	cellValue cellKind = iota
	// cellWritten is what is written to an expression, and cellLoopKey the key of a foreach.
	cellWritten
	cellLoopKey
	// cellVariable is a variable of the code at a node wherever that is, for those that have
	// other names. cellScopeIn is what may be written to any variable of the code, by its name
	// as an item, and cellScopeOut all of them.
	cellVariable
	cellScopeIn
	cellScopeOut
	// cellParam and cellParamOut are a parameter, by where it starts, as code is given it and as it
	// leaves it to who gave a reference. cellExtra are the arguments that no parameter takes.
	cellParam
	cellParamOut
	cellExtra
	cellThis
	cellReturn
	// cellReturnIn is what is written through a reference that code returned.
	cellReturnIn
	// cellSent is what any generator is sent, and cellThrown what is thrown.
	cellSent
	cellThrown
	cellProperty
	cellHookSet
	cellHookGet
	cellClassConstant
	cellConstant
	// cellHeldIn is what an object of a class is given without the name of a property, as an
	// item by its name where that is known, and cellHeldOut what it holds. Those Below are of
	// the class and its subclasses.
	cellHeldIn
	cellHeldInBelow
	cellHeldOut
	cellHeldOutBelow
	cellGlobals
	cellSuperglobal
	// cellCalls are the arguments of calls of which only the kind of code is known, and
	// cellAnswers what such code returns.
	cellCalls
	cellAnswers
	// cellReferred is what is written to any array, for those that hold a reference.
	cellReferred
	// cellBound is the property of a name of the objects that closures are bound to.
	cellBound
	cellIncludesIn
	cellIncludesOut
)

type cellKey struct {
	kind       cellKind
	at         uint32
	path, name string
}

// ofFile tells of a cell that only the code of its file leads to and from.
func (k cellKey) ofFile() bool {
	switch k.kind {
	case cellValue, cellWritten, cellLoopKey, cellVariable:
		return true
	}
	return false
}

type (
	cellID uint32
	// itemID is the key of an item: any that is not known, or that of all keys themselves.
	itemID uint32
	// partID is a place within a value: the keys that lead there, the outermost first. The
	// first is the value with all that is in it.
	partID uint32
)

const (
	anyItem itemID = iota
	theKeys
	namedItems
)

// longestPart bounds the keys that are followed. What is deeper counts as all that is there.
const longestPart = 4

type flowOp uint8

const (
	// flowSame is of the same value, flowInto of one that becomes an item of the other,
	// flowOutOf of one that was an item of it, and flowMade of one that is made of it.
	flowSame flowOp = iota
	flowInto
	flowOutOf
	flowMade
)

type flowPass uint8

const (
	// passHere stays within a run of the code, and passAnywhere may get to any other.
	passHere flowPass = iota
	passAnywhere
	passCall
	passReturn
)

type flowEdge struct {
	from, to                 cellID
	nextIn, nextOut, nextOne uint32
	// site is the call that a value passes, or none where that is not known.
	site cellID
	item itemID
	kind FlowKind
	op   flowOp
	pass flowPass
}

type flowOpen struct {
	next    uint32
	path    string
	node    ast.NodeID
	use     analyzer.Use
	forward bool
}

type flowCell struct {
	key           cellKey
	node          ast.NodeID
	in, out, open uint32
}

type flowPart struct {
	head itemID
	tail partID
}

// flowGraph holds the cells and what leads from one to another. The first of each is none.
type flowGraph struct {
	at     map[cellKey]cellID
	cells  []flowCell
	edges  []flowEdge
	opens  []flowOpen
	sites  map[cellID]uint32
	items  map[string]itemID
	parts  []flowPart
	partAt map[flowPart]partID
}

func newFlowGraph() flowGraph {
	return flowGraph{
		at: map[cellKey]cellID{}, cells: make([]flowCell, 1), edges: make([]flowEdge, 1), opens: make([]flowOpen, 1),
		sites: map[cellID]uint32{}, items: map[string]itemID{}, parts: make([]flowPart, 1), partAt: map[flowPart]partID{},
	}
}

func (g *flowGraph) cell(k cellKey) cellID {
	if id, ok := g.at[k]; ok {
		return id
	}
	id := cellID(len(g.cells))
	g.at[k] = id
	c := flowCell{key: k}
	if k.kind == cellValue || k.kind == cellLoopKey {
		c.node = ast.NodeID(k.at)
	}
	g.cells = append(g.cells, c)
	return id
}

func (g *flowGraph) item(name string) itemID {
	id, ok := g.items[name]
	if !ok {
		id = namedItems + itemID(len(g.items))
		g.items[name] = id
	}
	return id
}

func (g *flowGraph) connect(e flowEdge) {
	id := uint32(len(g.edges))
	from, to := &g.cells[e.from], &g.cells[e.to]
	e.nextOut, e.nextIn, from.out, to.in = from.out, to.in, id, id
	if e.site != 0 {
		e.nextOne, g.sites[e.site] = g.sites[e.site], id
	}
	g.edges = append(g.edges, e)
}

// within gives the part of an item that is in the part of a container.
func (g *flowGraph) within(head itemID, tail partID) partID {
	var keys [longestPart]itemID
	keys[0] = head
	n := 1
	for ; tail != 0 && n < longestPart; tail = g.parts[tail].tail {
		keys[n] = g.parts[tail].head
		n++
	}
	at := partID(0)
	for _, key := range slices.Backward(keys[:n]) {
		part := flowPart{head: key, tail: at}
		id, ok := g.partAt[part]
		if !ok {
			id = partID(len(g.parts))
			g.parts = append(g.parts, part)
			g.partAt[part] = id
		}
		at = id
	}
	return at
}

// without gives the part of an item that a part of its container is.
func (g *flowGraph) without(item itemID, part partID) (partID, bool) {
	if part == 0 {
		return 0, true
	}
	head := g.parts[part].head
	return g.parts[part].tail, head == item || item != theKeys && head != theKeys && (item == anyItem || head == anyItem)
}

// through gives the part of the value at the other end of an edge.
func (g *flowGraph) through(e *flowEdge, part partID, forward bool) (partID, bool) {
	switch {
	case e.op == flowMade:
		return 0, true
	case e.op == flowSame:
		return part, true
	case forward == (e.op == flowInto):
		return g.within(e.item, part), true
	}
	return g.without(e.item, part)
}

// flowState is a part of what is in a cell, as the code runs that a call went into: that of
// a frame, or of any for the first.
type flowState struct {
	cell  cellID
	part  partID
	frame uint32
}

type flowStep struct {
	flowState
	kind FlowKind
	// by is the step before, and through the one that left the code that was called there.
	by, through int32
	// enters tells of the first step within code that a call goes into.
	enters bool
	// again tells that it leads to a step that was there, or out of the code to a call.
	again bool
}

// flowWait is a step at which a call goes into a frame.
type flowWait struct {
	step int32
	site cellID
}

// flowFrame is a run of code that a value goes into at one cell. What leaves it only goes back
// to the calls that went in.
type flowFrame struct {
	waits []flowWait
	left  []int32
}

// waited tells whether a call waits. Those of one step come one after the other.
func (f *flowFrame) waited(w flowWait) bool {
	for _, last := range slices.Backward(f.waits) {
		if last.step != w.step {
			break
		}
		if last == w {
			return true
		}
	}
	return false
}

type flowAt struct {
	cell cellID
	part partID
}

// flowWalk goes through a graph from one cell, in one direction, as the tabulation of Reps,
// Horwitz and Sagiv does. It goes into each piece of code once for each part of a value.
type flowWalk struct {
	*flowGraph
	forward bool
	// reach makes sure that a cell has its edges, and enters tells whether to go on from it.
	reach  func(id cellID, anyCall bool)
	enters func(at cellID, s flowStep) bool

	steps  []flowStep
	seen   map[flowState]int32
	frames []flowFrame
	framed map[flowAt]uint32
	opened map[uint32]bool
	opens  []flowOpenAt
}

func newFlowWalk(g *flowGraph) flowWalk {
	return flowWalk{flowGraph: g, seen: map[flowState]int32{}, framed: map[flowAt]uint32{}, opened: map[uint32]bool{}}
}

type flowOpenAt struct {
	flowOpen
	step int32
}

func (w *flowWalk) add(s flowStep) {
	if s.through >= 0 {
		w.steps[s.through].again = true
	}
	if _, ok := w.seen[s.flowState]; ok {
		w.steps[max(s.by, 0)].again = true
		return
	}
	if whole := (flowState{cell: s.cell, frame: s.frame}); s.part != 0 {
		if _, ok := w.seen[whole]; ok {
			w.steps[max(s.by, 0)].again = true
			return
		}
	}
	w.seen[s.flowState] = int32(len(w.steps))
	w.steps = append(w.steps, s)
}

func (w *flowWalk) run(from cellID) {
	clear(w.seen)
	clear(w.framed)
	clear(w.opened)
	w.steps, w.opens, w.frames = w.steps[:0], w.opens[:0], append(w.frames[:0], flowFrame{})
	w.add(flowStep{cell: from, through: -1})
	for at := int32(0); int(at) < len(w.steps); at++ {
		s := w.steps[at]
		if !w.enters(s.cell, s) {
			continue
		}
		w.reach(s.cell, s.frame == 0)
		w.expand(at, s)
	}
}

func (w *flowWalk) expand(at int32, s flowStep) {
	c := w.cells[s.cell]
	for id := c.open; id != 0; id = w.flowGraph.opens[id].next {
		if o := w.flowGraph.opens[id]; o.forward == w.forward && !w.opened[id] && (s.frame == 0 || o.use.Why != analyzer.UnknownCaller) {
			w.opened[id] = true
			w.opens = append(w.opens, flowOpenAt{flowOpen: o, step: at})
		}
	}
	into, back := passReturn, passCall
	first := c.in
	if w.forward {
		into, back, first = passCall, passReturn, c.out
	}
	leaves := false
	for id := first; id != 0; {
		e := &w.edges[id]
		next := e.from
		id = e.nextIn
		if w.forward {
			next, id = e.to, e.nextOut
		}
		if e.pass == back && s.frame != 0 {
			leaves = true
			continue
		}
		part, ok := w.through(e, s.part, w.forward)
		if !ok {
			continue
		}
		step := flowStep{cell: next, part: part, kind: e.kind, by: at, through: -1}
		switch e.pass {
		case passHere:
			step.frame = s.frame
		case into:
			step.frame, step.enters = w.enter(flowAt{next, part}, flowWait{step: at, site: e.site}), true
		}
		w.add(step)
	}
	if leaves {
		w.frames[s.frame].left = append(w.frames[s.frame].left, at)
		for _, wait := range w.frames[s.frame].waits {
			w.leave(at, wait)
		}
	}
}

// enter gives the frame of code that a call goes into, and goes on with what left it before.
func (w *flowWalk) enter(at flowAt, from flowWait) uint32 {
	frame, ok := w.framed[at]
	if !ok {
		frame = uint32(len(w.frames))
		w.frames = append(w.frames, flowFrame{})
		w.framed[at] = frame
	}
	if f := &w.frames[frame]; !f.waited(from) {
		f.waits = append(f.waits, from)
		for _, left := range f.left {
			w.leave(left, from)
		}
	}
	return frame
}

// leave goes from a step that leaves code back to a call that went into it.
func (w *flowWalk) leave(left int32, to flowWait) {
	s, waits := w.steps[left], w.steps[to.step]
	for id := w.sites[to.site]; id != 0; id = w.edges[id].nextOne {
		e := &w.edges[id]
		here, next, back := e.to, e.from, passCall
		if w.forward {
			here, next, back = e.from, e.to, passReturn
		}
		if here != s.cell || e.pass != back {
			continue
		}
		if part, ok := w.through(e, s.part, w.forward); ok {
			w.add(flowStep{cell: next, part: part, frame: waits.frame, kind: e.kind, by: to.step, through: left})
		}
	}
}
