package session

import (
	"cmp"
	"context"
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/calling"
)

// Certainty tells how sure it is that code uses something.
type Certainty = calling.Certainty

const (
	Certain  = calling.Certain
	Possible = calling.Possible
	ByName   = calling.ByName
)

// Limit tells where Graph.To stops. The zero Limit follows every use that is not ByName to its end.
type Limit struct {
	// Depth is how many uses it follows one after the other, or 0 for any number.
	Depth int
	// ByName goes on from code of which only the name says that it uses something.
	ByName bool
}

// Caller is code that uses, by so many uses one after the other as Depth tells, what was asked for.
// Those that were asked for have Depth 0. Certainty is that of the surest way there. Beyond tells
// that a limit kept Graph.To from looking who uses it in turn.
type Caller struct {
	Code
	Depth     int
	Certainty Certainty
	Beyond    bool
}

// Arrival is a place that uses what a step is of. From and To are places among the Steps, and Node
// is what does it. By tells how it comes about: where a framework does it, Kind has what it takes the
// code for and On what makes it. From is Outside where no code of the project has a part in it.
type Arrival struct {
	Location
	From, To  int
	Node      ast.NodeID
	Certainty Certainty
	By        Cause
	Kind      calling.Kind
	On        calling.Subject
}

// Outside is the From of an Arrival that a framework makes by itself.
const Outside = -1

// Unresolved is a use in some code of which it is not known what it is of, and which may be of what
// the step To is of. Use.Why has the reason.
type Unresolved struct {
	Location
	From Code
	To   int
	Node ast.NodeID
	Use  analyzer.Use
}

// Callers is what reaches some code: the Steps from the nearest on. The places that use them are read from the graph as
// they are asked for, so the Callers are only good until the next Update of it.
type Callers struct {
	Steps []Caller
	stepPlaces
	u *usage
}

// stepPlaces are the places of steps by the number of their code. Unnumbered are those that were asked for of which there
// was no number, as no edge is from or to them.
type stepPlaces struct {
	at         map[uint32]int
	unnumbered map[Code]int
}

// Reached gives the step of code that uses, in whatever way, what was asked for.
func (c Callers) Reached(code Code) (step int, ok bool) {
	if len(c.Steps) == 0 {
		return 0, false
	}
	if of, known := c.u.codes.find(code); known {
		if step, ok = c.at[of]; ok {
			return step, ok
		}
	}
	step, ok = c.unnumbered[code]
	return step, ok
}

// inward is an edge seen from what it leads to.
type inward struct {
	from Code
	path string
	graphEdge
}

// Reaching is From the other way around: it gives all that uses some code, and what uses that, from
// the nearest on, as far as the limit lets it. A method is used by a call of one that it overrides
// too, which may run it, and an anonymous class by the code that makes it. The first question reads
// the whole project. The error is that of ctx, which ends the search; the graph can be asked again.
func (g *Graph) Reaching(ctx context.Context, limit Limit, of ...Code) ([]Caller, error) {
	found, err := g.To(ctx, limit, of...)
	return found.Steps, err
}

// To gives with what Reaching does each place that uses it. Code that no longer is there can be asked
// for as well, as the calls that are left of it are Open.
func (g *Graph) To(ctx context.Context, limit Limit, of ...Code) (Callers, error) {
	if err := g.ReadAll(ctx); err != nil {
		return Callers{}, err
	}
	return g.callers(ctx, limit, of)
}

func (l Limit) stops(step Caller, asked bool) bool {
	return l.Depth > 0 && step.Depth >= l.Depth || !asked && !l.ByName && step.Certainty == ByName
}

// toward is a walk over the code that leads to some other.
type toward struct {
	u     *usage
	limit Limit
	asked int
	steps []Caller
	stepPlaces
	// fans and batches have how sure the way was by which each was followed. Another way only tells more if it is surer.
	fans, batches map[uint32]Certainty
	next          []int
}

// ask has the walk begin at code.
func (w *toward) ask(code Code) {
	if of, known := w.u.codes.find(code); known {
		w.reach(of, 0, Certain)
		return
	}
	if _, twice := w.unnumbered[code]; twice {
		return
	}
	if w.unnumbered == nil {
		w.unnumbered = map[Code]int{}
	}
	w.unnumbered[code] = w.add(Caller{Code: code, Certainty: Certain, Beyond: true})
}

// add has a step followed, and gives its place.
func (w *toward) add(step Caller) int {
	i := len(w.steps)
	w.steps, w.next = append(w.steps, step), append(w.next, i)
	return i
}

