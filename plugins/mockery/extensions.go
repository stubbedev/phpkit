package mockery

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

const (
	methodMock          = "mock"
	methodSpy           = "spy"
	methodNamedMock     = "namedMock"
	methodPartialMock   = "partialMock"
	methodShouldReceive = "shouldReceive"
	methodShouldNot     = "shouldNotReceive"
	methodAllows        = "allows"
	methodExpects       = "expects"
	methodMakePartial   = "makePartial"
	methodIgnoreMissing = "shouldIgnoreMissing"
	methodDeferMissing  = "shouldDeferMissing"
	methodProtected     = "shouldAllowMockingProtectedMethods"
	methodByDefault     = "byDefault"
	extraArguments      = "args"
)

type resolver struct {
	cb      *codex.Codebase
	arena   *types.Arena
	message types.Type
	parts   []types.Type
}

func Extend(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) analyzer.Extensions {
		r := &resolver{cb: cb, arena: types.NewArena()}
		r.message = extension.Variadic(r.arena, extraArguments, r.arena.Named(classComposite, types.Exact))
		return analyzer.Extensions{
			ReturnTypes: extension.ReturnTypes([]extension.Return{
				{On: []analyzer.Callee{
					{Class: classMockery, Name: methodMock},
					{Class: classMockery, Name: methodSpy},
					{Name: methodMock},
					{Name: methodSpy},
					{Class: classContainerConcern, Name: methodMock},
					{Class: classContainerConcern, Name: methodPartialMock},
					{Class: classContainerConcern, Name: methodSpy},
				}, Of: r.mock},
				{On: []analyzer.Callee{{Class: classMockery, Name: methodNamedMock}, {Name: methodNamedMock}}, Of: r.namedMock},
				{On: extension.Callees(classLegacyMock, methodShouldReceive, methodShouldNot), Of: expectationOr(classHigherOrder)},
				{On: extension.Callees(classMockInterface, methodAllows), Of: allowed},
				{On: extension.Callees(classMockInterface, methodExpects), Of: expectationOr(classExpectsHigher)},
				{On: extension.Callees(classLegacyMock, methodMakePartial, methodIgnoreMissing, methodDeferMissing, methodProtected, methodByDefault), Of: receiver},
			}),
			Methods: []analyzer.MethodsExtension{r},
		}
	}
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if x.Class.Extends(classComposite) {
		return r.composed(dst, x)
	}
	if !x.Class.Extends(classHigherOrder) {
		return analyzer.ResolvedMethod{}, false
	}
	return analyzer.ResolvedMethod{Callable: dst.Import(r.message)}, true
}

// composed is a method that a composite runs on each of its expectations, to
// give itself.
func (r *resolver) composed(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	expectation, ok := r.cb.Class(classExpectation)
	if !ok {
		return analyzer.ResolvedMethod{}, false
	}
	look, ok := expectation.Method(x.Name)
	if !ok {
		return analyzer.ResolvedMethod{}, false
	}
	return extension.Forwarded(expectation, look, extension.Callable(dst, look, x.Receiver)), true
}

func expectationOr(higher string) func(c analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 {
			return c.Arena.Named(higher, types.Exact), true
		}
		return c.Arena.Named(classComposite, types.Exact), true
	}
}

// allowed is what allows() gives: a string names the method to expect, and an
// array of results makes the mock itself come back.
func allowed(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return c.Arena.Named(classHigherOrder, types.Exact), true
	}
	given := make([]types.Type, 0, c.Args[0].NumAtoms())
	for atom := range c.Args[0].Atoms() {
		switch atom.Kind() {
		case types.KindString, types.KindStringLit, types.KindClassStringLit, types.KindClassString:
			given = append(given, c.Arena.Named(classComposite, types.Exact))
		case types.KindArray, types.KindList, types.KindShape:
			given = append(given, c.Receiver)
			if !atom.NonEmpty() {
				given = append(given, c.Arena.Named(classHigherOrder, types.Exact))
			}
		default:
			return types.Type{}, false
		}
	}
	return c.Arena.Union(given...), true
}

func receiver(c analyzer.Call) (types.Type, bool) { return c.Receiver, !c.Receiver.IsNil() }
