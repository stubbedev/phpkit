package session

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/token"
)

// FlowKind is how a value gets from one place to the next.
type FlowKind uint8

const (
	// FlowIs is of the value itself: it was assigned, picked by ?:, ?? or match, or returned.
	FlowIs FlowKind = iota
	// FlowComputes is of a value that is made of the other by an operator, a cast, text or a
	// function of PHP, as trim() does. A count or a comparison is made of what it is given too.
	FlowComputes
	// FlowItem is of an item or a key and the array that has it.
	FlowItem
	FlowArgument
	// FlowResult is of what code returns or yields and the call.
	FlowResult
	// FlowDefault is of the default of a parameter, a property or a static variable.
	FlowDefault
	FlowProperty
	FlowConstant
	// FlowShares is of a variable that has another name, or that a closure or a file takes over.
	FlowShares
	FlowThrown
	flowKinds
)

const (
	textFlowIs       = "is"
	textFlowComputes = "computes"
	textFlowItem     = "item"
	textFlowArgument = "argument"
	textFlowResult   = "result"
	textFlowDefault  = "default"
	textFlowProperty = "property"
	textFlowConstant = "constant"
	textFlowShares   = "shares"
	textFlowThrown   = "thrown"
)

var flowKindTexts = [flowKinds]string{
	FlowIs: textFlowIs, FlowComputes: textFlowComputes, FlowItem: textFlowItem, FlowArgument: textFlowArgument, FlowResult: textFlowResult,
	FlowDefault: textFlowDefault, FlowProperty: textFlowProperty, FlowConstant: textFlowConstant, FlowShares: textFlowShares, FlowThrown: textFlowThrown,
}

func (k FlowKind) String() string { return flowKindTexts[k] }

// Flow follows values through the project: through variables, items of arrays whose key is
// known, calls and what they return, properties, constants and globals. It takes in the code of
// a file once that a question gets to, and that of all files once one leaves by a parameter, a
// property or anything else that any code may use. It keeps what it knows for the next question.
//
// It tells of the project as it is meanwhile: make another after a change. It serves any
// number of goroutines, one at a time.
//
// The project is taken as installed, as Graph does. What decides whether code runs is no part of
// a value, and an object is itself: ask for its properties by their fetches. Nothing tells of
// what leaves the program and is read back, as from a file or the output buffer.
type Flow struct {
	s      *Session
	mu     sync.Mutex
	graph  flowGraph
	walks  flowWalk
	read   map[string]bool
	all    bool
	linked map[string]bool
	owned  map[cellKey]bool
}

func (s *Session) Flow() *Flow {
	f := &Flow{s: s, graph: newFlowGraph(), read: map[string]bool{}, linked: map[string]bool{}, owned: map[cellKey]bool{}}
	f.walks = newFlowWalk(&f.graph)
	return f
}

// FlowStep is a place that a value gets to or comes from, by the step By with a Kind between
// them. The first is what was asked about. Path and Node are an expression, or the ast.Param,
// ast.Foreach, ast.Catch or ast.ArrayItem that gives a variable its value, or the ast.Arg of what
// a call writes to. A property and a constant have a Symbol and no Node. End tells that there is
// nothing beyond it: a literal, a new object, what the request holds, or what is not followed.
type FlowStep struct {
	Path   string
	Node   ast.NodeID
	Symbol Symbol
	Kind   FlowKind
	By     int
	End    bool
	// through is the step that left the code which the step By calls, and entered tells of the
	// first step within such code.
	through int
	entered bool
}

// FlowOpen is where the value may come from or go to something that is not known, which
// Use.Why tells the reason of.
type FlowOpen struct {
	By   int
	Path string
	Node ast.NodeID
	Use  analyzer.Use
}

// FlowWalk is all that a question found, the nearest first.
type FlowWalk struct {
	Steps []FlowStep
	Open  []FlowOpen
}

