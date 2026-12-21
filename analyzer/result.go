package analyzer

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/types"
)

type Result struct {
	issues     []Issue
	inspection *inspection
}

func (r Result) Issues() []Issue { return r.issues }

type Variable struct {
	Name     string
	Type     types.Type
	Possibly bool
}

type statementScope struct {
	stmt        ast.NodeID
	first, last uint32
}

type inspection struct {
	tree    *ast.File
	arena   *types.Arena
	types   []types.ID
	facts   []nodeFact
	scopes  []statementScope
	vars    []Variable
	sites   []resolution
	passes  uint32
	calls   []callRange
	callees []Callee
	natives map[ast.NodeID]nativeSources
}

type nativeSources struct {
	union              types.Type
	resolved, declared uint32
}

type calleeSite struct {
	node ast.NodeID
	pass uint32
}

type resolution struct {
	site   calleeSite
	callee Callee
}

type callRange struct {
	node        ast.NodeID
	first, last uint32
}

func (a *Analyzer) enterCallee(n ast.NodeID) calleeSite {
	outer := a.calleeSite
	if a.rec != nil {
		a.rec.passes++
		a.calleeSite = calleeSite{node: n, pass: a.rec.passes}
		a.rec.sites = append(a.rec.sites, resolution{site: a.calleeSite})
	}
	return outer
}

func (a *Analyzer) leaveCallee(outer calleeSite) { a.calleeSite = outer }

func (a *Analyzer) noteCallee(c Callee) {
	if a.rec != nil {
		a.rec.sites = append(a.rec.sites, resolution{site: a.calleeSite, callee: c})
		a.rec.resolvedAt(a.calleeSite.node)
	}
}

func (a *Analyzer) noteNativeReturn(native types.Type) {
	if a.rec != nil {
		a.rec.declaredAt(a.calleeSite.node, native)
	}
}

func (a *Analyzer) enterFetch(n ast.NodeID) fetchSite {
	outer := a.fetchSite
	a.fetchSite = fetchSite{node: n, active: a.rec != nil}
	return outer
}

func (a *Analyzer) leaveFetch(outer fetchSite) { a.fetchSite = outer }

func (a *Analyzer) noteFetched() {
	if a.fetchSite.active {
		a.rec.resolvedAt(a.fetchSite.node)
	}
}

func (a *Analyzer) noteNativeFetched(native types.Type) {
	if a.fetchSite.active {
		a.rec.declaredAt(a.fetchSite.node, native)
	}
}

type fetchSite struct {
	node   ast.NodeID
	active bool
}

func (in *inspection) resolvedAt(n ast.NodeID) {
	if in.natives == nil {
		in.natives = map[ast.NodeID]nativeSources{}
	}
	src := in.natives[n]
	src.resolved++
	in.natives[n] = src
}

func (in *inspection) declaredAt(n ast.NodeID, native types.Type) {
	if native.IsNil() {
		return
	}
	src := in.natives[n]
	src.declared++
	if src.union.IsNil() {
		src.union = in.arena.Import(native)
	} else {
		src.union = in.arena.Union(src.union, in.arena.Import(native))
	}
	in.natives[n] = src
}

func (in *inspection) finishCalls() {
	slices.SortStableFunc(in.sites, func(x, y resolution) int {
		return cmp.Or(cmp.Compare(x.site.node, y.site.node), cmp.Compare(x.site.pass, y.site.pass))
	})
	for end := len(in.sites); end > 0; {
		latest := in.sites[end-1].site
		start := end - 1
		for start > 0 && in.sites[start-1].site == latest {
			start--
		}
		first := uint32(len(in.callees))
		for _, r := range in.sites[start:end] {
			if r.callee != (Callee{}) && !slices.Contains(in.callees[first:], r.callee) {
				in.callees = append(in.callees, r.callee)
			}
		}
		if last := uint32(len(in.callees)); last > first {
			in.calls = append(in.calls, callRange{node: latest.node, first: first, last: last})
		}
		for end = start; end > 0 && in.sites[end-1].site.node == latest.node; end-- {
		}
	}
	slices.Reverse(in.calls)
	in.sites = nil
}

type nodeFact uint8

const (
	factOffsetExists nodeFact = 1 << iota
	factOffsetMissable
	factEnforced
	factDocumented
)

