package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

func (a *Analyzer) argumentsWritten(d declared, args []argument, s *scope) {
	a.inferred.unreached = unreached(s)
	if d.ok && d.kind == FunctionCall && walksProperties(d.member) && len(args) > iteratedArg {
		a.inferredSwept(args[iteratedArg].typ, args[iteratedArg].span, s)
	}
	a.argumentsTyped(d, args, s)
	a.valuesRefused(d, args, s)
	a.nullBytesRefused(d, args, s)
	a.callbacksCalled(d, args, s)
	a.codeRan(d, args, s)
	a.valuesHanded(d, args, s)
	a.resourcesClosed(d, args, s)
	a.referencesLent(d, args, s)
	a.referencesKept(d, args, s)
	if !d.ok || keepsFluentArguments(d) {
		return
	}
	writes := a.writesArguments(d)
	for i, arg := range args {
		p, ok := memberParam(d.member, i, arg.name)
		if ok && p.Flags()&symbols.ByRef != 0 || a.allOf(arg.typ, cannotHoldObject) {
			continue
		}
		mayWrite := writes || ok && passedWritten(p)
		if !mayWrite && (!ok || !a.trustsDeclaredWrites()) {
			continue
		}
		if key, held := a.stateKey(arg.value); held {
			a.objectPassed(key, passedObject{to: d, param: p}, mayWrite, s)
		}
	}
}

func (a *Analyzer) valuesRefused(d declared, args []argument, s *scope) {
	if !d.ok || !a.infersFromValidParts() || a.cb.Builtin(d.member.File()) || !runsDeclared(d) {
		return
	}
	for i, arg := range args {
		if !isUnknown(arg.typ) && (!arg.typ.IsUnion() || !a.anyOf(arg.typ, isNull)) {
			continue
		}
		p, held := a.variablePassed(d, i, arg, s)
		if held < 0 || s.vars.at(held).typ != arg.typ || p.Flags()&symbols.ByRef != 0 || a.writesLater(args[i+1:], s.vars.at(held).name) {
			continue
		}
		native := a.arena.Import(p.Native())
		a.mayThrow(s)
		switch {
		case isUnknown(arg.typ):
			if taken, proven := a.provenByTaking(native); proven {
				a.refine(arg.value, s, refinement{to: taken})
				s.vars.edit(held).by = narrowedByOther
			}
		case !a.anyOf(native, isNull):
			a.refine(arg.value, s, refinement{removed: a.arena.Null()})
		}
	}
}

func (a *Analyzer) provenByTaking(native types.Type) (taken types.Type, proven bool) {
	switch {
	case !a.strictTypes:
		return native, !a.anyOf(native, coercesScalars)
	case a.anyOf(native, isFloat):
		return a.arena.Union(native, a.arena.Int()), true
	}
	return native, true
}

func coercesScalars(native types.Type) bool {
	return isNumber(native) || isString(native) || native.Kind() == types.KindBool
}

// writesLater tells whether an argument evaluated after the variable may write it.
func (a *Analyzer) writesLater(args []argument, name string) bool {
	return slices.ContainsFunc(args, func(arg argument) bool {
		if isRead(arg.value) {
			return false
		}
		var b laterWrites
		a.gatherWrites(arg.value.Node(), &b)
		return b.open || slices.Contains(b.written, name) || slices.Contains(b.passed, name)
	})
}

func isRead(e ast.Expr) bool { return e.Kind() == ast.KindVariable || e.Kind() == ast.KindLiteral }

func runsDeclared(d declared) bool {
	named := d.kind == StaticCall || constructor(d.member)
	return d.kind == FunctionCall || !d.among && (named && d.receiver.Late() == types.Exact || runsExactly(d))
}

func (a *Analyzer) variablePassed(d declared, i int, arg argument, s *scope) (p codex.Param, held int) {
	v, isVariable := ast.As[ast.Variable](arg.value)
	p, ok := memberParam(d.member, i, arg.name)
	if !isVariable || !ok || arg.unpack || isUnknown(p.Native()) {
		return p, -1
	}
	return p, s.find(ast.VariableName(a.src.Text, v))
}