// Way gives the steps between the first and a step: a way that code may go, which leaves a
// function to the call that it went in by.
func (w FlowWalk) Way(step int) (way []int) {
	for at := step; ; at = w.Steps[at].By {
		way = append(way, at)
		if w.Steps[at].through >= 0 {
			way = w.inside(way, w.Steps[at].through, w.Steps[at].By)
		}
		if at == 0 {
			break
		}
	}
	slices.Reverse(way)
	return slices.Compact(way)
}

// inside adds the steps within the code that a call at a step went into.
func (w FlowWalk) inside(way []int, left, call int) []int {
	for at := left; at != call && at != 0; at = w.Steps[at].By {
		way = append(way, at)
		if through := w.Steps[at].through; through >= 0 {
			way = w.inside(way, through, w.Steps[at].By)
		}
		if w.Steps[at].entered {
			break
		}
	}
	return way
}

// Origins gives all that the value of an expression may be, or be made of. Follow, when it is
// not nil, decides whether to go on from a step. The error may be that of ctx, which ends the
// search; the flow can be asked again.
func (f *Flow) Origins(ctx context.Context, path string, of ast.NodeID, follow func(FlowStep) bool) (FlowWalk, error) {
	return f.walk(ctx, path, of, false, follow)
}

// Reaches gives all that may get the value of an expression, or a value that is made of it:
// Origins the other way.
func (f *Flow) Reaches(ctx context.Context, path string, of ast.NodeID, follow func(FlowStep) bool) (FlowWalk, error) {
	return f.walk(ctx, path, of, true, follow)
}

func (f *Flow) walk(ctx context.Context, path string, of ast.NodeID, forward bool, follow func(FlowStep) bool) (FlowWalk, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.load(path); err != nil {
		return FlowWalk{}, err
	}
	from := f.first(path, of)
	w := &f.walks
	w.forward = forward
	decided := map[cellID]bool{}
	w.enters = func(at cellID, s flowStep) bool {
		if ctx.Err() != nil {
			return false
		}
		goesOn, known := decided[at]
		if !known {
			c := &f.graph.cells[at]
			goesOn = follow == nil || !shown(c) || follow(f.step(c, s.kind))
			decided[at] = goesOn
		}
		return goesOn
	}
	w.reach = func(at cellID, anyCall bool) { f.reach(ctx, at, forward, anyCall) }
	w.run(from)
	if err := ctx.Err(); err != nil {
		return FlowWalk{}, err
	}
	return f.found(w), nil
}

// first gives the cell of what is asked about. A parameter has one of its own.
func (f *Flow) first(path string, of ast.NodeID) cellID {
	at := cellKey{kind: cellValue, path: path, at: uint32(of)}
	f.s.Read(func(Declarations) {
		if held, err := f.s.file(path); err == nil {
			tree, _ := held.read()
			if n := tree.Node(of); n.Kind() == ast.KindParam {
				at = cellKey{kind: cellParam, path: path, at: n.Span().Start}
			}
		}
	})
	return f.graph.cell(at)
}

// shown tells of a cell that is a place in the code or has a name there.
func shown(c *flowCell) bool {
	return c.node != 0 || c.key.kind == cellProperty || c.key.kind == cellClassConstant || c.key.kind == cellConstant
}

var cellSymbols = map[cellKind]SymbolKind{cellProperty: SymbolProperty, cellClassConstant: SymbolClassConstant, cellConstant: SymbolConstant}

func (f *Flow) step(c *flowCell, kind FlowKind) FlowStep {
	s := FlowStep{Kind: kind, Node: c.node, through: -1}
	if of, ok := cellSymbols[c.key.kind]; ok {
		s.Symbol = Symbol{Kind: of, Class: c.key.path, Name: c.key.name}
		return s
	}
	s.Path = c.key.path
	return s
}

