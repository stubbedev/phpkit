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

type setterPath struct {
	key string
	typ types.Type
}

type setterWrite struct {
	property string
	param    int
}

type setterWalk struct {
	a       *Analyzer
	class   codex.Class
	untold  codex.BodyFlags
	through []codex.Member
	writes  []setterWrite
	// back tells that a method led back to itself.
	back bool
}

type fluentCall struct {
	call    ast.Expr
	object  string
	certain bool
}

type propertyWrites struct {
	a        *Analyzer
	class    codex.Class
	property string
	untold   codex.BodyFlags
	visited  []codex.Member
	// named is told of each body that does not write the property, where there is one to tell.
	named func(body codex.Body, callees calleeWrites)
}

// setterReader reads the bodies for what a setter leaves in its object.
func (a *Analyzer) setterReader() codex.BodyReader { return &a.readers[AskSetters] }

func (a *Analyzer) setterCalled(object string, d declared, args []argument, s *scope) {
	walk := &a.setterWalk
	walk.begin(a, d.class)
	walk.follow(d.look)
	for _, w := range walk.writes {
		if t, ok := a.setterStored(d, w, args); ok {
			s.setterWrote(object+pathSeparator+w.property, t)
		}
	}
}

func (w *setterWalk) begin(a *Analyzer, k codex.Class) {
	w.a, w.class, w.untold = a, k, a.setterUntold(k)
	w.through, w.writes, w.back = w.through[:0], w.writes[:0], false
}

func (w *setterWalk) follow(look codex.Lookup) {
	mark, depth := len(w.writes), len(w.through)
	if !w.collect(look) {
		w.writes = w.writes[:mark]
	}
	w.through = w.through[:depth]
}

func (w *setterWalk) collect(look codex.Lookup) bool {
	m := look.Member()
	w.a.readsTwin(m.File())
	body := m.Body(w.a.setterReader())
	again := slices.Contains(w.through, m)
	w.back = w.back || again
	if again || m.Flags()&symbols.Static != 0 || body.Flags()&w.untold != 0 || writesHooked(w.class, body) {
		return false
	}
	callees := w.a.calleeWritesOf(w.class, look, body)
	if callees.unknown() {
		return false
	}
	for stored := range body.Stores() {
		if w.a.ownProperty(w.class, look, stored.Property) && !callees.writes(stored.Property) && !w.a.laterWritten(w.class, look, stored.Property, w.untold, codex.Member{}) {
			w.writes = append(w.writes, setterWrite{property: stored.Property, param: stored.Param})
		}
	}
	w.through = append(w.through, m)
	if !m.Returned(w.a).This() && w.a.returnsThisOn(w.class, look) {
		for passed := range body.PassesThroughChain() {
			if !w.pass(look, body, passed, callees) {
				return false
			}
		}
		return true
	}
	for passed := range body.Passes() {
		if !w.pass(look, body, passed, callees) {
			return false
		}
	}
	return true
}

func (w *setterWalk) pass(caller codex.Lookup, body codex.Body, passed codex.Passed, callees calleeWrites) bool {
	called, ok := w.a.methodCalledFrom(w.class, caller, passed.Method)
	if !ok || passed.Arg >= called.Member().NumParams() {
		return true
	}
	if called.Member().Param(passed.Arg).Flags()&symbols.ByRef != 0 {
		return false
	}
	mark := len(w.writes)
	w.follow(called)
	kept := w.writes[:mark]
	for _, write := range w.writes[mark:] {
		if write.param == passed.Arg && !writesNamed(body, write.property) && !callees.writes(write.property) && !w.a.laterWritten(w.class, caller, write.property, w.untold, called.Member()) {
			kept = append(kept, setterWrite{property: write.property, param: passed.Param})
		}
	}
	w.writes = kept
	return true
}

func (a *Analyzer) ownProperty(k codex.Class, method codex.Lookup, property string) bool {
	look, ok := k.Property(property)
	switch {
	case !ok || look.Member().Flags()&symbols.Static != 0:
		return false
	case look.Declaring().Name() == method.Declaring().Name():
		return true
	case look.Visibility() == symbols.Private:
		return ownCode(k, look) && ownCode(k, method)
	}
	for m := range method.Declaring().Members(a) {
		if m.Kind() == symbols.Property && m.Visibility() == symbols.Private && m.Name() == property {
			return false
		}
	}
	return true
}

func (a *Analyzer) setterUntold(k codex.Class) codex.BodyFlags {
	if untold, ok := a.setterUntolds[k.Name()]; ok {
		return untold
	}
	untold := codex.WritesUnnamed
	if !final(k.Decl()) || a.handsThisOut(k) {
		untold |= codex.RunsOutside
	}
	a.setterUntolds[k.Name()] = untold
	return untold
}

