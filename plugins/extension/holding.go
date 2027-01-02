package extension

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/token"
)

// Holding tells what methods of a Holder give by its items.
type Holding struct {
	On []analyzer.Callee
	In analyzer.Holder
	Of func(c analyzer.Call) analyzer.Holding
	// Running tells that the methods may run code of the items.
	Running bool
	// Plain tells of a call of Running methods that none runs where the items are new.
	Plain func(c analyzer.Call) bool
}

func (h Holding) Callees() []analyzer.Callee { return h.On }

func (h Holding) Holder() analyzer.Holder { return h.In }

func (h Holding) RunsItems(c analyzer.Call) analyzer.ItemCode {
	switch {
	case !h.Running:
		return analyzer.RunsNoItemCode
	case h.Plain != nil && h.Plain(c):
		return analyzer.RunsItemCodeUnlessNew
	}
	return analyzer.RunsItemCode
}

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
	// Of names the class that all items are of, where that can be known.
	Of func(c analyzer.Call) string
}

func (g Giving) Callees() []analyzer.Callee { return g.On }

func (g Giving) GivesNew() bool { return g.New }

func (g Giving) GivesItemsOf(c analyzer.Call) string {
	if g.Of == nil {
		return token.TextNone
	}
	return g.Of(c)
}

// Forwarding tells where magic methods pass calls on.
type Forwarding struct {
	On []analyzer.Callee
	Of func(c analyzer.Call) (analyzer.Forwarded, bool)
}

func (f Forwarding) Callees() []analyzer.Callee { return f.On }

func (f Forwarding) Forwards(c analyzer.Call) (analyzer.Forwarded, bool) { return f.Of(c) }
