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

func Extend(cb *codex.Codebase) analyzer.Extender {
	return func() analyzer.Extensions {
		r := &resolver{cb: cb, arena: types.NewArena()}
		r.message = extension.Variadic(r.arena, extraArguments, r.arena.Named(classExpectation, types.Exact))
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
				{On: extension.Callees(classMockInterface, methodAllows), Of: expectationOr(classHigherOrder)},
				{On: extension.Callees(classMockInterface, methodExpects), Of: expectationOr(classExpectsHigher)},
				{On: extension.Callees(classLegacyMock, methodMakePartial, methodIgnoreMissing, methodDeferMissing, methodProtected, methodByDefault), Of: receiver},
			}),
			Methods: []analyzer.MethodsExtension{r},
		}
	}
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if !x.Class.Extends(classHigherOrder) {
		return analyzer.ResolvedMethod{}, false
	}
	return analyzer.ResolvedMethod{Callable: dst.Import(r.message)}, true
}

func expectationOr(higher string) func(c analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 {
			return c.Arena.Named(higher, types.Exact), true
		}
		return c.Arena.Named(classExpectation, types.Exact), true
	}
}

func receiver(c analyzer.Call) (types.Type, bool) { return c.Receiver, !c.Receiver.IsNil() }
