package extension

import "github.com/stubbedev/phpkit/analyzer"

// Holding tells what methods of a Holder give by its items.
type Holding struct {
	On []analyzer.Callee
	In analyzer.Holder
	Of func(c analyzer.Call) analyzer.Holding
	// Running tells that the methods may run code of the items.
	Running bool
}

func (h Holding) Callees() []analyzer.Callee { return h.On }

func (h Holding) Holder() analyzer.Holder { return h.In }

func (h Holding) RunsItems() bool { return h.Running }

func (h Holding) Holds(c analyzer.Call) analyzer.Holding { return h.Of(c) }

// Passing tells which parameter of a lambda always is a Holder that has items.
type Passing struct {
	On []analyzer.Callee
	Of func(c analyzer.Call, lambda string) (param int, ok bool)
}

func (p Passing) Callees() []analyzer.Callee { return p.On }

func (p Passing) PassesItems(c analyzer.Call, lambda string) (param int, ok bool) {
	return p.Of(c, lambda)
}

// Giving names methods that give what their docblocks say.
type Giving struct {
	On []analyzer.Callee
	// New tells that nothing else refers to the object that they give, nor to its items.
	New bool
}

func (g Giving) Callees() []analyzer.Callee { return g.On }

func (g Giving) GivesNew() bool { return g.New }

// Forwarding tells where magic methods pass calls on.
type Forwarding struct {
	On []analyzer.Callee
	Of func(c analyzer.Call) (analyzer.Forwarded, bool)
}

func (f Forwarding) Callees() []analyzer.Callee { return f.On }

func (f Forwarding) Forwards(c analyzer.Call) (analyzer.Forwarded, bool) { return f.Of(c) }