func (a *Analyzer) handsThisOut(k codex.Class) bool {
	handsOut := func(m codex.Member) bool {
		return m.Kind() == symbols.Method && m.Body(a.setterReader()).Flags()&codex.HandsThisOut != 0
	}
	for look := range k.Members() {
		if handsOut(look.Member()) {
			return true
		}
	}
	for ancestor := range k.Ancestors() {
		for m := range ancestor.Members(a) {
			if handsOut(m) {
				return true
			}
		}
	}
	return false
}

func (a *Analyzer) laterWritten(k codex.Class, caller codex.Lookup, property string, untold codex.BodyFlags, writer codex.Member) bool {
	m := caller.Member()
	a.readsTwin(m.File())
	for name := range m.Body(a.setterReader()).CallsAnywhere() {
		called, ok := a.methodCalledFrom(k, caller, name)
		if !ok || called.Member() != writer && (&propertyWrites{a: a, class: k, property: property, untold: untold}).in(called) {
			return true
		}
	}
	return false
}

func (a *Analyzer) setterReceiver(object ast.Expr, inner fluentCall) (fluentCall, bool) {
	if inner.object != token.TextNone && inner.call == object {
		return inner, true
	}
	key, ok := a.stateKey(object)
	return fluentCall{object: key, certain: true}, ok
}

func (a *Analyzer) fluentReturned(call ast.Expr, on fluentCall, called declared, returned types.Type) fluentCall {
	if !called.ok {
		return fluentCall{}
	}
	switch {
	case a.returnsThisOn(called.class, called.look):
	case returned.Kind() == types.KindNamed && strings.EqualFold(returned.Class(), called.class.Name()):
		on.certain = false
	default:
		return fluentCall{}
	}
	return fluentCall{call: call, object: on.object, certain: on.certain}
}

// returnedOn is a method as the objects of a class have it from another one.
type returnedOn struct {
	class, declaring string
	member           codex.Member
}

// returnsThisOn tells whether a method returns its object, itself or by what it hands on of others.
// None does that hands on what it returns itself.
func (a *Analyzer) returnsThisOn(k codex.Class, look codex.Lookup) bool {
	a.returnsFollowed++
	key := returnedOn{k.Name(), look.Declaring().Name(), look.Member()}
	returns, known := a.returnsThis[key]
	if !known {
		a.returnsThis[key] = false
		returns = a.handsOnThis(k, look)
		a.returnsThis[key] = returns
	}
	return returns
}

func (a *Analyzer) handsOnThis(k codex.Class, look codex.Lookup) bool {
	m := look.Member()
	if m.Returned(a).This() {
		return true
	}
	if m.Flags()&symbols.Static != 0 {
		return false
	}
	chained := false
	for name := range m.Returned(a).Chain() {
		called, ok := a.methodCalledFrom(k, look, name)
		if !ok || called.Member().Flags()&symbols.Static != 0 || !a.dispatchedFrom(k, look, called) || !a.returnsThisOn(k, called) {
			return false
		}
		chained = true
	}
	return chained
}

func (a *Analyzer) dispatchedFrom(k codex.Class, caller, called codex.Lookup) bool {
	if called.Visibility() == symbols.Private {
		return strings.EqualFold(called.Declaring().Name(), caller.Declaring().Name())
	}
	if own, ok := a.methodBeside(caller, called); ok && own.Visibility() == symbols.Private {
		return false
	}
	return final(k.Decl()) || called.Member().Flags()&symbols.Final != 0
}

// methodBeside gives the method that what declares the caller has itself under the name of the
// one that is called.
func (a *Analyzer) methodBeside(caller, called codex.Lookup) (codex.Member, bool) {
	if m := called.Member(); called.Declaring() == caller.Declaring() && strings.EqualFold(m.Name(), called.Name()) {
		return m, true
	}
	return caller.Declaring().DeclaredMethod(a, called.Name())
}

func (a *Analyzer) settersKept(held []setterPath, object string, called declared) []setterPath {
	return slices.DeleteFunc(held, func(p setterPath) bool {
		return pathUnder(p.key, object) && (!called.ok || !a.keepsSetter(called, p.key[len(object):]))
	})
}

func (a *Analyzer) keepsSetter(called declared, rest string) bool {
	property, ok := propertyOf(rest)
	writes := propertyWrites{a: a, class: called.class, property: property, untold: a.setterUntold(called.class)}
	if rest != pathSeparator+property {
		writes.untold |= codex.RunsOutside
	}
	return ok && !writes.in(called.look)
}