// found leaves out the steps that are no place in the code.
func (f *Flow) found(w *flowWalk) FlowWalk {
	places := 0
	for i, s := range w.steps {
		if i == 0 || shown(&f.graph.cells[s.cell]) {
			places++
		}
	}
	out := FlowWalk{Steps: make([]FlowStep, 0, places)}
	at, kinds, entered := make([]int, len(w.steps)), make([]FlowKind, len(w.steps)), make([]bool, len(w.steps))
	for i, s := range w.steps {
		by := int(s.by)
		kinds[i], entered[i] = s.kind, s.enters
		if i > 0 && !shown(&f.graph.cells[w.steps[by].cell]) {
			entered[i] = entered[i] || entered[by]
			if s.kind == FlowIs {
				kinds[i] = kinds[by]
			}
		}
		if i > 0 {
			at[i] = at[by]
		}
		if c := &f.graph.cells[s.cell]; i == 0 || shown(c) {
			step := f.step(c, kinds[i])
			step.By, step.entered = at[i], entered[i]
			if s.through >= 0 {
				step.through = at[s.through]
			}
			at[i] = len(out.Steps)
			out.Steps = append(out.Steps, step)
		}
	}
	leads := make([]bool, len(w.steps))
	for i := len(w.steps) - 1; i >= 0; i-- {
		s := w.steps[i]
		leads[i] = leads[i] || s.again
		if c := &f.graph.cells[s.cell]; i == 0 || shown(c) {
			out.Steps[at[i]].End = !leads[i]
			leads[i] = true
		}
		if i > 0 && leads[i] {
			leads[s.by] = true
		}
	}
	told := make(map[FlowOpen]struct{}, len(w.opens))
	for _, o := range w.opens {
		open := FlowOpen{Path: o.path, Node: o.node, Use: o.use}
		if _, twice := told[open]; twice {
			continue
		}
		told[open] = struct{}{}
		open.By = at[o.step]
		out.Open = append(out.Open, open)
	}
	return out
}

// reach takes in the code that leads on from a cell.
func (f *Flow) reach(ctx context.Context, at cellID, forward, anyCall bool) {
	if ctx.Err() != nil {
		return
	}
	key := f.graph.cells[at].key
	leaves := !key.ofFile()
	switch key.kind {
	case cellParam:
		leaves = !forward && anyCall
	case cellThis, cellExtra:
		leaves = !forward && anyCall
	case cellReturnIn:
		leaves = !forward && anyCall
	case cellReturn, cellParamOut:
		leaves = forward && anyCall
	}
	if leaves {
		f.loadAll(ctx)
	} else if !f.read[key.path] {
		// The file was there when another one was found to lead into it.
		_ = f.load(key.path)
	}
	if !anyCall || ctx.Err() != nil {
		return
	}
	if key.kind == cellParam && !forward {
		f.uncalled(at)
	}
}

// uncalled notes of a parameter that nothing in the project gives it anything.
func (f *Flow) uncalled(at cellID) {
	c := &f.graph.cells[at]
	if f.owned[c.key] {
		return
	}
	f.owned[c.key] = true
	for id := c.in; id != 0; id = f.graph.edges[id].nextIn {
		if e := &f.graph.edges[id]; e.pass != passHere && (e.pass != passCall || e.site != 0 || f.graph.cells[e.from].in != 0) {
			return
		}
	}
	f.graph.opened(at, flowOpen{path: c.key.path, node: c.node, use: analyzer.Use{Kind: analyzer.UseCall, Why: analyzer.UnknownCaller}})
}

func (f *Flow) load(path string) error {
	if f.read[path] {
		return nil
	}
	seen, err := f.s.InspectUses(path)
	if err != nil {
		return err
	}
	f.s.Read(func(in Declarations) { f.add(path, f.s.flowsOf(path, in, seen)) })
	return nil
}

// loadAll takes in what is left in the order of the files. Once it is stopped it takes in no file
// behind one that it left out: the order of the steps that are as near goes by it.
func (f *Flow) loadAll(ctx context.Context) {
	if f.all {
		return
	}
	stopped := false
	paths := slices.DeleteFunc(f.s.Files(), func(path string) bool { return f.read[path] })
	parallel.OrderedByCost(f.s.costs(paths), func(i int) *fileFlows {
		if ctx.Err() != nil {
			return nil
		}
		seen, err := f.s.InspectUses(paths[i])
		if err != nil {
			return nil
		}
		var found fileFlows
		f.s.Read(func(in Declarations) { found = f.s.flowsOf(paths[i], in, seen) })
		return &found
	}, func(i int, found *fileFlows) {
		stopped = stopped || found == nil && ctx.Err() != nil
		if found != nil && !stopped {
			f.add(paths[i], *found)
		}
	})
	f.all = !stopped
}

