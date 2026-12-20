package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type asserting struct {
	declared declared
	asserts  bool
	guarded  bool
	specs    noted
}

type noted [2]uint32

func (n noted) empty() bool { return n[0] == n[1] }

func note[E Targeted](h *hooks, t *targets[E], list *[]E, d declared) noted {
	from := uint32(len(*list))
	if t.hooked(d.kind) {
		*list = t.appendCalled(*list, d.kind, d.class, h.lowered(d.name))
	}
	return noted{from, uint32(len(*list))}
}

func (a *Analyzer) noteCall(e ast.Expr, d declared) {
	if !d.ok {
		return
	}
	a.unusedResult(e, d)
	a.throwsOf(e.Span(), d.member)
	h := &a.hooks
	asserts := d.member.NumAssertions() > 0
	specs, guards := note(h, &h.specifiers, &h.noted, d), note(h, &h.guards, &h.guarding, d)
	h.guarding = h.guarding[:guards[0]]
	if !asserts && specs.empty() && guards.empty() {
		return
	}
	a.asserting[e.ID()] = asserting{declared: d, asserts: asserts, guarded: !guards.empty(), specs: specs}
}

type callSite struct {
	args   ast.ArgList
	object ast.Expr
}

func callSiteOf(e ast.Expr) callSite {
	switch e.Kind() {
	case ast.KindCall:
		return callSite{args: ast.Narrow[ast.Call](e).Args()}
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](e)
		return callSite{args: m.Args(), object: m.Object()}
	case ast.KindStaticCall:
		return callSite{args: ast.Narrow[ast.StaticCall](e).Args()}
	}
	return callSite{}
}

func (a *Analyzer) applyAssertions(e ast.Expr, s *scope, want codex.AssertKind) {
	call, ok := a.asserting[e.ID()]
	if !ok {
		return
	}
	site := callSiteOf(e)
	probe := a.clone(s)
	a.quiet++
	mark := len(a.typeBuf)
	for _, arg := range site.args.Args().All() {
		a.typeBuf = append(a.typeBuf, a.expr(arg.Value(), probe))
	}
	var receiver types.Type
	if !site.object.IsNil() {
		receiver = a.expr(site.object, probe)
	}
	a.quiet--
	a.release(probe)
	argTypes := a.typeBuf[mark:len(a.typeBuf):len(a.typeBuf)]
	if call.asserts {
		a.assertions(call, site, argTypes, s, want)
	}
	if !call.specs.empty() || call.guarded {
		a.specify(call, site, argTypes, receiver, s, want)
	}
	a.typeBuf = a.typeBuf[:mark]
}

func (a *Analyzer) assertions(call asserting, site callSite, argTypes []types.Type, s *scope, want codex.AssertKind) {
	mark := len(a.flow.asserted)
	for _, target := range a.asserted(call, site, argTypes, want) {
		if target.negated {
			a.refine(target.arg, s, refinement{removed: target.typ})
		} else {
			a.refine(target.arg, s, refinement{to: target.typ})
		}
	}
	a.flow.asserted = a.flow.asserted[:mark]
}

type assertedArg struct {
	arg      ast.Expr
	index    int
	typ      types.Type
	kind     codex.AssertKind
	negated  bool
	equality bool
}

func (a *Analyzer) asserted(call asserting, site callSite, argTypes []types.Type, want codex.AssertKind) []assertedArg {
	mark := len(a.flow.asserted)
	params := a.declaredParams(call.declared)
	var binds []bound
	c := callee{params: params}
	for i, arg := range site.args.Args().All() {
		name := token.TextNone
		if !arg.Name().IsNil() {
			name = arg.Name().Span().Text(a.src.Text)
		}
		if p, ok := c.paramFor(i, name); ok && i < len(argTypes) {
			a.infer(p.typ, argTypes[i], &binds)
		}
	}
	for n := range call.declared.member.NumAssertions() {
		assertion := call.declared.member.Assertion(n)
		negated, applies := assertion.Negated(), assertion.Kind() == want
		if !applies && !assertion.Equality() && opposite(assertion.Kind(), want) {
			negated, applies = !negated, true
		}
		if !applies {
			continue
		}
		for i, p := range params {
			if p.name != assertion.Target() || i >= site.args.Args().Len() {
				continue
			}
			asserted := a.expand(a.bind(assertion.Type(), binds, callee{}))
			a.flow.asserted = append(a.flow.asserted, assertedArg{arg: assigned(site.args.Args().At(i).Value()), index: i, typ: asserted, kind: assertion.Kind(), negated: negated, equality: assertion.Equality()})
		}
	}
	return a.flow.asserted[mark:len(a.flow.asserted):len(a.flow.asserted)]
}

func opposite(x, y codex.AssertKind) bool {
	return x == codex.AssertsIfTrue && y == codex.AssertsIfFalse || x == codex.AssertsIfFalse && y == codex.AssertsIfTrue
}

func (a *Analyzer) specify(call asserting, site callSite, argTypes []types.Type, receiver types.Type, s *scope, want codex.AssertKind) {
	d := call.declared
	mark := len(a.argBuf)
	for i, arg := range site.args.Args().All() {
		at := argument{typ: argTypes[i], unpack: arg.Unpack(), span: arg.Span()}
		if !arg.Name().IsNil() {
			at.name = arg.Name().Span().Text(a.src.Text)
		}
		a.argBuf = append(a.argBuf, at)
	}
	args := a.argBuf[mark:len(a.argBuf):len(a.argBuf)]
	defer a.dropArguments(args)
	defer a.leaveCall(a.enterCall(s))
	c := a.hookCall(Call{Kind: d.kind, Callee: d.callee(), Receiver: receiver}, args, d.at)
	defer a.dropCall(c)
	apply := func(e TypeSpecifyingExtension) {
		for _, n := range e.Specify(c, want) {
			target := site.object
			if n.Arg != Receiver {
				if n.Arg < 0 || n.Arg >= site.args.Args().Len() {
					continue
				}
				target = assigned(site.args.Args().At(n.Arg).Value())
			}
			if target.IsNil() {
				continue
			}
			if n.Negated {
				a.refine(target, s, refinement{removed: n.Type})
			} else {
				a.refine(target, s, refinement{to: n.Type})
			}
		}
	}
	for _, e := range a.hooks.noted[call.specs[0]:call.specs[1]] {
		apply(e)
	}
	if !call.guarded {
		return
	}
	h := &a.hooks
	guards := note(h, &h.guards, &h.guarding, d)
	defer func() { h.guarding = h.guarding[:guards[0]] }()
	var buf [foldBuffer]byte
	for _, e := range h.guarding[guards[0]:guards[1]] {
		for _, g := range e.Guards(c, want) {
			s.narrowPath(string(appendGuardKey(buf[:0], g)), types.Type{})
		}
	}
}