func (a *Analyzer) objectPassed(key string, passed passedObject, mayWrite bool, s *scope) {
	own := paramWritten{unknown: true}
	if passed.param != (codex.Param{}) && a.trustsDeclaredWrites() {
		own = a.passedWrites(passed)
	}
	if own.unknown {
		if mayWrite {
			a.stateWritten(key, s)
		}
		return
	}
	own.writtenTo(key, len(own.properties)+len(own.computed) > 0, s)
	if len(own.computed) > 0 {
		s.writeObject(key, own.computes, certain(a.arena.Mixed(types.MixedNonNull)))
	}
	if mayWrite && key == token.TextThis && a.fn.inClass {
		a.forgetStaticState(a.fn.class, s)
	}
}

func (a *Analyzer) callbacksCalled(d declared, args []argument, s *scope) {
	if !d.ok {
		return
	}
	for i, arg := range args {
		callable := a.anyOf(arg.typ, isCallable)
		if !callable && !namesMethod(arg.value) {
			continue
		}
		p, ok := memberParam(d.member, i, arg.name)
		if !ok || !a.callsAtOnce(d, p) {
			continue
		}
		if callable {
			a.outsideCalled(arg.typ, s)
		}
		a.callableWritten(arg.value, arg.typ, s)
	}
}

func (a *Analyzer) callsAtOnce(d declared, p codex.Param) bool {
	if p.Doc()&codex.LaterInvoked != 0 {
		return false
	}
	return p.Doc()&codex.ImmediatelyInvoked != 0 || d.kind == FunctionCall && a.anyOf(a.arena.Import(p.Type()), isCallable)
}

// callsBackAtOnce names the builtins, besides those of builtinClosureParams, that are done with
// a callable when they return. One that is missing here only leaves a type wider.
var callsBackAtOnce = map[string]bool{
	functionArrayReduce: true, functionUsort: true, functionUasort: true, functionUksort: true,
	functionPregReplaceCallback: true, functionIteratorApply: true,
	functionCallUserFunc: true, functionCallUserFuncArray: true,
	functionForwardStaticCall: true, functionForwardStaticCallArray: true,
}

// neverKeeps tells whether a callee is known to run a callable only while it is called.
// Any other may keep it, also where callsAtOnce takes it to be run at once.
func (a *Analyzer) neverKeeps(d declared, i int, name string) bool {
	p, ok := memberParam(d.member, i, name)
	switch {
	case !ok:
		return false
	case p.Doc()&codex.ImmediatelyInvoked != 0, p.Doc()&codex.OnlyCalled != 0 && (d.kind == FunctionCall || runsExactly(d)):
		return true
	}
	called := a.hooks.lowered(d.name)
	_, iterates := builtinClosureParams[string(called)]
	return d.kind == FunctionCall && a.cb.Builtin(d.member.File()) && (iterates || callsBackAtOnce[string(called)])
}

func (a *Analyzer) writesArguments(d declared) bool {
	m := d.member
	isConstructor := d.kind != FunctionCall && constructor(m)
	returnsVoid := m.Type().Kind() == types.KindVoid
	if !isConstructor && returnsVoid && !anyParam(m, callablePure) {
		return !a.cb.Builtin(m.File()) || !listsWrites(m)
	}
	if pure, known := declaredPurity(d.member.Doc(), d.owner(), isConstructor || !returnsVoid); known {
		return !pure
	}
	return d.kind != FunctionCall && isThisType(m.Type())
}

func listsWrites(m codex.Member) bool {
	return m.Doc()&codex.MutationFree != 0 || anyParam(m, passedWritten)
}

func anyParam(m codex.Member, is func(codex.Param) bool) bool {
	for p := range m.Params() {
		if is(p) {
			return true
		}
	}
	return false
}

func passedWritten(p codex.Param) bool { return p.Doc()&codex.PureUnlessParameterPassed != 0 }

func keepsFluentArguments(d declared) bool {
	if d.kind != MethodCall || !isThisType(d.member.Type()) {
		return false
	}
	pure, known := declaredPurity(d.member.Doc(), d.owner(), true)
	return pure || !known
}

func (d declared) owner() codex.DocFlags {
	if d.kind == FunctionCall {
		return 0
	}
	return d.look.Declaring().Doc()
}

func declaredPurity(doc, owner codex.DocFlags, classPure bool) (pure, known bool) {
	switch {
	case doc&codex.Pure != 0:
		return true, true
	case doc&codex.Impure != 0:
		return false, true
	case owner&codex.AllMethodsPure != 0:
		return classPure, classPure
	case owner&codex.AllMethodsImpure != 0:
		return false, true
	}
	return false, false
}
