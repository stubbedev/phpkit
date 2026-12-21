package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/types"
)

func (a *Analyzer) argumentsWritten(d declared, args []argument, s *scope) {
	if !d.ok || a.cb.Builtin(d.member.File()) || keepsFluentArguments(d) {
		return
	}
	writes := writesArguments(d)
	for i, arg := range args {
		p, ok := memberParam(d.member, i, arg.name)
		if ok && p.Flags()&symbols.ByRef != 0 || a.allOf(arg.typ, cannotHoldObject) {
			continue
		}
		if !writes && (!ok || p.Doc()&codex.PureUnlessParameterPassed == 0) {
			continue
		}
		if key, ok := a.stateKey(arg.value); ok {
			s.mutateObject(key, everyPath)
		}
	}
}

func writesArguments(d declared) bool {
	m := d.member
	isConstructor := d.kind != FunctionCall && constructor(m)
	returnsVoid := m.Type().Kind() == types.KindVoid
	if !isConstructor && returnsVoid && !slices.ContainsFunc(slices.Collect(m.Params()), callablePure) {
		return true
	}
	if pure, known := declaredPurity(d, isConstructor || !returnsVoid); known {
		return !pure
	}
	return d.kind != FunctionCall && isThisType(m.Type())
}

func keepsFluentArguments(d declared) bool {
	if d.kind != MethodCall || !isThisType(d.member.Type()) {
		return false
	}
	pure, known := declaredPurity(d, true)
	return pure || !known
}

func declaredPurity(d declared, classPure bool) (pure, known bool) {
	switch doc := d.member.Doc(); {
	case doc&codex.Pure != 0:
		return true, true
	case doc&codex.Impure != 0:
		return false, true
	case d.kind == FunctionCall:
		return false, false
	}
	switch classDoc := d.look.Declaring().Doc(); {
	case classDoc&codex.AllMethodsPure != 0:
		return classPure, classPure
	case classDoc&codex.AllMethodsImpure != 0:
		return false, true
	}
	return false, false
}
