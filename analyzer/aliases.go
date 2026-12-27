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

const (
	classReflector = "Reflector"
	classFiber     = "Fiber"
)

func (a *Analyzer) codeRan(d declared, args []argument, s *scope) {
	switch {
	case a.strict&StrictAliases == 0:
		if len(a.fn.globals) > 0 && a.followsResources() && !a.keepsState(d, args) {
			a.handlesReplaced(a.fn.globals, s)
		}
	case !a.keepsState(d, args):
		a.anythingRan(s)
	case s.holdsKept() && a.cb.Builtin(d.member.File()):
		if pure, _ := a.purityOf(d.member, d.class); !pure {
			a.keptWritten(s)
		}
	}
}

// anythingRan forgets what code outside of the function may have changed: the
// properties it can reach and the global variables.
func (a *Analyzer) anythingRan(s *scope) {
	if a.strict&StrictAliases == 0 {
		return
	}
	a.reachableWritten(s)
	for _, name := range a.fn.globals {
		s.set(name, documented(a.annotated(name, a.global(name, a.arena.Mixed(types.MixedAny)))))
	}
	a.keptWritten(s)
}

// reachableWritten forgets the properties that code outside of the function can
// write.
func (a *Analyzer) reachableWritten(s *scope) {
	if a.strict&StrictAliases == 0 {
		return
	}
	own := ownUse{unknown: true}
	if a.fn.inClass {
		own = a.outsideWrites()
	}
	a.forgetMembers(s, func(root, rest string) bool { return !a.staysPut(root, rest, own, s) })
}

func (a *Analyzer) forgetMembers(s *scope, forgotten func(root, rest string) bool) {
	var rootBuf [aliasBuffer]string
	roots := rootBuf[:0]
	for _, v := range s.vars.of(pathVariable) {
		if root, rest := splitLabel(v.name); readsMember(rest) && !slices.Contains(roots, root) && forgotten(root, rest) {
			roots = append(roots, root)
		}
	}
	kept := s.valuesFollowed()
	for _, root := range roots {
		s.mutateObject(root, func(rest string) bool { return readsMember(rest) && forgotten(root, rest) })
	}
	s.forgetWhere(readsStatic)
	s.propertiesWritten(func(path string) bool {
		root, rest := splitLabel(path)
		return readsStatic(path) || readsMember(rest) && forgotten(root, rest)
	})
	s.followAgain(kept)
}

func readsMember(rest string) bool { return strings.Contains(rest, pathSeparator) }

// staysPut tells whether no code that runs elsewhere can change what the path
// holds: each property on it is readonly, or private and written by no method
// that can be reached.
func (a *Analyzer) staysPut(root, rest string, own ownUse, s *scope) bool {
	held, ok := s.get(root)
	if !ok {
		return false
	}
	object := held.typ
	for strings.HasPrefix(rest, pathSeparator) {
		name, tail, _ := splitMember(rest)
		if strings.HasPrefix(tail, token.TextLeftParen) {
			return false
		}
		next, readonly := a.readonlyProperty(object, name)
		if !readonly && (root != token.TextThis || own.unknown || own.writes(name) || !a.preservable(name, true)) {
			return false
		}
		root, object, rest = token.TextNone, next, tail
	}
	return !readsMember(rest)
}

func (a *Analyzer) readonlyProperty(object types.Type, name string) (held types.Type, readonly bool) {
	object = a.without(object, types.KindNull)
	if object.IsNil() || object.Kind() == types.KindNever {
		return types.Type{}, false
	}
	readonly = true
	for atom := range object.Atoms() {
		if atom.Kind() != types.KindNamed {
			return types.Type{}, false
		}
		k, ok := a.classNamed(atom.Class())
		if !ok {
			return types.Type{}, false
		}
		look, ok := k.Property(name)
		if !ok {
			return types.Type{}, false
		}
		readonly = readonly && readonlyMember(look)
		held = a.unionOf(held, a.expand(a.memberType(look)))
	}
	return held, readonly
}

// aliasesWritten forgets the written property of every other object that may be
// the one it is written on, and what methods gave, which may have read it. Without
// StrictAliases it only doubts the property of objects that arrays hold.
func (a *Analyzer) aliasesWritten(target ast.Expr, s *scope) {
	if a.strict&StrictAliases == 0 {
		if p, ok := ast.As[ast.PropertyFetch](itemRoot(target)); ok {
			a.heldAliasesWritten(p, s)
		}
		return
	}
	if target.Kind() == ast.KindArrayDimFetch {
		a.keptWritten(s)
	}
	for target.Kind() == ast.KindArrayDimFetch {
		target = ast.Narrow[ast.ArrayDimFetch](target).Array()
	}
	p, ok := ast.As[ast.PropertyFetch](target)
	if ok || target.Kind() == ast.KindStaticPropertyFetch {
		a.keptWritten(s)
	}
	if !ok {
		return
	}
	reached, written := a.reachedByWrite(p, s, func(string) bool { return true })
	a.forgetMembers(s, func(root, rest string) bool {
		return strings.Contains(rest, token.TextLeftParen) || reached(root, rest)
	})
	s.popAliasClass(written)
}

