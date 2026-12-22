package analyzer

import (
	"slices"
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
	if trait == (codex.Class{}) {
		a.getHookReads(k, p)
	}
	typ := a.memberType(look)
	this := a.ownType(k, types.This)
	for _, h := range p.hooks.All() {
		body := h.Body()
		if body.IsNil() {
			continue
		}
		set := codex.IsHook(h, token.TextHookSet, a.src.Text)
		voidHook := codex.VoidThrowsGetHook
		if set {
			voidHook = codex.VoidThrowsSetHook
		}
		f := function{subject: subject{class: k.Name(), name: p.name}, hooked: p.name, voidThrows: look.Member().Body()&voidHook != 0, class: k, trait: trait, inClass: true, returns: typ, head: bodyHead{params: h.Params(), returnsRef: h.ByRef()}}
		s := a.fresh()
		s.set(token.TextThis, certain(this))
		if set {
			f.returns = a.arena.Void()
			s.set(a.hookValue(h), a.setHookValue(k, look, this, typ))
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

func (a *Analyzer) parentHook(c ast.StaticCall, s *scope) (types.Type, bool) {
	fetch, ok := ast.As[ast.StaticPropertyFetch](c.Class())
	if !ok || a.fn.hooked == token.TextNone {
		return types.Type{}, false
	}
	ref, ok := codex.ClassOf(fetch.Class(), a.src)
	if !ok || !strings.EqualFold(ref.Name, a.fn.class.Decl().Parent()) {
		return types.Type{}, false
	}
	a.args(c.Args(), s)
	k, ok := a.classNamed(ref.Name)
	if !ok {
		return types.Type{}, true
	}
	name, _ := codex.MemberName(fetch.Name(), a.src.Text)
	look, ok := k.Property(name)
	if !ok {
		return types.Type{}, true
	}
	return look.Type(a.arena), true
}

func (a *Analyzer) hookValue(h ast.PropertyHook) string {
	if h.Params().Len() == 0 {
		return token.TextHookValue
	}
	return ast.VariableName(a.src.Text, h.Params().At(0).Var())
}

func (a *Analyzer) hookAccepts(native, property types.Type) types.Type {
	return a.arena.Map(native, func(atom types.Type) (types.Type, bool) {
		held := a.filter(property, func(p types.Type) bool { return a.check.Contains(atom, p) })
		if held.Kind() == types.KindNever {
			return atom, true
		}
		return held, true
	})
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

func (a *Analyzer) getHookReads(k codex.Class, p hookedProperty) {
	if !a.enabled.has(GetHookNoRead) {
		return
	}
	var get, set ast.PropertyHook
	for _, h := range p.hooks.All() {
		switch {
		case codex.IsHook(h, token.TextHookGet, a.src.Text):
			get = h
		case codex.IsHook(h, token.TextHookSet, a.src.Text):
			set = h
		}
	}
	if get.IsNil() || get.Body().IsNil() {
		return
	}
	backed := !set.IsNil() && !set.Body().IsNil() && (set.Body().Kind() != ast.KindBlock || a.backingUses(set.Body(), p.name).fetches > 0)
	uses := a.backingUses(get.Body(), p.name)
	if uses.reads > 0 || !backed && uses.fetches == 0 {
		return
	}
	a.report(member(GetHookNoRead, get.Span(), k.Name(), p.name))
}

type backingUses struct {
	fetches, reads int
}

func (a *Analyzer) backingUses(body ast.Node, name string) backingUses {
	var uses backingUses
	var written []ast.NodeID
	ast.Walk(body, func(n ast.Node) bool {
		if as, ok := ast.As[ast.Assign](n); ok && as.Op() == token.Equals {
			written = append(written, as.Target().ID())
		}
		f, ok := codex.BackingFetch(n, name, a.src.Text)
		if !ok {
			return true
		}
		uses.fetches++
		if !slices.Contains(written, f.ID()) {
			uses.reads++
		}
		return true
	})
	return uses
}
