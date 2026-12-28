package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	passedPlain   = passedNull | passedBool | passedInt | passedFloat | passedString | passedArray
	passedUnnamed = passedPlain &^ passedString
	passedNoCall  = passedUnnamed &^ passedArray
	passedNoBits  = passedNull | passedBool | passedArray
)

// refusedParam names a parameter that declares nothing, of which a body is read for whether it
// fails whenever it is given values of such kinds.
type refusedParam struct {
	name  string
	given passedKinds
}

// refusalReading is what is found while a body is read for whether it refuses a value.
type refusalReading struct {
	param  refusedParam
	exit   *scope
	failed bool
	// ends tells that a way through the body may end the program, or never end.
	ends bool
}

// refusalOf reads a body that is given a value of some kinds, and gives true where each way
// through it ends in an error for that value.
func (a *Analyzer) refusalOf(f function, body ast.Block, param refusedParam, s *scope) (valued, bool) {
	if generates(body.Node()) == generatorYes || !a.demands(body, param.name) {
		return valued{}, false
	}
	s.set(param.name, certain(a.typeOfKinds(param.given)))
	s.bind(param.name, boundByParameter)
	exit := a.fresh()
	defer a.release(exit)
	exit.exited = true
	f.exit = exit
	reading := refusalReading{param: param, exit: exit}
	a.inferred.refusal = &reading
	a.body(f, body, s)
	a.inferred.refusal = nil
	a.absorb(exit, s)
	return certain(a.arena.True()), exit.exited && reading.failed && !reading.ends
}

// demands tells whether a body asks anything of a parameter that not every value gives.
func (a *Analyzer) demands(body ast.Block, param string) bool {
	found := false
	names := func(e ast.Expr) bool {
		v, ok := ast.As[ast.Variable](e)
		return ok && ast.VariableName(a.src.Text, v) == param
	}
	codex.WalkOwnCode(body.Node(), func(n ast.Node) bool {
		if e, ok := ast.As[ast.Expr](n); ok {
			eachDemand(e, func(d demand) { found = found || names(d.of) })
		}
		if arg, ok := ast.As[ast.Arg](n); ok {
			found = found || names(arg.Value())
		}
		return !found
	})
	return found
}

// demand is what an expression asks of a value: it throws for the kinds that it refuses.
type demand struct {
	of      ast.Expr
	refuses passedKinds
	// addedTo is what an array may be added to, if that is an array as well.
	addedTo ast.Expr
	since   token.Version
}

func eachDemand(e ast.Expr, visit func(demand)) {
	switch e.Kind() {
	case ast.KindMethodCall:
		if call := ast.Narrow[ast.MethodCall](e); !call.Nullsafe() {
			visit(demand{of: call.Object(), refuses: passedPlain})
		}
	case ast.KindCall:
		visit(demand{of: ast.Narrow[ast.Call](e).Callee(), refuses: passedNoCall})
	case ast.KindStaticCall:
		visit(demand{of: ast.Narrow[ast.StaticCall](e).Class(), refuses: passedUnnamed})
	case ast.KindClassConstFetch:
		visit(demand{of: ast.Narrow[ast.ClassConstFetch](e).Class(), refuses: passedUnnamed})
	case ast.KindNew:
		visit(demand{of: ast.Narrow[ast.New](e).Class(), refuses: passedUnnamed})
	case ast.KindClone:
		visit(demand{of: ast.Narrow[ast.Clone](e).Operand(), refuses: passedPlain})
	case ast.KindThrow:
		visit(demand{of: ast.Narrow[ast.Throw](e).Operand(), refuses: passedPlain})
	case ast.KindUnary:
		switch u := ast.Narrow[ast.Unary](e); u.Op() {
		case token.Plus, token.Minus:
			visit(demand{of: u.Operand(), refuses: passedArray})
		case token.Tilde:
			visit(demand{of: u.Operand(), refuses: passedNoBits})
		}
	case ast.KindBinary:
		if b := ast.Narrow[ast.Binary](e); numericOperators[b.Op()] {
			visit(operandDemand(b.Op(), b.Left(), b.Right()))
			visit(operandDemand(b.Op(), b.Right(), b.Left()))
		}
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](e)
		if op := compoundOps[as.Op()]; numericOperators[op] {
			visit(operandDemand(op, as.Value(), as.Target()))
		}
		if p, ok := ast.As[ast.PropertyFetch](as.Target()); ok {
			visit(demand{of: p.Object(), refuses: passedPlain, since: token.PHP80})
		}
	}
}

func operandDemand(op token.Kind, of, other ast.Expr) demand {
	d := demand{of: of, refuses: passedArray}
	if op == token.Plus {
		d.addedTo = other
	}
	return d
}

