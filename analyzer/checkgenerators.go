package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	msgYieldOutside = "yield is used outside of a function"
	msgHiddenReturn = "the returned value cannot be read: the declared return type %s has no Generator"
	msgYieldReturn  = "yield is used in a function that returns %s, not a Generator, an Iterator, a Traversable or an iterable"
	msgDelegation   = "the delegated generator expects to be sent %s, but %s is sent %s"
)

func (a *Analyzer) hiddenReturn(t types.Type, value ast.Expr) {
	if a.fn.returns.IsNil() || !a.enabled.has(HiddenGeneratorReturn) || !a.generator() || isNull(t) {
		return
	}
	if returns := a.declaredReturn(); !a.anyOf(returns, a.namesGenerator) {
		a.breach(HiddenGeneratorReturn, value.Span(), msgHiddenReturn, returns.Describe())
	}
}

func (a *Analyzer) namesGenerator(atom types.Type) bool {
	switch atom.Kind() {
	case types.KindTemplate:
		return !atom.Bound().IsNil() && a.anyOf(atom.Bound(), a.namesGenerator)
	case types.KindIntersection:
		for part := range atom.Elems() {
			if a.namesGenerator(part) {
				return true
			}
		}
		return false
	}
	return atom.Kind() == types.KindNamed && (strings.EqualFold(atom.Class(), token.TextGenerator) || a.unknownClass(atom))
}

func (a *Analyzer) yieldPlace(at ast.Span) {
	a.escapes(a.fn.exits, false)
	if !a.enabled.has(MisplacedYield) {
		return
	}
	if a.fn.subject == (subject{}) {
		a.breach(MisplacedYield, at, msgYieldOutside)
		return
	}
	if a.fn.returns.IsNil() {
		return
	}
	returns := a.declaredReturn()
	if isUnknown(returns) {
		return
	}
	fits, misses := tally(returns, a.returnsGenerator)
	if misses > 0 && (fits == 0 || a.strict&StrictMaybes != 0) {
		a.breach(MisplacedYield, at, msgYieldReturn, returns.Describe())
	}
}

func (a *Analyzer) returnsGenerator(atom types.Type) bool {
	switch atom.Kind() {
	case types.KindIterable, types.KindConditional:
		return true
	case types.KindNamed:
		return a.unknownClass(atom) || a.traversable(atom)
	case types.KindObject, types.KindObjectShape:
		return a.strict&StrictMaybes == 0
	}
	return isTemplate(atom) || atom.Kind() == types.KindIntersection || isUnknown(atom)
}

func (a *Analyzer) traversable(atom types.Type) bool {
	k, ok := a.classNamed(atom.Class())
	return ok && (k.Extends(token.TextTraversable) || a.strict&StrictMaybes == 0 && k.Decl().Flags()&symbols.Final == 0)
}
