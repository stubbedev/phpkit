package session

import (
	"cmp"
	"context"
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

// Callers is what reaches some code: the Steps from the nearest on, with each place that uses one
// of them, and the places that may.
type Callers struct {
	Steps    []Caller
	Arrivals []Arrival
	Open     []Unresolved
	at       map[Code]int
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

// To is From the other way around: it gives all that uses some code, and what uses that, as far as
// the limit lets it. A method is used by a call of one that it overrides too, which may run it, and
// an anonymous class by the code that makes it. Code that no longer is there can be asked for as
// well, as the calls that are left of it are Open. The first question reads the whole project. The
// error is that of ctx, which ends the search; the graph can be asked again.
func (g *Graph) To(ctx context.Context, limit Limit, of ...Code) (Callers, error) {
	if err := g.readAll(ctx); err != nil {
		return Callers{}, err
	}
	c := Callers{at: map[Code]int{}}
	for _, code := range of {
		c.reach(g.declared(code), 0, Certain)
	}
	asked := len(c.Steps)
	followed := map[int]struct{}{}
	for next := make([]int, 0, asked); ; {
		next = next[:0]
		for i, step := range c.Steps {
			if _, done := followed[i]; !done && !limit.stops(step, i < asked) {
				next = append(next, i)
			}
		}
		if len(next) == 0 {
			break
		}
		for _, i := range next {
			followed[i] = struct{}{}
			c.follow(g, i)
		}
	}
	for i := range c.Steps {
		_, done := followed[i]
		c.Steps[i].Beyond = !done
	}
	c.settle()
	slices.SortStableFunc(c.Arrivals, func(x, y Arrival) int {
		return cmp.Or(cmp.Compare(x.To, y.To), cmp.Compare(x.Path, y.Path), cmp.Compare(x.Span.Start, y.Span.Start), cmp.Compare(x.Certainty, y.Certainty))
	})
	return c, nil
}

func (l Limit) stops(step Caller, asked bool) bool {
	return l.Depth > 0 && step.Depth >= l.Depth || !asked && !l.ByName && step.Certainty == ByName
}

// reach gives the step of code. A surer way than the ones before makes the step as sure.
func (c *Callers) reach(code Code, depth int, certainty Certainty) int {
	if i, known := c.at[code]; known {
		c.Steps[i].Certainty = min(c.Steps[i].Certainty, certainty)
		return i
	}
	c.at[code] = len(c.Steps)
	c.Steps = append(c.Steps, Caller{Code: code, Depth: depth, Certainty: certainty})
	return len(c.Steps) - 1
}

// settle makes the steps as sure as those that they lead to turned out to be.
func (c *Callers) settle() {
	for surer := true; surer; {
		surer = false
		for _, a := range c.Arrivals {
			if a.From == Outside {
				continue
			}
			if certainty := max(c.Steps[a.To].Certainty, a.Certainty); certainty < c.Steps[a.From].Certainty {
				c.Steps[a.From].Certainty, surer = certainty, true
			}
		}
	}
}

func (c *Callers) follow(g *Graph, to int) {
	step := c.Steps[to]
	uses := g.usesOf(g.into, step.Code)
	if _, _, anonymous := codex.ParseAnonymousClassName(step.Symbol.Class); anonymous {
		uses = append(uses, g.usesOf(g.into, Code{Symbol: Symbol{Kind: SymbolClass, Name: step.Symbol.Class}, Path: step.Path})...)
	}
	for _, use := range uses {
		from := Outside
		if use.from != (Code{}) {
			from = c.reach(use.from, step.Depth+1, max(step.Certainty, use.certainty))
		}
		c.Arrivals = append(c.Arrivals, Arrival{Path: use.path, Span: use.at, From: from, To: to, Node: use.node, Certainty: use.certainty, By: use.by, Kind: use.kind, On: use.on})
	}
	for _, at := range g.mayUse(step.Symbol) {
		use := g.inward(g.into.open[at])
		c.Open = append(c.Open, Unresolved{Path: use.from.Path, Span: use.at, From: use.from, To: to, Node: use.node, Use: use.open})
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
		if g.mayBe(g.uses.all[g.edges[g.into.open[at]].to], of) {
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
	others, err := g.readOthers()
	if err != nil {
		return err
	}
	for _, path := range others {
		if !slices.Contains(paths, path) {
			paths = append(paths, path)
		}
	}
	g.join()
	g.into = g.turn(paths, g.itself)
	return nil
}

func compareCode(x, y Code) int {
	return cmp.Or(cmp.Compare(x.Path, y.Path), compareSymbols(x.Symbol, y.Symbol))
}

func compareSymbols(x, y Symbol) int {
	return cmp.Or(cmp.Compare(x.Class, y.Class), cmp.Compare(x.Kind, y.Kind), cmp.Compare(x.Name, y.Name))
}
