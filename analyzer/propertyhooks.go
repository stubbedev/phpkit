package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type hookedProperty struct {
	name  string
	owner ast.Span
	hooks ast.Nodes[ast.PropertyHook]
}

func (a *Analyzer) propertyHookBodies(k, trait codex.Class, members ast.Nodes[ast.Member]) {
	for _, m := range members.All() {
		switch m.Kind() {
		case ast.KindProperty:
			p := ast.Narrow[ast.Property](m)
			for _, item := range p.Items().All() {
				a.hookedProperty(k, trait, hookedProperty{name: ast.VariableName(a.src.Text, item.Var()), owner: p.Span(), hooks: p.Hooks()})
			}
		case ast.KindMethod:
			for _, p := range ast.Narrow[ast.Method](m).Params().All() {
				a.hookedProperty(k, trait, hookedProperty{name: ast.VariableName(a.src.Text, p.Var()), owner: p.Span(), hooks: p.Hooks()})
			}
		}
	}
}

func (a *Analyzer) hookedProperty(k, trait codex.Class, p hookedProperty) {
	if p.hooks.Len() == 0 {
		return
	}
	look, ok := k.Property(p.name)
	if !ok || look.Member().File() != a.file || look.Member().Span() != p.owner {
		return
	}
	typ := look.Type(a.arena)
	this := a.ownType(k, types.This)
	for _, h := range p.hooks.All() {
		body := h.Body()
		if body.IsNil() {
			continue
		}
		set := strings.EqualFold(h.Name().Span().Text(a.src.Text), token.TextHookSet)
		voidHook := codex.VoidThrowsGetHook
		if set {
			voidHook = codex.VoidThrowsSetHook
		}
		f := function{subject: subject{class: k.Name(), name: p.name}, voidThrows: look.Member().Body()&voidHook != 0, class: k, trait: trait, inClass: true, returns: typ}
		s := a.fresh()
		s.set(token.TextThis, this)
		if set {
			f.returns = a.arena.Void()
			s.set(a.hookParam(h, typ))
		}
		block, isBlock := ast.As[ast.Block](body)
		e := ast.Narrow[ast.Expr](body)
		switch {
		case isBlock:
			a.body(f, block, s)
		case set:
			a.inFunction(f, func() {
				a.assignable(k, a.propertyType(k, look, this), access{name: p.name, at: body.Span(), value: a.expr(e, s)})
			})
		default:
			a.inFunction(f, func() { a.returnedValue(a.expr(e, s), body.Span()) })
		}
		a.release(s)
	}
}

func (a *Analyzer) hookParam(h ast.PropertyHook, property types.Type) (string, types.Type) {
	if h.Params().Len() == 0 {
		return token.TextHookValue, property
	}
	p := h.Params().At(0)
	if declared := a.native(p.Type()); !declared.IsNil() {
		property = declared
	}
	return ast.VariableName(a.src.Text, p.Var()), property
}

func (a *Analyzer) inFunction(f function, run func()) {
	outer, statement, voided := a.fn, a.flow.statement, a.flow.voided
	a.fn = f
	defer func() { a.fn, a.flow.statement, a.flow.voided = outer, statement, voided }()
	defer a.uncovered()()
	throws := a.openThrows()
	defer a.closeThrows(throws)
	run()
	a.voidThrows(a.flow.points[throws.from:])
}