// refusesIn notes that an expression throws for what the parameter was given.
func (a *Analyzer) refusesIn(e ast.Expr, s *scope) {
	if a.inferred.refusal == nil || s.exited {
		return
	}
	eachDemand(e, func(d demand) {
		kinds := a.refusable(d.of, s)
		if kinds == passedAnything || kinds&^d.refuses != 0 || a.cb.Version() < d.since {
			return
		}
		if d.addedTo.IsNil() || a.allOf(a.quietly(d.addedTo, s).typ, addsToNoArray) {
			a.refuses(s)
		}
	})
}

func addsToNoArray(atom types.Type) bool { return passedKindOf(atom)&^passedArray != 0 }

// refusable gives the kinds of the value that an expression has from the parameter, where that
// certainly still holds what it was given.
func (a *Analyzer) refusable(e ast.Expr, s *scope) passedKinds {
	r := a.inferred.refusal
	v, ok := ast.As[ast.Variable](e)
	if !ok || a.fn.exit != r.exit || a.peeking() || a.catching() || ast.VariableName(a.src.Text, v) != r.param.name {
		return passedAnything
	}
	held, ok := s.get(r.param.name)
	if !ok || held.bound != boundByParameter || held.maybe || held.doubted || held.typ.Kind() == types.KindNever {
		return passedAnything
	}
	return passedKindsOf(held.typ)
}

func (a *Analyzer) refuses(s *scope) {
	a.inferred.refusal.failed = true
	s.leaves(true)
}

// endsUnrefused notes that a body goes on into code that does not come back.
func (a *Analyzer) endsUnrefused(s *scope) {
	if r := a.inferred.refusal; r != nil && !s.exited {
		r.ends = true
	}
}

// argumentsRefused notes for each argument whether each way through the callee fails for it,
// although its parameter declares nothing.
func (a *Analyzer) argumentsRefused(d declared, args []argument, s *scope) {
	followed := d.ok && a.infersUndeclared() && !spreads(args)
	if a.inferred.refusal != nil {
		if followed {
			a.refusedWithin(d, args, s)
		}
		return
	}
	if a.rec == nil {
		return
	}
	for i, arg := range args {
		a.notePassed(arg.value, factRefused, factTaken, followed && a.failsWith(d, i, arg))
	}
}

// refusedWithin follows the parameter that a body is read for into what that calls.
func (a *Analyzer) refusedWithin(d declared, args []argument, s *scope) {
	for i, arg := range args {
		p, ok := valueParam(d, i, arg)
		if !ok {
			continue
		}
		if kinds := a.refusable(arg.value, s); kinds != passedAnything && (a.refusesNatively(d, p, kinds) || a.refusesInside(d, p, kinds)) {
			a.refuses(s)
			return
		}
	}
}

func (a *Analyzer) failsWith(d declared, i int, arg argument) bool {
	p, ok := valueParam(d, i, arg)
	if !ok || arg.doubted || arg.unset || arg.typ.IsNil() || arg.typ.Kind() == types.KindNever {
		return false
	}
	kinds := passedKindsOf(arg.typ)
	return kinds != passedAnything && a.refusesInside(d, p, kinds)
}

// valueParam gives the parameter that takes the value of an argument alone.
func valueParam(d declared, i int, arg argument) (codex.Param, bool) {
	p, ok := memberParam(d.member, i, arg.name)
	return p, ok && p.Flags()&(symbols.ByRef|symbols.Variadic) == 0
}

// refusesNatively tells whether the native type of a parameter takes no value of some kinds.
func (a *Analyzer) refusesNatively(d declared, p codex.Param, kinds passedKinds) bool {
	if !a.provesByTaking(d) || !a.declaredOnce(d) {
		return false
	}
	native := a.paramNative(d, p)
	if isUnknown(native) || a.anyOf(native, isTemplate) {
		return false
	}
	return a.check.Contains(a.kindsBesides(taking{native: native, builtin: a.cb.Builtin(d.member.File()), strict: a.strictTypes}), a.typeOfKinds(kinds))
}

// refusesInside tells whether the body of a callee fails for all values of some kinds.
func (a *Analyzer) refusesInside(d declared, p codex.Param, kinds passedKinds) bool {
	d.exact = d.kind == FunctionCall || d.exact || runsExactly(d) || d.receiver.Instance()
	if d.among || a.cb.Builtin(d.member.File()) || !isUnknown(a.arena.Import(p.Type())) || !isUnknown(a.arena.Import(p.Native())) || !a.runsReadably(d) {
		return false
	}
	body := bodyRun(d)
	body.refused = refusedParam{name: p.Name(), given: kinds}
	found := a.inferenceFor(neededInference{body: body})
	return found != nil && found.typ.Kind() == types.KindTrue
}