// add takes the flows of a file into the graph.
func (f *Flow) add(path string, found fileFlows) {
	f.read[path] = true
	g := &f.graph
	cell := func(k cellKey) cellID {
		if k == (cellKey{}) {
			return 0
		}
		return g.cell(k)
	}
	connect := func(e keyedEdge) {
		item := e.item.id
		if item == namedItems {
			item = g.item(e.item.name)
		}
		g.connect(flowEdge{from: cell(e.from), to: cell(e.to), site: cell(e.site), item: item, kind: e.kind, op: e.op, pass: e.pass})
	}
	for _, e := range found.edges {
		connect(e)
	}
	for _, o := range found.opens {
		g.opened(cell(o.at), flowOpen{path: path, node: o.node, use: o.use, forward: o.forward})
	}
	for at, node := range found.params {
		g.cells[cell(at)].node = node
	}
	if !f.linked[anyClass] {
		f.linkClass(anyClass, nil, connect)
	}
	for _, class := range slices.Sorted(maps.Keys(found.above)) {
		if !f.linked[class] {
			f.linkClass(class, found.above[class], connect)
		}
	}
	properties := slices.SortedFunc(maps.Keys(found.declared), func(x, y classProperty) int {
		return cmp.Or(strings.Compare(x.class, y.class), strings.Compare(x.name, y.name))
	})
	for _, of := range properties {
		f.linkProperty(of, found.declared[of], found.above[of.class], connect)
	}
}

func (g *flowGraph) opened(at cellID, o flowOpen) {
	o.next, g.cells[at].open = g.cells[at].open, uint32(len(g.opens))
	g.opens = append(g.opens, o)
}

// linkClass leads what an object is given without a name to what it holds, and both to the
// cells of the classes above.
func (f *Flow) linkClass(class string, above []string, connect func(keyedEdge)) {
	f.linked[class] = true
	in, out := cellKey{kind: cellHeldIn, path: class}, cellKey{kind: cellHeldOut, path: class}
	leads := func(from, to cellKey) {
		connect(keyedEdge{from: from, to: to, kind: FlowProperty, pass: passAnywhere})
	}
	leads(in, out)
	for _, a := range append([]string{class}, above...) {
		leads(in, cellKey{kind: cellHeldInBelow, path: a})
		leads(out, cellKey{kind: cellHeldOutBelow, path: a})
	}
}

// linkProperty leads a property to what the objects that have it hold.
func (f *Flow) linkProperty(of classProperty, declared declaredProperty, above []string, connect func(keyedEdge)) {
	at := cellKey{kind: cellProperty, path: of.class, name: of.name}
	if f.owned[at] {
		return
	}
	f.owned[at] = true
	leads := func(from, to cellKey, op flowOp) {
		connect(keyedEdge{from: from, to: to, item: namedItem(of.name), op: op, kind: FlowProperty, pass: passAnywhere})
	}
	for _, class := range declared.above {
		redeclared := cellKey{kind: cellProperty, path: class, name: of.name}
		leads(at, redeclared, flowSame)
		leads(redeclared, at, flowSame)
	}
	if declared.static {
		leads(at, cellKey{kind: cellHeldOut, path: anyStatic}, flowInto)
		leads(cellKey{kind: cellHeldIn, path: anyStatic}, at, flowOutOf)
		return
	}
	if of.class == token.TextNone {
		return
	}
	if declared.restored {
		leads(cellKey{kind: cellHeldIn, path: anyRestored}, at, flowOutOf)
	}
	leads(at, cellKey{kind: cellHeldOut, path: of.class}, flowInto)
	leads(cellKey{kind: cellHeldInBelow, path: of.class}, at, flowOutOf)
	for _, a := range above {
		leads(cellKey{kind: cellHeldIn, path: a}, at, flowOutOf)
	}
}
