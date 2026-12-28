package analyzer

import (
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// ownUseKind is what is asked about a method: which properties of its own object it
// writes, which it reads, or which of them a walk of its body may find assigned.
type ownUseKind uint8

const (
	propertiesWritten ownUseKind = iota
	propertiesRead
	onlyReading
	propertiesAssigned
)

// useAsk is what is asked about a method, and the one file whose bodies may be read to
// learn what it lends, if there is such a limit. With a view it is asked for all classes that
// inherit the method and have that in common, and the properties are the names of the methods
// of such a class that come to be called.
type useAsk struct {
	kind ownUseKind
	in   *codex.File
	view heirView
}

type methodUseKey struct {
	calleeKey
	useAsk
}

// methodUse is what a method and those it calls write or read, or what their bodies do
// if they only read. While the methods it calls are walked, lowest is the oldest method
// still walked that they reach.
type methodUse struct {
	ownUse
	bodies codex.BodyFlags
	lends  bool
	lowest int
}

func (w *methodUse) walked() bool { return w.lowest == missing }

type methodUses struct {
	places    map[methodUseKey]int
	found     []methodUse
	walking   []int
	inherited inheritedUses
}

func (w *methodUses) reset() {
	clear(w.places)
	clear(w.found)
	w.found = w.found[:0]
	w.inherited.reset()
}

func (w *ownUse) join(x ownUse) {
	if x.unknown {
		*w = ownUse{unknown: true}
		return
	}
	w.escapes = w.escapes || x.escapes
	if len(w.properties) == 0 {
		w.properties = slices.Clip(x.properties)
		return
	}
	w.properties = addNames(w.properties, slices.Values(x.properties))
}

// callsWrite adds what calls to methods of a class come to write.
func (a *Analyzer) callsWrite(class codex.Class, calls []ownCall, in *codex.File, own *ownUse) {
	for _, call := range calls {
		if own.unknown {
			return
		}
		look, ok := runBy(class, call.look)
		if !ok || !walkable(class, look) && !a.inheritedCode(look) {
			own.escapes = true
			continue
		}
		own.escapes = own.escapes || !call.exact && !runsExactly(declared{member: look.Member(), class: class})
		own.join(a.methodUses.found[a.useOf(class, look, useAsk{kind: propertiesWritten, in: in})].ownUse)
	}
}

// methodRunFrom gives the method that runs when the body of another calls one of its own
// object: __call() where the class has none of that name, or only a documented one.
func (a *Analyzer) methodRunFrom(class codex.Class, caller codex.Lookup, name string) (codex.Lookup, bool) {
	if look, ok := a.methodCalledFrom(class, caller, name); ok {
		return runBy(class, look)
	}
	return class.Method(token.TextCall)
}

// methodCalledFrom gives the method of the name that the body of another reaches on its own
// object: a private one of the class that has the body comes first.
func (a *Analyzer) methodCalledFrom(class codex.Class, caller codex.Lookup, name string) (codex.Lookup, bool) {
	return reachedFrom(a.classWithBody(class, caller), class, name, codex.Class.Method).Method(name)
}

// classWithBody gives the one of a class and its ancestors that a method comes from, itself or
// by a trait.
func (a *Analyzer) classWithBody(class codex.Class, look codex.Lookup) codex.Class {
	for k, ok := class, true; ok; k, ok = a.cb.Class(k.Decl().Parent()) {
		if ownCode(k, look) {
			return k
		}
	}
	return class
}

// inheritedCode tells whether the body of a method that a class inherits, which cannot
// write the private properties of that class, is followed to the methods it calls.
func (a *Analyzer) inheritedCode(look codex.Lookup) bool {
	m := look.Member()
	return m.Flags()&symbols.Abstract == 0 && m.Origin() != codex.PseudoMethod && !a.cb.Builtin(m.File()) && a.analysed(m.File().Path())
}

func runBy(class codex.Class, look codex.Lookup) (codex.Lookup, bool) {
	if look.Member().Origin() != codex.PseudoMethod {
		return look, true
	}
	return class.Method(token.TextCall)
}

func walkable(class codex.Class, look codex.Lookup) bool {
	m := look.Member()
	return ownCode(class, look) && m.Flags()&symbols.Abstract == 0 && m.Origin() != codex.PseudoMethod
}

func (a *Analyzer) useOf(class codex.Class, look codex.Lookup, ask useAsk) int {
	w, m := &a.methodUses, look.Member()
	key := methodUseKey{class: class.Name(), member: m, useAsk: ask}
	if ask.view != noView {
		key.class = token.TextNone
	}
	if at, ok := w.places[key]; ok {
		if w.found[at].lends {
			a.readsTwin(class.Decl().File())
		}
		return at
	}
	at, depth := len(w.found), len(w.walking)
	w.places[key], w.found, w.walking = at, append(w.found, methodUse{}), append(w.walking, at)
	own, body := methodUse{lowest: depth}, m.Body(a)
	calls, shared := body.Calls(), false
	switch ask.kind {
	case propertiesWritten:
		if !ownCode(class, look) {
			own.escapes = true
			if calls, shared = a.sharedUse(class, look, ask, &own); !shared {
				calls = a.callsAndAccesses(class, look, ask.in)
			}
			break
		}
		calls = a.callsAndAccesses(class, look, ask.in)
		own.lends = body.LendsProperties()
		own.bodyWrites(a, class, look, func(k codex.Class, method codex.Lookup) calleeWrites {
			if ask.in != nil && method.Member().File() != ask.in {
				return calleeWrites{unnamed: true}
			}
			return a.calleeWritesOf(k, method)
		})
		own.escapes = own.escapes || body.Flags()&codex.RunsOutside != 0
	case propertiesRead:
		own.lends = true
		own.ownUse = a.bodyReads(class, look)
	case onlyReading:
		if !ownCode(class, look) {
			if calls, shared = a.sharedUse(class, look, ask, &own); shared {
				break
			}
			calls = body.Calls()
		}
		own.unknown, own.bodies = body.Flags()&codex.OnlyReads == 0, body.Flags()
	case propertiesAssigned:
		calls = body.CallsAnywhere()
		own.lends = body.LendsProperties()
		own.bodyWrites(a, class, look, a.calleeWritesOf)
		own.properties = addNames(own.properties, body.LambdaWrites())
		own.unknown = own.unknown || body.Flags()&codex.WritesUnnamed != 0
	}
	w.found[at] = own
	for name := range calls {
		if own.unknown {
			break
		}
		if ask.view != noView {
			if replaced, ok := a.replacedCall(class, look, name, ask.view); ok {
				own.properties = addName(own.properties, replaced)
				w.found[at] = own
				continue
			}
		}
		called, ok := a.calledBy(class, look, name, shared)
		if ask.kind == propertiesAssigned && ok && !walkable(class, called) {
			continue
		}
		if !ok || ask.kind != onlyReading && !walkable(class, called) && (ask.kind != propertiesWritten || !a.inheritedCode(called)) {
			own.escapes, own.unknown = true, ask.kind != propertiesWritten
			continue
		}
		own.escapes = own.escapes || !runsExactly(declared{member: called.Member(), class: class})
		next := &w.found[a.useOf(class, called, ask)]
		if !next.walked() {
			own.lowest = min(own.lowest, next.lowest)
		}
		own.lends = own.lends || next.lends
		own.bodies |= next.bodies
		own.join(next.ownUse)
		w.found[at] = own
	}
	w.found[at] = own
	if own.lowest < depth {
		return at
	}
	own.lowest = missing
	for _, together := range w.walking[depth:] {
		w.found[together] = own
	}
	w.walking = w.walking[:depth]
	return at
}

// calledBy gives the method that runs for a call: of the class itself where its inherited
// code was followed for all classes alike.
func (a *Analyzer) calledBy(class codex.Class, look codex.Lookup, name string, shared bool) (codex.Lookup, bool) {
	if !shared {
		return a.methodRunFrom(class, look, name)
	}
	if look, ok := class.Method(name); ok {
		return runBy(class, look)
	}
	return class.Method(token.TextCall)
}

// callsAndAccesses names the methods of its own object that a method calls, also by the
// name of its class, and __set() and __get() where it writes or may read a property that
// the class does not declare.
func (a *Analyzer) callsAndAccesses(class codex.Class, look codex.Lookup, in *codex.File) iter.Seq[string] {
	body := look.Member().Body(a)
	sets, gets := a.writesThrough(class, token.TextSet), a.writesThrough(class, token.TextGet)
	var named []string
	if body.Flags()&codex.CallsNamedClass != 0 && a.mayNameOwnClass(class, look) && (in == nil || in == look.Member().File()) {
		named = a.calleeWritesAnalysed(class, look).named
	}
	if !sets && !gets && len(named) == 0 {
		return body.Calls()
	}
	return func(yield func(string) bool) {
		for name := range body.Calls() {
			if !yield(name) {
				return
			}
		}
		for _, name := range named {
			if !yield(name) {
				return
			}
		}
		if sets && writesUndeclared(class, body) && !yield(token.TextSet) {
			return
		}
		if gets && a.bodyReads(class, look).unknown {
			yield(token.TextGet)
		}
	}
}

// mayNameOwnClass tells whether a method can name the class of its object other than as
// the class that declares it.
func (a *Analyzer) mayNameOwnClass(class codex.Class, look codex.Lookup) bool {
	return !strings.EqualFold(look.Declaring().Name(), class.Name()) || a.cb.HasAliases()
}

func (a *Analyzer) writesThrough(class codex.Class, handler string) bool {
	look, ok := class.Method(handler)
	return ok && (walkable(class, look) || a.inheritedCode(look)) && a.methodUses.found[a.useOf(class, look, useAsk{kind: onlyReading})].unknown
}

func writesUndeclared(class codex.Class, body codex.Body) bool {
	for name := range body.Writes() {
		if _, ok := class.Property(name); !ok {
			return true
		}
	}
	return false
}

// bodyReads gives the properties a body names. They are not known when it reaches its
// object in a way that does not name them.
func (a *Analyzer) bodyReads(class codex.Class, look codex.Lookup) ownUse {
	m := look.Member()
	if m.Body(a).Flags()&codex.WritesUnnamed != 0 || !a.followable(m.File()) {
		return ownUse{unknown: true}
	}
	site, ok := a.methodSite(class, look)
	if !ok {
		return ownUse{unknown: true}
	}
	var own ownUse
	codex.WalkOwnCode(site.body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindPropertyFetch:
			if fetch := ast.Narrow[ast.PropertyFetch](n); codex.IsThis(fetch.Object(), site.src.Text) {
				name, named := codex.PropertyName(fetch, site.src.Text)
				own.unknown = !named || !storedIn(class, name)
				own.properties = addName(own.properties, name)
			}
		case ast.KindStaticCall:
			own.unknown = a.callsAncestorMethod(site, ast.Narrow[ast.StaticCall](n))
		}
		return !own.unknown
	})
	return own
}

// storedIn tells whether reading the property runs no code.
func storedIn(class codex.Class, property string) bool {
	look, ok := class.Property(property)
	return ok && look.Member().Stated()&codex.HookedProperty == 0
}

// readsAny tells whether a method is known to read one of the properties.
func (a *Analyzer) readsAny(class codex.Class, method string, properties []string) bool {
	look, ok := class.Method(method)
	if !ok || !walkable(class, look) {
		return false
	}
	read := a.methodUses.found[a.useOf(class, look, useAsk{kind: propertiesRead})]
	return !read.unknown && slices.ContainsFunc(read.properties, func(p string) bool { return slices.Contains(properties, p) })
}

// assignsNothing tells whether walking a method and those it calls is known to find no
// property of $this assigned.
func (a *Analyzer) assignsNothing(class codex.Class, look codex.Lookup) bool {
	assigned := a.methodUses.found[a.useOf(class, look, useAsk{kind: propertiesAssigned})]
	return !assigned.unknown && len(assigned.properties) == 0
}