// heldAliasesWritten doubts the written property of the objects that may be the one it is
// written on because an array held one of the two: any name may lead to the same item.
func (a *Analyzer) heldAliasesWritten(p ast.PropertyFetch, s *scope) {
	fromArray := a.heldByArray(p.Object(), s)
	a.flow.arrayObjects = a.flow.arrayObjects || fromArray
	if !a.flow.arrayObjects || !s.mayReadProperty(p.Name().Span().Text(a.src.Text)) {
		return
	}
	reached, written := a.reachedByWrite(p, s, func(holder string) bool { return fromArray || s.heldByArray(holder) })
	for i, v := range s.vars.of(pathVariable) {
		if root, rest := splitLabel(v.name); !v.doubted && readsMember(rest) && !strings.Contains(rest, token.TextLeftParen) && reached(root, rest) {
			s.vars.edit(i).doubted, a.flow.doubts = true, true
		}
	}
	s.popAliasClass(written)
}

// mayReadProperty tells whether a path that is not doubted reads a property spelled so, or
// one that is named at run time.
func (s *scope) mayReadProperty(spelled string) bool {
	for _, v := range s.vars.of(pathVariable) {
		if !v.doubted && (strings.Contains(v.name, pathSeparator+token.TextVariablePrefix) || strings.Contains(v.name, spelled)) {
			return true
		}
	}
	return !lexer.IsLabelChar(spelled[0]) && s.vars.count(pathVariable) > 0
}

func (a *Analyzer) heldByArray(object ast.Expr, s *scope) bool {
	key, ok := a.stateKey(object)
	return ok && s.heldByArray(key) || !ok && object.Kind() == ast.KindArrayDimFetch
}

// heldByArray tells whether a key names an object that was read from an array and that no
// other name is known of.
func (s *scope) heldByArray(key string) bool {
	if !s.readFromArray(key) {
		return false
	}
	named := s.pushAliasesOf(key)
	defer s.popAliasClass(named)
	return !slices.ContainsFunc(named, func(o aliasedObject) bool { return o.certain && !s.readFromArray(o.key) })
}

func (s *scope) readFromArray(key string) bool {
	_, _, item := splitItem(key)
	return item || s.holdsBinding(key, boundByForeach)
}

// reachedByWrite tells which paths read the property that is written, on an object that
// holds tells of and that may be the written one.
func (a *Analyzer) reachedByWrite(p ast.PropertyFetch, s *scope, holds func(holder string) bool) (reached func(root, rest string) bool, written []aliasedObject) {
	spelled := p.Name().Span().Text(a.src.Text)
	a.quiet++
	object := a.expr(p.Object(), s)
	names := a.writtenNames(p.Name(), s)
	a.quiet--
	if key, ok := a.stateKey(p.Object()); ok {
		written = s.pushAliasesOf(key)
	}
	return func(root, rest string) bool {
		key := root + rest
		for at := len(root); at < len(key); {
			i := strings.Index(key[at:], pathSeparator)
			if i < 0 {
				return false
			}
			holder := key[:at+i]
			at += i + len(pathSeparator)
			label := propertyLabel(key[at:])
			at += len(label)
			if !a.mayNameSame(label, names, s) ||
				label == spelled && slices.ContainsFunc(written, func(w aliasedObject) bool { return w.certain && w.key == holder }) {
				continue
			}
			if held, ok := s.get(holder); holds(holder) && (!ok || a.mayBeSame(held.typ, object)) {
				return true
			}
		}
		return false
	}, written
}

func (a *Analyzer) writtenNames(name ast.Expr, s *scope) types.Type {
	if text, ok := codex.MemberName(name, a.src.Text); ok {
		return a.arena.StringLit(text)
	}
	return constantNames(a.expr(name, s))
}

func propertyLabel(text string) string {
	member, _ := strings.CutPrefix(text, token.TextVariablePrefix)
	label, _ := splitLabel(member)
	return text[:len(text)-len(member)+len(label)]
}

func (a *Analyzer) mayNameSame(label string, names types.Type, s *scope) bool {
	if names.IsNil() {
		return true
	}
	variable, dynamic := strings.CutPrefix(label, token.TextVariablePrefix)
	if !dynamic {
		return a.anyOf(names, func(name types.Type) bool { return name.Literal() == label })
	}
	held, ok := s.get(variable)
	if !ok {
		return true
	}
	read := constantNames(held.typ)
	return read.IsNil() || a.anyOf(names, func(name types.Type) bool {
		return a.anyOf(read, func(other types.Type) bool { return other.Literal() == name.Literal() })
	})
}

func (a *Analyzer) mayBeSame(l, r types.Type) bool {
	return l.IsNil() || r.IsNil() || !a.check.Disjoint(l, r)
}

