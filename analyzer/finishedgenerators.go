package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	functionIteratorCount = "iterator_count"
	functionIteratorApply = "iterator_apply"
	methodSend            = "send"
	methodThrow           = "throw"
)

var traversingFunctions = map[string]bool{functionIteratorToArray: true, functionIteratorCount: true, functionIteratorApply: true}

// rewound checks that a generator is still at its first yield where PHP rewinds it.
func (a *Analyzer) rewound(e ast.Expr, t types.Type, s *scope) {
	if a.generatorHandled(e, t, rewinds, s) {
		a.noteThrow(a.arena.Named(token.TextException, types.Exact), thrownTagged, e.Span())
	}
}

// traversedOn follows a yield from, which goes on with a generator that has been
// advanced but refuses one that has finished.
func (a *Analyzer) traversedOn(e ast.Expr, t types.Type, s *scope) {
	if a.generatorHandled(e, t, delegates|advances|finishes, s) {
		a.provenCaught(a.arena.Named(token.TextError, types.Exact), e.Span())
	}
}

// generatorHandled follows what is done with a generator, and tells whether it
// may be past where that can be done.
func (a *Analyzer) generatorHandled(e ast.Expr, t types.Type, does handling, s *scope) (past bool) {
	if !a.followsValues() || a.peeking() {
		return false
	}
	key, ok := a.valueHolder(e)
	if !ok {
		return false
	}
	can, depth := a.handleable(t)
	if depth > 0 || can&does == 0 {
		return false
	}
	past = s.met(key)&does != 0
	a.handleValue(key, does.of(can), s)
	return past
}

func (a *Analyzer) finished(e ast.Expr, t types.Type, s *scope) {
	a.generatorHandled(e, t, advances|finishes, s)
}

// traversedWhole follows a traversal that reads every item.
func (a *Analyzer) traversedWhole(e ast.Expr, t types.Type, s *scope) {
	a.rewound(e, t, s)
	a.finished(e, t, s)
}

func (a *Analyzer) generatorCalled(object ast.Expr, t types.Type, method string, s *scope) {
	switch {
	case strings.EqualFold(method, methodRewind):
		a.rewound(object, t, s)
	case strings.EqualFold(method, methodNext), strings.EqualFold(method, methodSend), strings.EqualFold(method, methodThrow):
		a.generatorHandled(object, t, advances, s)
	}
}
