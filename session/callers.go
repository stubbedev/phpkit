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
	"github.com/stubbedev/phpkit/token"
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
	at    map[Code]int
	g     *Graph
}

// Reached gives the step of code that uses, in whatever way, what was asked for.
func (c Callers) Reached(code Code) (step int, ok bool) {
	step, ok = c.at[code]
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
	w, err := g.toward(ctx, limit, of)
	return w.steps, err
}

// To gives with what Reaching does each place that uses it. Code that no longer is there can be asked
// for as well, as the calls that are left of it are Open.
func (g *Graph) To(ctx context.Context, limit Limit, of ...Code) (Callers, error) {
	w, err := g.toward(ctx, limit, of)
	if err != nil {
		return Callers{}, err
	}
	return Callers{Steps: w.steps, at: w.at, g: g}, nil
}

func (l Limit) stops(step Caller, asked bool) bool {
	return l.Depth > 0 && step.Depth >= l.Depth || !asked && !l.ByName && step.Certainty == ByName
}

// toward is a walk over the code that leads to some other.
type toward struct {
	g     *Graph
	limit Limit
	asked int
	steps []Caller
	at    map[Code]int
	// fans has how sure the way was by which each was followed. Another way only tells more if it is surer.
	fans map[uint32]Certainty
	next []int
}

func (g *Graph) toward(ctx context.Context, limit Limit, of []Code) (toward, error) {
	w := toward{g: g, limit: limit, at: map[Code]int{}, fans: map[uint32]Certainty{}}
	if err := g.readAll(ctx); err != nil {
		return w, err
	}
	for _, code := range of {
		w.reach(g.declared(code), 0, Certain)
	}
	w.asked = len(w.steps)
	for len(w.next) > 0 {
		if ctx.Err() != nil {
			return w, ctx.Err()
		}
		i := w.next[0]
		w.next = w.next[1:]
		w.follow(i)
	}
	return w, nil
}

// reach comes to code, and has it followed when no way before was as sure.
func (w *toward) reach(code Code, depth int, certainty Certainty) {
	i, known := w.at[code]
	switch {
	case !known:
		i = len(w.steps)
		w.at[code] = i
		w.steps = append(w.steps, Caller{Code: code, Depth: depth, Certainty: certainty, Beyond: true})
	case certainty < w.steps[i].Certainty:
		w.steps[i].Certainty = certainty
	default:
		return
	}
	w.next = append(w.next, i)
}

func (w *toward) follow(i int) {
	step := w.steps[i]
	if w.limit.stops(step, i < w.asked) {
		return
	}
	w.steps[i].Beyond = false
	for _, code := range usedAs(step.Code) {
		for _, id := range w.g.directly(w.g.into, code) {
			w.use(id, step.Depth, step.Certainty)
		}
		for _, of := range w.g.among(w.g.into, code) {
			certainty := max(step.Certainty, w.g.fans.all[of.fan].members[of.at].certainty)
			if before, followed := w.fans[of.fan]; followed && before <= certainty {
				continue
			}
			w.fans[of.fan] = certainty
			for _, id := range w.g.into.fans.of(of.fan) {
				w.use(id, step.Depth, certainty)
			}
		}
	}
}

func (w *toward) use(id edgeID, depth int, certainty Certainty) {
	e := w.g.edges.at(id)
	w.reach(w.g.codes.at(e.from), depth+1, max(certainty, e.certainty))
}

// usedAs gives code and, for a member of an anonymous class, the class.
func usedAs(code Code) []Code {
	if _, _, anonymous := codex.ParseAnonymousClassName(code.Symbol.Class); anonymous {
		return []Code{code, {Symbol: Symbol{Kind: SymbolClass, Name: code.Symbol.Class}, Path: code.Path}}
	}
	return []Code{code}
}