// keepsState tells whether a call can change nothing but its arguments. What a body
// writes only to throw counts where the exception can be caught.
func (a *Analyzer) keepsState(d declared, args []argument) bool {
	if !d.ok {
		return false
	}
	m := d.member
	if pure, _ := a.purityOf(m, d.class); pure || a.meetsConditions(m, args) {
		return true
	}
	if a.cb.Builtin(m.File()) {
		return m.Flags()&symbols.Abstract == 0 && !a.runsGiven(d) && !a.givenCode(d, args)
	}
	if d.kind == FunctionCall {
		return m.Body()&codex.OnlyReads != 0 && a.keepsThrown(m.Body())
	}
	walk := &a.ownWalk
	walk.begin()
	walk.pending = append(walk.pending, ownCall{look: d.look, exact: d.receiver.Instance()})
	bodies, reads := walk.onlyReads(d.class)
	return reads && a.keepsThrown(bodies)
}

func (a *Analyzer) keepsThrown(bodies codex.BodyFlags) bool {
	return bodies&codex.WritesToThrow == 0 || bodies&codex.Catches == 0 && !a.catching()
}

func (a *Analyzer) runsGiven(d declared) bool {
	if d.kind == FunctionCall {
		return false
	}
	for _, name := range [...]string{token.TextTraversable, token.TextClosure, classReflector, classFiber} {
		if d.class.Extends(name) || strings.EqualFold(d.class.Name(), name) {
			return true
		}
	}
	return false
}

func (a *Analyzer) givenCode(d declared, args []argument) bool {
	for i, arg := range args {
		p, ok := memberParam(d.member, i, arg.name)
		if ok && a.anyOf(a.arena.Import(p.Type()), isCallable) &&
			!a.allOf(arg.typ, func(atom types.Type) bool {
				return isNull(atom) || pureCallable(atom) || a.namesPureFunction(atom, nil)
			}) {
			return true
		}
	}
	return false
}

// walkedByReference types an array whose values a callback took by reference,
// through which it can write any value.
func walkedByReference(c Call, arg int) (types.Type, bool) {
	if arg != iteratedArg || len(c.Args) <= iterationCallArg {
		return types.Type{}, false
	}
	callback, written := c.Args[iterationCallArg], c.Arena.Mixed(types.MixedAny)
	switch {
	case c.from.strict&StrictAliases != 0:
		if c.from.allOf(callback, c.from.takesValue) {
			return types.Type{}, false
		}
	case !c.from.anyOf(callback, c.from.takesReference):
		return types.Type{}, false
	default:
		written = c.Arena.UnresolvedMixed()
	}
	if left, known := c.from.leftBy(c.args[iterationCallArg], c.scope); known {
		written = left
	}
	if c.Callee.Name == functionArrayWalkRecursive {
		return c.from.withLeaves(c.Args[arg], written, 0), true
	}
	return c.from.eachArray(c.Args[arg], func(_ types.Type) types.Type { return written }), true
}

func (a *Analyzer) withLeaves(arrays, leaf types.Type, depth int) types.Type {
	return a.eachArray(arrays, func(value types.Type) types.Type {
		if depth == deepestLeaves || isUnknown(value) {
			return a.arena.Mixed(types.MixedAny)
		}
		written := a.arena.Never()
		for atom := range value.Atoms() {
			if isArray(atom) {
				written = a.arena.Union(written, a.withLeaves(atom, leaf, depth+1))
			} else {
				written = a.arena.Union(written, leaf)
			}
		}
		return written
	})
}

func (a *Analyzer) eachArray(t types.Type, revalue func(value types.Type) types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if !isArray(atom) {
			return atom, true
		}
		key, _ := a.keyValue(atom)
		return a.revalued(atom, key, revalue), true
	})
}

func (a *Analyzer) takesValue(callable types.Type) bool {
	callable, known := a.knownSignature(callable)
	return known && (callable.Len() == 0 || !callable.At(0).ByRef())
}

func (a *Analyzer) takesReference(callable types.Type) bool {
	callable, known := a.knownSignature(callable)
	return known && callable.Len() > 0 && callable.At(0).ByRef()
}

func (a *Analyzer) knownSignature(callable types.Type) (types.Type, bool) {
	if callable.Kind() != types.KindCallable {
		callable, _ = a.namedCallable(callable)
	}
	return callable, !callable.IsNil() && callable.HasSignature()
}

// onlyReads tells whether the pending calls and all they lead to only read, and what
// their bodies do together.
func (w *ownWalk) onlyReads(class codex.Class) (bodies codex.BodyFlags, reads bool) {
	for len(w.pending) > 0 {
		call := w.pending[len(w.pending)-1]
		w.pending = w.pending[:len(w.pending)-1]
		m := call.look.Member()
		if m.Body()&codex.OnlyReads == 0 || !call.exact && !runsExactly(declared{member: m, class: class}) {
			return bodies, false
		}
		if w.visited[m] == w.walk {
			continue
		}
		w.visited[m] = w.walk
		bodies |= m.Body()
		for name := range m.Calls() {
			called, ok := class.Method(name)
			if !ok {
				return bodies, false
			}
			w.pending = append(w.pending, ownCall{look: called, exact: call.exact})
		}
	}
	return bodies, true
}

func (a *Analyzer) orNext(sent types.Type) types.Type {
	if a.strict&StrictBuiltins == 0 || isUnknown(sent) {
		return sent
	}
	return a.arena.Union(sent, a.arena.Null())
}
