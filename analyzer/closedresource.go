package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/types"
)

const (
	functionFclose    = "fclose"
	functionPclose    = "pclose"
	functionClosedir  = "closedir"
	functionProcClose = "proc_close"
	functionGzclose   = "gzclose"
	functionBzclose   = "bzclose"
)

const closedArg = 0

var closesResource = map[string]bool{
	functionFclose: true, functionPclose: true, functionClosedir: true, functionProcClose: true, functionGzclose: true, functionBzclose: true,
}

func (a *Analyzer) followsResources() bool {
	return a.strict&StrictBuiltins != 0 || a.features&FeatureFollowResources != 0
}

func (a *Analyzer) resourcesClosed(d declared, args []argument, s *scope) {
	if !a.followsResources() || d.kind != FunctionCall || !d.ok || !a.cb.Builtin(d.member.File()) {
		return
	}
	name := d.member.Name()
	if !closesResource[name] || len(args) <= closedArg || !a.anyOf(args[closedArg].typ, isResource) {
		return
	}
	if name == functionFclose {
		a.propertyClosed(args[closedArg], s)
	}
	a.closeResource(args[closedArg], s)
}

func (a *Analyzer) refusesClosed(d declared, args []argument, i int) bool {
	if !d.ok || !a.anyOf(args[i].typ, closedResource) {
		return false
	}
	p, ok := memberParam(d.member, i, args[i].name)
	return ok && !a.check.Accepts(a.arena.Import(p.Type()), a.arena.Resource(types.ClosedResource))
}

func (a *Analyzer) closeResource(handle argument, s *scope) {
	key, ok := a.stateKey(handle.value)
	if !ok || !a.heldInArrays(handle.value, s) {
		return
	}
	shared := s.pushAliasesOf(key)
	left := a.closed(handle.typ)
	a.reassign(handle.value, documented(left), s)
	s.enterState(closedKey, key)
	for _, alias := range shared[1:] {
		i := s.find(alias.key)
		switch {
		case !alias.certain:
		case i < 0:
			s.narrowPath(alias.key, documented(left))
		default:
			s.vars.edit(i).valued = s.vars.at(i).each(a.closed)
		}
	}
	s.popAliasClass(shared)
}

func (a *Analyzer) heldInArrays(handle ast.Expr, s *scope) bool {
	for ; !handle.IsNil(); handle = inner(handle) {
		if d, ok := ast.As[ast.ArrayDimFetch](handle); ok && !a.allOf(a.quietly(d.Array(), s).typ, isArray) {
			return false
		}
	}
	return true
}

func (a *Analyzer) handlesReplaced(names []string, s *scope) {
	for _, name := range names {
		if i := s.find(name); i >= 0 {
			if held := s.vars.at(i).each(a.reopened); held != s.vars.at(i).valued {
				s.vars.edit(i).valued = held
			}
		}
		for {
			i := s.vars.index(pathVariable, func(v *variable) bool {
				return a.anyOf(v.typ, closedResource) && (pathUnder(v.name, name) || indexedBy(v.name, name))
			})
			if i < 0 {
				break
			}
			key := s.vars.at(i).name
			s.forgetPath(key)
			s.leaveStates(key)
		}
	}
}

func (a *Analyzer) reopened(t types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		return a.arena.Resource(types.AnyResource), closedResource(atom)
	})
}

func (a *Analyzer) closed(t types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		return a.arena.Resource(types.ClosedResource), isResource(atom)
	})
}

func (a *Analyzer) propertyClosed(handle argument, s *scope) {
	if a.features&FeatureFollowResources == 0 || handle.value.Kind() != ast.KindPropertyFetch && handle.value.Kind() != ast.KindStaticPropertyFetch {
		return
	}
	a.quiet++
	p, ok := a.fetchedProperty(handle.value, s)
	a.quiet--
	if ok {
		a.assignable(p.class, a.propertyType(p.class, p.look, p.receiver), access{name: p.look.Name(), at: handle.span, value: a.closed(handle.typ)})
	}
}

func (a *Analyzer) narrowOpen(c ast.Expr, s *scope) {
	if !a.followsResources() {
		return
	}
	name, args, ok := a.calledFunction(c)
	if !ok || name != functionIsResource || args.Args().Len() != 1 {
		return
	}
	if key, ok := a.stateKey(args.Args().At(0).Value()); ok {
		s.leaveStates(key)
	}
}

func isResource(t types.Type) bool { return t.Kind() == types.KindResource }

func closedResource(t types.Type) bool { return isResource(t) && t.Resource() == types.ClosedResource }