// Arrivals gives the places that use the steps, those of the first one first and each step's by file and place. A call
// that may be of many members is given for each of them that is a step.
func (c Callers) Arrivals() iter.Seq[Arrival] {
	return func(yield func(Arrival) bool) {
		if len(c.Steps) == 0 {
			return
		}
		found := arrivals{g: &c.g.graphEdges, in: c.g.into}
		for to, step := range c.Steps {
			if step.Beyond {
				continue
			}
			found.uses = found.uses[:0]
			for _, code := range usedAs(step.Code) {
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

func (c Callers) arrival(one inward, to int) Arrival {
	use := Arrival{Path: one.path, Span: one.at, From: Outside, To: to, Node: one.node, Certainty: one.certainty, By: one.by, Kind: one.kind, On: one.on}
	if one.from != (Code{}) {
		use.From = c.at[one.from]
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
	// makes are the steps in anonymous classes, by the class, whose uses are theirs as well.
	makes map[Code][]int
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
		n := nearest{Callers: c, makes: map[Code][]int{}, fans: map[uint32][]target{}, found: map[nearUse]int{}}
		for i, step := range c.Steps {
			if step.Beyond {
				continue
			}
			for _, code := range usedAs(step.Code) {
				if code != step.Code {
					n.makes[code] = append(n.makes[code], i)
				}
				itself := c.g.itself(c.g.into, code)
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

// stepsOf gives the steps that a use of some code is of.
func (n *nearest) stepsOf(code Code) iter.Seq[int] {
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
		if !yield(n.arrival(n.g.edgeOf(&use.arrived), use.step), use.more) {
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
	for id := range n.g.from(code) {
		switch e := n.g.edges.at(id); e.end {
		case endFan:
			fanned = append(fanned, id)
		case endCode:
			for step := range n.stepsOf(n.g.codes.at(e.to)) {
				at := nearUse{e.place(), step}
				if before, twice := n.found[at]; !twice || e.certainty < n.uses[before].certainty {
					n.found[at] = len(n.uses)
				}
				n.uses = append(n.uses, nearArrival{edge: id, node: e.node, certainty: e.certainty, kind: e.kind, step: step})
			}
		}
	}
	slices.SortStableFunc(fanned, func(x, y edgeID) int { return n.g.edges.at(x).place().compare(n.g.edges.at(y).place()) })
	for len(fanned) > 0 {
		at := n.g.edges.at(fanned[0]).place()
		same := 1
		for same < len(fanned) && n.g.edges.at(fanned[same]).place() == at {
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
			n.uses[before].arrived = n.g.merged(n.uses[before].arrived, use.arrived)
			n.uses[before].more = use.more
		}
	}
}

// among gives the arrivals at the nearest steps that some edges of fans from one place may lead to, and the others.
func (n *nearest) among(edges []edgeID, most int) (named []nearArrival, others []target) {
	if len(edges) == 1 {
		targets := n.targets(n.g.edges.at(edges[0]).to)
		first := min(most, len(targets))
		for _, to := range targets[:first] {
			named = append(named, nearArrival{arrived: n.g.ofFan(edges[0], to.of), step: to.step})
		}
		return named, targets[first:]
	}
	at := map[int]int{}
	for _, id := range edges {
		for _, to := range n.targets(n.g.edges.at(id).to) {
			use := n.g.ofFan(id, to.of)
			if before, twice := at[to.step]; twice {
				named[before].arrived = n.g.merged(named[before].arrived, use)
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
		if n.g.edges.at(use.edge).place() != at {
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
	members := n.g.fans.all[number].members
	for i := range members {
		for step := range n.stepsOf(n.g.codes.at(members[i].code)) {
			targets = append(targets, target{step, &members[i]})
		}
	}
	slices.SortFunc(targets, func(x, y target) int { return cmp.Compare(x.step, y.step) })
	n.fans[number] = targets
	return targets
}

// Open gives the places that may use the steps, in the order of these.
func (c Callers) Open() iter.Seq[Unresolved] {
	return func(yield func(Unresolved) bool) {
		for to, step := range c.Steps {
			if step.Beyond {
				continue
			}
			for _, at := range c.g.mayUse(step.Symbol) {
				use := c.g.inward(c.g.into.open[at])
				if !yield(Unresolved{Path: use.from.Path, Span: use.at, From: use.from, To: to, Node: use.node, Use: use.open}) {
					return
				}
			}
		}
	}
}

// mayUse gives the places among the uses of what is not all known of those that may be of a symbol.
func (g *Graph) mayUse(of Symbol) (open []uint32) {
	for _, uses := range g.into.unnamed {
		if g.mayBe(uses.use, of) {
			open = append(open, uses.in...)
		}
	}
	for _, name := range namesFor(of) {
		open = append(open, g.namedUses(name, of)...)
	}
	slices.Sort(open)
	return open
}

func (g *Graph) namedUses(name string, of Symbol) (open []uint32) {
	for _, at := range g.into.named[name] {
		if g.mayBe(g.uses.all[g.edges.at(g.into.open[at]).to], of) {
			open = append(open, at)
		}
	}
	return open
}

func (g *Graph) mayBe(use analyzer.Use, of Symbol) bool {
	return mayLeadTo(use, of) && g.mayHold(use, of)
}

// declared gives code as the project declares it, with its file, or as it is where nothing does.
func (g *Graph) declared(code Code) Code {
	if code.Symbol == (Symbol{}) {
		return code
	}
	g.s.Read(func(in Declarations) {
		if code.Symbol.Class != token.TextNone {
			if k, ok := in.Class(code.Symbol.Class); ok {
				if look, ok := declares(k, code.Symbol); ok {
					code = codeOfMember(look.Declaring(), look.Member())
				}
			}
			return
		}
		switch code.Symbol.Kind {
		case SymbolClass:
			if k, ok := in.Class(code.Symbol.Name); ok {
				code = Code{Symbol: Symbol{Kind: SymbolClass, Name: k.Name()}, Path: k.Decl().File().Path()}
			}
		case SymbolFunction:
			if fn, ok := in.Function(code.Symbol.Name); ok {
				code = codeOfMember(codex.ClassLike{}, fn)
			}
		case SymbolConstant:
			if constant, ok := in.Constant(code.Symbol.Name); ok {
				code = Code{Symbol: Symbol{Kind: SymbolConstant, Name: constant.Name()}, Path: constant.File().Path()}
			}
		}
	})
	return code
}

// readAll turns the edges of all files around.
func (g *Graph) readAll(ctx context.Context) error {
	if g.into != nil {
		return ctx.Err()
	}
	paths := slices.Clone(g.s.Files())
	if err := g.readFiles(ctx, slices.Clone(paths)); err != nil {
		return err
	}
	if g.updated {
		g.arrange(paths)
	}
	g.read = g.edges.count
	others, err := g.readOthers()
	if err != nil {
		return err
	}
	for _, path := range others {
		if !slices.Contains(paths, path) {
			paths = append(paths, path)
		}
	}
	g.gather(paths)
	g.join()
	g.into = g.turn(paths)
	return nil
}

func compareCode(x, y Code) int {
	return cmp.Or(cmp.Compare(x.Path, y.Path), compareSymbols(x.Symbol, y.Symbol))
}

func compareSymbols(x, y Symbol) int {
	return cmp.Or(cmp.Compare(x.Class, y.Class), cmp.Compare(x.Kind, y.Kind), cmp.Compare(x.Name, y.Name))
}