// reach comes to the code of a number, and has it followed when no way before was as sure.
func (w *toward) reach(of uint32, depth int, certainty Certainty) {
	i, known := w.at[of]
	switch {
	case !known:
		w.at[of] = w.add(Caller{Code: w.u.codes.at(of), Depth: depth, Certainty: certainty, Beyond: true})
		return
	case certainty < w.steps[i].Certainty:
		w.steps[i].Certainty = certainty
	default:
		return
	}
	w.next = append(w.next, i)
}

// compare puts the nearer step first, and of those that are as near the one whose code comes first, as the edges have no
// order that stands: it is another one once files have been read again.
func (c Caller) compare(with Caller) int {
	return cmp.Or(cmp.Compare(c.Depth, with.Depth), compareCode(c.Code, with.Code))
}

// arrange gives the steps their order, behind those that were asked for.
func (w *toward) arrange() {
	found := w.steps[w.asked:]
	slices.SortFunc(found, Caller.compare)
	for i, step := range found {
		of, _ := w.u.codes.find(step.Code)
		w.at[of] = w.asked + i
	}
}

func (w *toward) follow(i int) {
	step := w.steps[i]
	if w.limit.stops(step, i < w.asked) {
		return
	}
	w.steps[i].Beyond = false
	for code := range usedAs(step.Code) {
		number, known := w.u.codes.find(code)
		if !known {
			continue
		}
		for id := range w.u.into.singly(number) {
			w.use(id, step.Depth, step.Certainty)
		}
		for of := range w.u.into.within(number) {
			if before, followed := w.batches[of]; followed && before <= step.Certainty {
				continue
			}
			w.batches[of] = step.Certainty
			for id := range w.u.into.batch(of) {
				w.use(id, step.Depth, step.Certainty)
			}
		}
		for of := range w.u.into.among(number) {
			certainty := max(step.Certainty, w.u.fans.all[of.fan].members[of.at].certainty)
			if before, followed := w.fans[of.fan]; followed && before <= certainty {
				continue
			}
			w.fans[of.fan] = certainty
			for id := range w.u.into.fan(of.fan) {
				w.use(id, step.Depth, certainty)
			}
		}
	}
}

func (w *toward) use(id edgeID, depth int, certainty Certainty) {
	e := w.u.edges.at(id)
	w.reach(e.from, depth+1, max(certainty, e.certainty))
}

// usedAs gives code and, for a member of an anonymous class, the class.
func usedAs(code Code) iter.Seq[Code] {
	return func(yield func(Code) bool) {
		if !yield(code) {
			return
		}
		if _, _, anonymous := codex.ParseAnonymousClassName(code.Symbol.Class); anonymous {
			yield(Code{Symbol: Symbol{Kind: SymbolClass, Name: code.Symbol.Class}, Path: code.Path})
		}
	}
}

// Arrivals gives the places that use the steps, those of the first one first and each step's by file and place. A call
// that may be of many members is given for each of them that is a step.
func (c Callers) Arrivals() iter.Seq[Arrival] {
	return func(yield func(Arrival) bool) {
		if len(c.Steps) == 0 {
			return
		}
		found := arrivals{g: &c.u.graphEdges, in: c.u.into}
		for to, step := range c.Steps {
			if step.Beyond {
				continue
			}
			found.uses = found.uses[:0]
			for code := range usedAs(step.Code) {
				found.add(code)
			}
			for one := range found.sorted() {
				if !yield(c.arrival(one, to)) {
					return
				}
			}
		}
	}
}

func (c Callers) arrival(of *arrived, to int) Arrival {
	one := c.u.edgeOf(of)
	use := Arrival{Path: one.path, Span: one.at, From: Outside, To: to, Node: one.node, Certainty: one.certainty, By: one.by, Kind: one.kind, On: one.on}
	if of.itself == nil {
		use.From = c.at[c.u.edges.at(of.edge).from]
	}
	return use
}

// target is a step that a use may be of, and the member of a fan that has it so.
type target struct {
	step int
	of   *member
}

// nearest finds what each use of the steps leads to.
type nearest struct {
	Callers
	// makes are the steps in anonymous classes, by the number of the class, whose uses are theirs as well.
	makes map[uint32][]int
	fans  map[uint32][]target
	found map[nearUse]int
	uses  []nearArrival
}

type nearUse struct {
	usePlace
	step int
}

type nearArrival struct {
	arrived
	step, more int
}

