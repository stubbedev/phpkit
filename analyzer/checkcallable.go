package analyzer

import (
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

func (a *Analyzer) nameAccepted(declared, name types.Type) (acceptance, bool) {
	certainty, ok := a.nameCertainty(name)
	if !ok {
		return acceptsNone, false
	}
	best := acceptsNone
	for d := range declared.Atoms() {
		if callableKind(d) {
			best = min(best, a.nameAcceptedBy(d, name, certainty))
		}
	}
	if others := a.filter(declared, func(d types.Type) bool { return !callableKind(d) }); others.Kind() != types.KindNever {
		best = min(best, a.atomAccepted(others, name))
	}
	return best, true
}

func (a *Analyzer) nameCertainty(name types.Type) (trinary, bool) {
	switch name.Kind() {
	case types.KindString:
		if callableString(name) {
			return trinaryYes, true
		}
		return trinaryMaybe, true
	case types.KindStringLit:
		return a.literalCallable(name.Literal()), true
	case types.KindClassString:
		return trinaryMaybe, true
	case types.KindShape:
		return a.pairCertainty(name)
	}
	return trinaryNo, false
}

func (a *Analyzer) pairCertainty(shape types.Type) (trinary, bool) {
	if shape.Unsealed() {
		return trinaryNo, false
	}
	if shape.Len() != callableArrayLen {
		return trinaryNo, true
	}
	target, method, _ := callableParts(shape)
	if target.IsNil() || method.IsNil() {
		return trinaryNo, false
	}
	yes, no := true, true
	for t := range target.Atoms() {
		for m := range method.Atoms() {
			certainty, ok := a.methodCertainty(t, m)
			if !ok {
				return trinaryNo, false
			}
			yes, no = yes && certainty == trinaryYes, no && certainty == trinaryNo
		}
	}
	switch {
	case yes:
		return trinaryYes, true
	case no:
		return trinaryNo, true
	}
	return trinaryMaybe, true
}

func (a *Analyzer) methodCertainty(target, method types.Type) (trinary, bool) {
	switch {
	case !mayNameMethod(method) || !mayNameTarget(target):
		return trinaryNo, true
	case target.Kind() == types.KindIntersection || target.Kind() == types.KindObjectShape || isTemplate(target):
		return trinaryNo, false
	case target.Kind() == types.KindClassString && target.Of().Kind() == types.KindNamed:
		target = a.arena.ClassStringLit(target.Of().Class())
	}
	kind, class, named := callTarget(target)
	if !named || method.Kind() != types.KindStringLit {
		return trinaryMaybe, true
	}
	k, ok := a.classNamed(class)
	if !ok {
		return trinaryNo, false
	}
	look, found := k.Method(method.Literal())
	switch {
	case found && kind == StaticCall && look.Member().Flags()&symbols.Static == 0:
		return trinaryNo, true
	case found:
		return trinaryYes, true
	case final(k.Decl()):
		return trinaryNo, true
	}
	return trinaryMaybe, true
}

func mayNameMethod(t types.Type) bool {
	return stringLike(t) || isUnknown(t) || isTemplate(t) || t.Kind() == types.KindNever
}

func mayNameTarget(t types.Type) bool {
	return !isScalar(t) && !isArray(t) && !isNull(t) || mayNameMethod(t)
}

func (a *Analyzer) nameAcceptedBy(callable, name types.Type, certainty trinary) acceptance {
	switch {
	case certainty == trinaryNo, callable.Form() == types.Closure:
		return acceptsNone
	case certainty == trinaryMaybe:
		return acceptsSome
	case !callable.HasSignature():
		return acceptsAll
	}
	c, ok := a.namedCallee(name)
	if !ok || c.class != (codex.Class{}) && c.look.Visibility() != symbols.Public {
		return acceptsAll
	}
	fit := a.accepts(callable, a.calleeCallable(c, types.CallableSpec{}))
	if fit == acceptsSome && a.cb.Builtin(c.member.File()) {
		return acceptsAll
	}
	return fit
}

func (a *Analyzer) maybeInvokable(object types.Type) bool {
	k, ok := a.classNamed(object.Class())
	if !ok || final(k.Decl()) {
		return false
	}
	_, invokable := k.Method(token.TextInvoke)
	return !invokable
}
