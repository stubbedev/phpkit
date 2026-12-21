package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const functionGetObjectVars = "get_object_vars"

type unreadProperty struct {
	name     string
	at       ast.Span
	array    bool
	promoted bool
}

type propertyReads struct {
	src     string
	unread  []unreadProperty
	written []ast.NodeID
}

func (a *Analyzer) unreadProperties(k codex.Class, decl symbols.ClassDecl) {
	if !a.enabled.has(UnreadProperty) || k.Decl().Kind() != symbols.Class {
		return
	}
	reads := propertyReads{src: a.src.Text}
	for m := range k.Decl().Members() {
		if m.Kind() != symbols.Property || m.Origin() != codex.Declared || m.Visibility() != symbols.Private {
			continue
		}
		look, ok := k.Property(m.Name())
		if !ok || look.Member() != m {
			continue
		}
		array := a.allOf(a.expand(look.Type(a.arena)), func(atom types.Type) bool { return isArray(atom) || isNull(atom) })
		reads.unread = append(reads.unread, unreadProperty{name: m.Name(), at: memberHead(m), array: array, promoted: m.Flags()&symbols.Promoted != 0})
	}
	for _, m := range decl.Members.All() {
		if len(reads.unread) == 0 || m.Kind() == ast.KindTraitUse {
			return
		}
		reads.member(m)
	}
	for _, p := range reads.unread {
		a.report(member(UnreadProperty, p.at, k.Name(), p.name))
	}
}

func (r *propertyReads) member(m ast.Member) {
	constructor := false
	if method, ok := ast.As[ast.Method](m); ok {
		constructor = strings.EqualFold(method.Name().Span().Text(r.src), token.TextConstructor)
	}
	if constructor {
		ast.Walk(ast.Narrow[ast.Method](m).Body(), func(n ast.Node) bool {
			if n.Kind() == ast.KindVariable && !r.isWritten(n) {
				name := ast.VariableName(r.src, ast.Narrow[ast.Variable](n))
				r.forget(func(p unreadProperty) bool { return p.promoted && p.name == name })
			}
			return r.enter(n)
		})
		return
	}
	ast.Walk(m, r.enter)
}

func (r *propertyReads) forget(read func(unreadProperty) bool) {
	r.unread = slices.DeleteFunc(r.unread, read)
}

func (r *propertyReads) isWritten(n ast.Node) bool { return slices.Contains(r.written, n.ID()) }

func (r *propertyReads) enter(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindAssign:
		if as := ast.Narrow[ast.Assign](n); as.Op() == token.Equals && !as.ByRef() {
			r.writes(as.Target())
		}
	case ast.KindForeach:
		loop := ast.Narrow[ast.Foreach](n)
		r.writes(loop.Key())
		if !loop.ByRef() {
			r.writes(loop.Value())
		}
	case ast.KindCall:
		if name := lexer.TrimLeadingSeparator(ast.Narrow[ast.Call](n).Callee().Span().Text(r.src)); strings.EqualFold(name, functionGetObjectVars) || strings.EqualFold(name, functionArrayWalk) {
			r.unread = nil
		}
	case ast.KindPropertyFetch:
		name, ok := memberName(ast.Narrow[ast.PropertyFetch](n).Name(), r.src)
		r.fetched(n, name, ok)
	case ast.KindStaticPropertyFetch:
		v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](n).Name())
		name := token.TextNone
		if ok {
			name = ast.VariableName(r.src, v)
		}
		r.fetched(n, name, ok)
	}
	if hasHooks(n) {
		r.forget(func(p unreadProperty) bool { return p.at.Start >= n.Span().Start && p.at.End <= n.Span().End })
	}
	return len(r.unread) > 0
}

func hasHooks(n ast.Node) bool {
	if p, ok := ast.As[ast.Property](n); ok {
		return p.Hooks().Len() > 0
	}
	p, ok := ast.As[ast.Param](n)
	return ok && p.Hooks().Len() > 0
}

func (r *propertyReads) fetched(n ast.Node, name string, named bool) {
	switch {
	case !named:
		r.unread = nil
	case !r.isWritten(n):
		r.forget(func(p unreadProperty) bool { return p.name == name })
	}
}

func (r *propertyReads) writes(target ast.Expr) {
	switch target.Kind() {
	case ast.KindArray:
		r.writesItems(ast.Narrow[ast.Array](target).Items())
	case ast.KindList:
		r.writesItems(ast.Narrow[ast.List](target).Items())
	case ast.KindArrayDimFetch:
		container := target
		for container.Kind() == ast.KindArrayDimFetch {
			container = ast.Narrow[ast.ArrayDimFetch](container).Array()
		}
		if r.holdsArray(container) {
			r.written = append(r.written, container.ID())
		}
	case ast.KindVariable, ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		r.written = append(r.written, target.ID())
	}
}

func (r *propertyReads) writesItems(items ast.Nodes[ast.ArrayItem]) {
	for _, item := range items.All() {
		if !item.ByRef() {
			r.writes(item.Value())
		}
	}
}

func (r *propertyReads) holdsArray(container ast.Expr) bool {
	var name string
	switch container.Kind() {
	case ast.KindPropertyFetch:
		name, _ = memberName(ast.Narrow[ast.PropertyFetch](container).Name(), r.src)
	case ast.KindStaticPropertyFetch:
		if v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](container).Name()); ok {
			name = ast.VariableName(r.src, v)
		}
	}
	return slices.ContainsFunc(r.unread, func(p unreadProperty) bool { return p.name == name && p.array })
}