// Nearest gives each use of the steps as Arrivals does, but goes over the uses, by the step that they are in. One that
// may be of many steps is given for the nearest of them, up to so many, and the last of these with the number of the
// others.
func (c Callers) Nearest(most int) iter.Seq2[Arrival, int] {
	return func(yield func(Arrival, int) bool) {
		n := nearest{Callers: c, makes: map[uint32][]int{}, fans: map[uint32][]target{}, found: map[nearUse]int{}}
		for i, step := range c.Steps {
			if step.Beyond {
				continue
			}
			for code := range usedAs(step.Code) {
				number, known := c.u.codes.find(code)
				if !known {
					continue
				}
				if code != step.Code {
					n.makes[number] = append(n.makes[number], i)
				}
				itself := c.u.into.itself[number]
				for at := range itself {
					one := &itself[at]
					n.uses = append(n.uses, nearArrival{itself: one, node: one.node, certainty: one.certainty, kind: one.kind, step: i})
				}
			}
		}
		if !n.give(yield) {
			return
		}
		for _, step := range c.Steps {
			n.from(step.Code, most)
			if !n.give(yield) {
				return
			}
		}
	}
}

// stepsOf gives the steps that a use of the code of a number is of.
func (n *nearest) stepsOf(code uint32) iter.Seq[int] {
	return func(yield func(int) bool) {
		if step, reached := n.at[code]; reached && !n.Steps[step].Beyond && !yield(step) {
			return
		}
		for _, step := range n.makes[code] {
			if !yield(step) {
				return
			}
		}
	}
}

func (n *nearest) give(yield func(Arrival, int) bool) bool {
	for i := range n.uses {
		use := &n.uses[i]
		if !yield(n.arrival(&use.arrived, use.step), use.more) {
			return false
		}
	}
	n.uses = n.uses[:0]
	return true
}

// from finds the uses in some code. Those of a fan come last, as they join with others from the same place.
func (n *nearest) from(code Code, most int) {
	clear(n.found)
	var fanned []edgeID
	for id := range n.u.from(code) {
		e := n.u.edges.at(id)
		if e.end == endFan {
			fanned = append(fanned, id)
			continue
		}
		for to := range n.u.codesOf(e) {
			for step := range n.stepsOf(to) {
				at := nearUse{e.place(), step}
				if before, twice := n.found[at]; !twice || e.certainty < n.uses[before].certainty {
					n.found[at] = len(n.uses)
				}
				n.uses = append(n.uses, nearArrival{edge: id, node: e.node, certainty: e.certainty, kind: e.kind, step: step})
			}
		}
	}
	slices.SortStableFunc(fanned, func(x, y edgeID) int { return n.u.edges.at(x).place().compare(n.u.edges.at(y).place()) })
	for len(fanned) > 0 {
		at := n.u.edges.at(fanned[0]).place()
		same := 1
		for same < len(fanned) && n.u.edges.at(fanned[same]).place() == at {
			same++
		}
		named, others := n.among(fanned[:same], most)
		fanned = fanned[same:]
		if len(named) == 0 {
			continue
		}
		named[len(named)-1].more = n.countOthers(at, others)
		for _, use := range named {
			before, twice := n.found[nearUse{at, use.step}]
			if !twice {
				n.uses = append(n.uses, use)
				continue
			}
			n.uses[before].arrived = n.u.merged(n.uses[before].arrived, use.arrived)
			n.uses[before].more = use.more
		}
	}
}

// among gives the arrivals at the nearest steps that some edges of fans from one place may lead to, and the others.
func (n *nearest) among(edges []edgeID, most int) (named []nearArrival, others []target) {
	if len(edges) == 1 {
		targets := n.targets(n.u.edges.at(edges[0]).to)
		first := min(most, len(targets))
		for _, to := range targets[:first] {
			named = append(named, nearArrival{arrived: n.u.ofFan(edges[0], to.of), step: to.step})
		}
		return named, targets[first:]
	}
	at := map[int]int{}
	for _, id := range edges {
		for _, to := range n.targets(n.u.edges.at(id).to) {
			use := n.u.ofFan(id, to.of)
			if before, twice := at[to.step]; twice {
				named[before].arrived = n.u.merged(named[before].arrived, use)
				continue
			}
			at[to.step] = len(named)
			named = append(named, nearArrival{arrived: use, step: to.step})
		}
	}
	slices.SortFunc(named, func(x, y nearArrival) int { return cmp.Compare(x.step, y.step) })
	first := min(most, len(named))
	for _, use := range named[first:] {
		others = append(others, target{step: use.step})
	}
	return named[:first], others
}