func (in *inspection) expr(e ast.Expr, t types.Type) {
	typ := in.arena.Import(t)
	in.types[e.ID()] = typ.ID()
	if src, ok := in.natives[e.ID()]; ok {
		in.note(e.ID(), factEnforced, factDocumented, src.resolved > 0 && src.declared == src.resolved && types.Equal(typ, src.union))
	}
}

func (in *inspection) note(n ast.NodeID, yes, no nodeFact, holds bool) {
	if holds {
		in.facts[n] |= yes
		return
	}
	in.facts[n] |= no
}

func (r Result) holds(n ast.NodeID, yes, no nodeFact) bool {
	if r.inspection == nil || int(n) >= len(r.inspection.facts) {
		return false
	}
	f := r.inspection.facts[n]
	return f&yes != 0 && f&no == 0
}

func (r Result) OffsetExists(n ast.NodeID) bool {
	return r.holds(n, factOffsetExists, factOffsetMissable)
}

func (r Result) Enforced(n ast.NodeID) bool { return r.holds(n, factEnforced, factDocumented) }

func (in *inspection) stmt(st ast.Stmt, s *scope) {
	end := uint32(len(in.vars))
	first, shared := end, uint32(0)
	if n := len(in.scopes); n > 0 && in.scopes[n-1].last == end {
		first = in.scopes[n-1].first
	}
	for _, v := range s.vars {
		if v.path {
			continue
		}
		item := Variable{Name: v.name, Type: in.arena.Import(v.typ), Possibly: v.maybe}
		if first+shared < end {
			if in.vars[first+shared] == item {
				shared++
				continue
			}
			in.vars = append(in.vars, in.vars[first:first+shared]...)
			first, end = end, end+shared
		}
		in.vars = append(in.vars, item)
	}
	last := uint32(len(in.vars))
	if first+shared < end {
		last = first + shared
	}
	in.scopes = append(in.scopes, statementScope{stmt: st.ID(), first: first, last: last})
}

func (in *inspection) finish() {
	slices.SortStableFunc(in.scopes, func(x, y statementScope) int { return cmp.Compare(x.stmt, y.stmt) })
	kept := in.scopes[:0]
	for i, s := range in.scopes {
		if i+1 < len(in.scopes) && in.scopes[i+1].stmt == s.stmt {
			continue
		}
		kept = append(kept, s)
	}
	in.scopes = kept
	in.finishCalls()
}

func (r Result) Callees(n ast.NodeID) []Callee {
	if r.inspection == nil {
		return nil
	}
	calls := r.inspection.calls
	i, ok := slices.BinarySearchFunc(calls, n, func(c callRange, id ast.NodeID) int { return cmp.Compare(c.node, id) })
	if !ok {
		return nil
	}
	return r.inspection.callees[calls[i].first:calls[i].last:calls[i].last]
}

func (r Result) TypeOf(n ast.NodeID) types.Type {
	if r.inspection == nil || int(n) >= len(r.inspection.types) || r.inspection.types[n] == 0 {
		return types.Type{}
	}
	return r.inspection.arena.Type(r.inspection.types[n])
}

func (r Result) TypeAt(offset uint32) (ast.Node, types.Type) {
	var found ast.Node
	var t types.Type
	r.innermost(offset, func(n ast.Node) {
		if typ := r.TypeOf(n.ID()); !typ.IsNil() {
			found, t = n, typ
		}
	})
	return found, t
}

func (r Result) Variables(stmt ast.NodeID) ([]Variable, bool) {
	if r.inspection == nil {
		return nil, false
	}
	scopes := r.inspection.scopes
	i, ok := slices.BinarySearchFunc(scopes, stmt, func(s statementScope, id ast.NodeID) int { return cmp.Compare(s.stmt, id) })
	if !ok {
		return nil, false
	}
	return r.inspection.vars[scopes[i].first:scopes[i].last:scopes[i].last], true
}

func (r Result) VariablesAt(offset uint32) []Variable {
	var vars []Variable
	r.innermost(offset, func(n ast.Node) {
		if v, ok := r.Variables(n.ID()); ok {
			vars = v
		}
	})
	return vars
}

func (r Result) innermost(offset uint32, visit func(ast.Node)) {
	if r.inspection == nil {
		return
	}
	ast.Walk(r.inspection.tree.Program(), func(n ast.Node) bool {
		span := n.Span()
		if offset < span.Start || offset >= span.End {
			return false
		}
		visit(n)
		return true
	})
}
