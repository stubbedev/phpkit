package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/types"
)

// overfedCallback reports a builtin that is passed to another as a callback
// and called with more arguments than it takes: PHP throws for builtins, while
// functions written in PHP ignore the rest.
func (a *Analyzer) overfedCallback(c callee, passed Issue) {
	if !a.reports(codes(TooManyArguments)) || !a.builtin(c) {
		return
	}
	for atom := range passed.types[1].Atoms() {
		if n, ok := a.sentArity(passed.types[0], atom, passed.Span); ok && n.given > n.allowed {
			a.checkArity(n)
		}
	}
}

func (a *Analyzer) sentArity(wanted, callback types.Type, at ast.Span) (arity, bool) {
	called, ok := a.knownCallee(callback)
	if !ok || !a.cb.Builtin(called.member.File()) {
		return arity{}, false
	}
	given := 0
	for want := range wanted.Atoms() {
		given = max(given, sentTo(want))
	}
	origin := called.origin()
	return arityOf(callee{subject: subject{class: origin.Class, name: origin.Function}, params: a.calleeParams(called)}, given, at), true
}

func (a *Analyzer) fitsCallback(wanted, callback types.Type) bool {
	if n, ok := a.sentArity(wanted, callback, ast.Span{}); ok && n.given > n.allowed {
		return false
	}
	if a.check.Contains(wanted, callback) {
		return true
	}
	called, ok := a.invokedCallee(callback)
	return ok && a.check.Contains(wanted, a.calleeCallable(called, types.CallableSpec{}))
}

func sentTo(callback types.Type) int {
	if callback.Kind() != types.KindCallable || !callback.HasSignature() {
		return 0
	}
	n := 0
	for i := range callback.Len() {
		if p := callback.At(i); !p.Optional() && !p.Variadic() {
			n++
		}
	}
	return n
}