// countOthers counts the targets that no use of the code at hand is given for at the same place.
func (n *nearest) countOthers(at usePlace, targets []target) int {
	count := len(targets)
	if count == 0 {
		return 0
	}
	for i := range n.uses {
		use := &n.uses[i]
		if n.u.edges.at(use.edge).place() != at {
			continue
		}
		if _, among := slices.BinarySearchFunc(targets, use.step, func(t target, step int) int { return cmp.Compare(t.step, step) }); among {
			count--
		}
	}
	return count
}

// targets gives the steps that are among the members of a fan, the nearest first.
func (n *nearest) targets(number uint32) []target {
	targets, known := n.fans[number]
	if known {
		return targets
	}
	members := n.u.fans.all[number].members
	for i := range members {
		for step := range n.stepsOf(members[i].code) {
			targets = append(targets, target{step, &members[i]})
		}
	}
	slices.SortFunc(targets, func(x, y target) int { return cmp.Compare(x.step, y.step) })
	n.fans[number] = targets
	return targets
}

// Open gives the places that may use the steps, in the order of these. One that may use several comes with each.
func (c Callers) Open() iter.Seq[Unresolved] { return c.open((*openFor).again) }

// NearestOpen is Open with each place only for the nearest of the steps that it may use.
func (c Callers) NearestOpen() iter.Seq[Unresolved] { return c.open((*openFor).next) }

// NumOpen gives for each step that some places may use how many these are, as Open has them.
func (c Callers) NumOpen() iter.Seq2[int, int] {
	return func(yield func(step, places int) bool) {
		open := &openFor{usage: c.u}
		for to, step := range c.Steps {
			if step.Beyond {
				continue
			}
			if places := open.count(step.Symbol); places > 0 && !yield(to, places) {
				return
			}
		}
	}
}

func (c Callers) open(of func(*openFor, Symbol) []edgeID) iter.Seq[Unresolved] {
	return func(yield func(Unresolved) bool) {
		open := &openFor{usage: c.u}
		for to, step := range c.Steps {
			if step.Beyond {
				continue
			}
			for _, id := range of(open, step.Symbol) {
				use := c.u.inward(id)
				if !yield(Unresolved{Path: use.from.Path, Span: use.at, From: use.from, To: to, Node: use.node, Use: use.open}) {
					return
				}
			}
		}
	}
}

// ReadAll reads the uses in all files, as the first question that needs them all does.
func (g *Graph) ReadAll(ctx context.Context) error {
	if g.into != nil {
		return ctx.Err()
	}
	paths := slices.Clone(g.s.Files())
	if err := g.readFiles(ctx, slices.Clone(paths)); err != nil {
		return err
	}
	others, err := g.readOthers()
	if err != nil {
		return err
	}
	known := make(map[string]struct{}, len(paths)+len(others))
	for _, path := range paths {
		known[path] = struct{}{}
	}
	for _, path := range others {
		if _, twice := known[path]; !twice {
			known[path] = struct{}{}
			paths = append(paths, path)
		}
	}
	g.gather(paths)
	g.joinsAnew = g.joinsAnew || g.registersOther()
	if g.joinsAnew {
		for path := range g.triggered {
			g.drop(g.triggered, path)
		}
	}
	g.join()
	g.paths = paths
	if g.turned.few(g.edges.count) {
		g.into = g.turnSince(paths)
		return nil
	}
	g.turnAll()
	return nil
}

// turnAll puts the edges in the order of the files, and finds all of them by what they lead to.
func (g *Graph) turnAll() {
	if g.updated {
		g.arrange(g.paths)
		g.updated = false
	}
	g.into = g.turn(g.paths)
}

// readWhole is ReadAll for who goes over all edges, which are only those that stand once they are arranged.
func (g *Graph) readWhole(ctx context.Context) error {
	if err := g.ReadAll(ctx); err != nil {
		return err
	}
	if g.into.since != nil {
		g.turnAll()
	}
	return nil
}

func compareCode(x, y Code) int {
	return cmp.Or(cmp.Compare(x.Path, y.Path), compareSymbols(x.Symbol, y.Symbol))
}

func compareSymbols(x, y Symbol) int {
	return cmp.Or(cmp.Compare(x.Class, y.Class), cmp.Compare(x.Kind, y.Kind), cmp.Compare(x.Name, y.Name))
}
