package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type walking struct {
	class   codex.Class
	trait   codex.Class
	members ast.Nodes[ast.Member]
	current string
	scan    *classScan
}

type calledKey struct {
	class string
	at    uint32
}

type calledExit struct {
	from, to                 uint32
	assignedFrom, assignedTo uint32
}

func isThis(e ast.Expr, src string) bool {
	v, ok := ast.As[ast.Variable](e)
	return ok && ast.VariableName(src, v) == token.TextThis
}

func runsExactly(d declared) bool {
	return d.member.Visibility() == symbols.Private || d.member.Flags()&symbols.Final != 0 || d.class.Decl().Flags()&symbols.Final != 0
}

func (a *Analyzer) calledOnThis(d declared, late bool, s *scope) {
	if !d.ok {
		return
	}
	exactly := !late || runsExactly(d)
	if a.fn.exit != nil && d.member.Body()&codex.WritesThis != 0 {
		a.writes = append(a.writes, token.TextThis)
	}
	exit := a.calledExitOf(d, exactly)
	if exit.to > exit.from {
		s.forget(token.TextThis)
	}
	for _, w := range a.calledPaths[exit.from:exit.to] {
		if a.fn.exit != nil {
			a.writes = append(a.writes, w.variable)
		}
		if w.typ.IsNil() {
			continue
		}
		property, _ := propertyOf(strings.TrimPrefix(w.variable, token.TextThis))
		if overridden, ok := a.overrideAssigned(property); ok {
			s.setPath(w.variable, a.arena.Union(w.typ, overridden))
		}
	}
}

func (a *Analyzer) calledExitOf(d declared, exactly bool) calledExit {
	if !exactly || d.member.Flags()&symbols.Static != 0 || a.walking.class != d.class || a.walking.trait != (codex.Class{}) {
		return calledExit{}
	}
	key := calledKey{class: d.class.Name(), at: d.member.Span().Start}
	if exit, ok := a.called[key]; ok {
		return exit
	}
	if a.traitsFollowed(d.class) {
		for _, m := range a.walking.members.All() {
			if method, ok := ast.As[ast.Method](m); ok && method.Span() == d.member.Span() && !method.Body().IsNil() {
				return a.walkOf(method)
			}
		}
	}
	a.called[key] = calledExit{}
	return calledExit{}
}

func (a *Analyzer) walkOf(method ast.Method) calledExit {
	key := calledKey{class: a.walking.class.Name(), at: method.Span().Start}
	if exit, ok := a.called[key]; ok {
		return exit
	}
	a.called[key] = calledExit{}
	exit := a.walkCalled(method)
	a.called[key] = exit
	return exit
}

func (a *Analyzer) walkCalled(method ast.Method) calledExit {
	f, s, ok := a.methodEntry(a.walking.class, a.walking.trait, method)
	if !ok {
		return calledExit{}
	}
	current := a.walking.current
	a.walking.current = method.Name().Span().Text(a.src.Text)
	defer func() { a.walking.current = current }()
	assigned := len(a.assigned)
	exit := a.fresh()
	exit.exited = true
	f.exit = exit
	mark, rec, outs, overwritten := len(a.writes), a.rec, a.outs, a.overwritten
	a.rec, a.outs, a.overwritten = nil, nil, nil
	a.quiet++
	a.body(f, method.Body(), s)
	a.quiet--
	a.rec, a.outs, a.overwritten = rec, outs, overwritten
	a.absorb(exit, s)
	from := len(a.calledPaths)
	for _, key := range a.writes[mark:] {
		if slices.ContainsFunc(a.calledPaths[from:], func(w written) bool { return w.variable == key }) {
			continue
		}
		w := written{variable: key}
		property, _ := propertyOf(strings.TrimPrefix(key, token.TextThis))
		if v, ok := exit.get(key); ok && v.path && !exit.exited && !types.HasTemplate(v.typ) && !lambdaWritten(a.walking.class, property) {
			w.typ = v.typ
		}
		a.calledPaths = append(a.calledPaths, w)
	}
	a.writes = a.writes[:mark]
	a.release(s)
	a.release(exit)
	assignedFrom := len(a.calledAssigned)
	a.calledAssigned = append(a.calledAssigned, a.assigned[assigned:]...)
	a.assigned = a.assigned[:assigned]
	return calledExit{from: uint32(from), to: uint32(len(a.calledPaths)), assignedFrom: uint32(assignedFrom), assignedTo: uint32(len(a.calledAssigned))}
}

func (a *Analyzer) exitThrough(s *scope) {
	if a.fn.exit != nil {
		a.absorb(a.fn.exit, s)
	}
}

func (a *Analyzer) assignedProperty(p ast.PropertyFetch, value types.Type) {
	if a.fn.exit == nil {
		return
	}
	if name, ok := memberName(p.Name(), a.src.Text); ok {
		a.assigned = append(a.assigned, assignment{property: name, typ: value})
	}
}

func (a *Analyzer) wroteProperty(p ast.PropertyFetch, key string) {
	if a.fn.exit != nil && isThis(p.Object(), a.src.Text) {
		a.writes = append(a.writes, key)
	}
}