func (w *propertyWrites) in(look codex.Lookup) bool {
	w.a.readsTwin(look.Member().File())
	m := look.Member()
	if slices.Contains(w.visited, m) {
		return false
	}
	w.visited = append(w.visited, m)
	body := m.Body(w.a.setterReader())
	if body.Flags()&w.untold != 0 || look.Abstract() || m.Origin() != codex.Declared || writesHooked(w.class, body) || writesNamed(body, w.property) {
		return true
	}
	callees := w.a.calleeWritesOf(w.class, look, body)
	if callees.writes(w.property) {
		return true
	}
	if w.named != nil {
		w.named(body, callees)
	}
	for name := range body.CallsAnywhere() {
		called, ok := w.a.methodCalledFrom(w.class, look, name)
		if !ok || w.in(called) {
			return true
		}
	}
	return false
}

func writesNamed(body codex.Body, property string) bool {
	for name := range body.WritesAnywhere() {
		if name == property {
			return true
		}
	}
	return false
}

func writesHooked(k codex.Class, body codex.Body) bool {
	for name := range body.WritesAnywhere() {
		if look, ok := k.Property(name); ok && look.Member().Stated()&codex.HookedProperty != 0 {
			return true
		}
	}
	return false
}

func (a *Analyzer) setterStored(d declared, w setterWrite, args []argument) (types.Type, bool) {
	param := d.look.Member().Param(w.param)
	value := param.Default()
	for i, arg := range args {
		if arg.unpack {
			return types.Type{}, false
		}
		if arg.name == param.Name() || arg.name == token.TextNone && i == w.param {
			value = arg.typ
		}
	}
	look, ok := d.class.Property(w.property)
	if !ok || value.IsNil() {
		return types.Type{}, false
	}
	for _, native := range [...]types.Type{param.Native(), look.Member().Native()} {
		if value = a.setterCoerced(value, native); value.IsNil() {
			return types.Type{}, false
		}
	}
	return value, true
}

func (a *Analyzer) setterCoerced(value, native types.Type) types.Type {
	if native.IsNil() {
		return value
	}
	native = a.expand(a.arena.Import(native))
	if a.check.Contains(native, value) {
		return value
	}
	if kept := a.check.Intersect(a.arena, value, native); kept.Kind() != types.KindNever {
		return kept
	}
	return native
}

func (s *scope) setterWrote(key string, t types.Type) {
	s.forgetSetters(func(known string) bool { return pathUnder(known, key) || known == key })
	s.setters = append(s.setters, setterPath{key: key, typ: t})
}

func (s *scope) forgetSetters(forgotten func(key string) bool) {
	if len(s.setters) > 0 {
		s.setters = slices.DeleteFunc(s.setters, func(p setterPath) bool { return forgotten(p.key) })
	}
}

func (s *scope) setterPath(key string) (types.Type, bool) {
	for _, p := range s.setters {
		if p.key == key {
			return p.typ, true
		}
	}
	return types.Type{}, false
}

func (s *scope) held(key string) (types.Type, bool) {
	if t, ok := s.setterPath(key); ok {
		return t, true
	}
	v, ok := s.get(key)
	return v.typ, ok && v.path && !v.typ.IsNil()
}

func (a *Analyzer) joinSetters(dst, src *scope) []setterPath {
	if len(dst.setters)+len(src.setters) == 0 {
		return dst.setters
	}
	joined := make([]setterPath, 0, len(dst.setters)+len(src.setters))
	for _, p := range dst.setters {
		if other, ok := src.held(p.key); ok {
			joined = append(joined, setterPath{key: p.key, typ: a.join(p.typ, other)})
		}
	}
	for _, p := range src.setters {
		if _, joinedAlready := dst.setterPath(p.key); joinedAlready {
			continue
		}
		if own, ok := dst.held(p.key); ok {
			joined = append(joined, setterPath{key: p.key, typ: a.join(own, p.typ)})
		}
	}
	return joined
}

// keepSetters keeps only what the other scope knows of setters as well.
func (s *scope) keepSetters(other *scope) {
	s.setters = slices.DeleteFunc(s.setters, func(p setterPath) bool { return !slices.Contains(other.setters, p) })
}

func sameSetters(x, y []setterPath) bool {
	return len(x) == len(y) && !slices.ContainsFunc(x, func(p setterPath) bool { return !slices.Contains(y, p) })
}

func (s *scope) appendHeldPaths(paths []variable) []variable {
	for _, v := range s.vars.all() {
		if _, written := s.setterPath(v.name); !written {
			paths = append(paths, *v)
		}
	}
	for _, p := range s.setters {
		paths = append(paths, variable{name: p.key, valued: documented(p.typ), path: true})
	}
	return paths
}
