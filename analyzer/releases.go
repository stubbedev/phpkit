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

// arrayFunctions is what the names of the builtins start with that only move items around:
// those that convert or compare them are known by name.
const arrayFunctions = "array_"

func everyVariable(string) bool { return true }

// notesReleased notes the destructors that may run when a body lets go of what it held: of
// its variables, and of what it made and was given by calls. It tells whether any other may.
// The scope at its end may hold more than its own variables.
func (a *Analyzer) notesReleased(body ast.Node, scopes int, s *scope, own func(name string) bool) (unknown bool) {
	if a.rec == nil {
		return false
	}
	destructed := a.rec.destructedIn(a.cb)
	if len(destructed.of) == 0 && destructed.all {
		return false
	}
	defer a.leavesUse(a.entersUse(body.ID()))
	released := releasedValues{a: a, destructed: destructed.of, seen: a.rec.released[:0]}
	defer func() { a.rec.released = released.seen }()
	for _, v := range s.vars.all() {
		if !v.path && v.name != token.TextThis && own(v.name) {
			released.add(v.typ)
		}
	}
	this := a.rec.name(token.TextThis)
	for _, scope := range a.rec.scopes[scopes:] {
		for _, e := range a.rec.vars[scope.vars.first:scope.vars.last] {
			if e.name() != this {
				released.addRecorded(e.typ)
			}
		}
	}
	given := body.ID()
	codex.WalkOwnCode(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindThrow:
			given = ast.Narrow[ast.Throw](n).Operand().ID()
		case ast.KindReturn:
			given = ast.Narrow[ast.Return](n).Value().ID()
		}
		if n.ID() == given {
			return true
		}
		switch n.Kind() {
		case ast.KindAssign, ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindNew:
			released.addRecorded(a.rec.nodes[n.ID()].typ)
		}
		return n.Kind() != ast.KindClosure && n.Kind() != ast.KindArrowFunction
	})
	if released.unknown {
		a.noteUnknown(UseRelease)
	}
	return released.unknown
}

// destructedClasses are the classes of the project that have a destructor, by the name of
// each class that an object of them is of too.
type destructedClasses struct {
	of         map[string][]codex.Class
	all, known bool
}

type destructedKey struct{}

func (in *recorder) destructedIn(cb *codex.Codebase) destructedClasses {
	if !in.destructed.known {
		classes, all := cb.Having(token.TextDestructor)
		of := cb.Derived(destructedKey{}, func() any { return byAncestor(classes) }).(map[string][]codex.Class)
		in.destructed = destructedClasses{of: of, all: all, known: true}
	}
	return in.destructed
}

func byAncestor(classes []codex.Class) map[string][]codex.Class {
	of := map[string][]codex.Class{}
	for _, k := range classes {
		of[k.Name()] = append(of[k.Name()], k)
		for ancestor := range k.Ancestors() {
			of[ancestor.Name()] = append(of[ancestor.Name()], k)
		}
	}
	return of
}

func (a *Analyzer) recordedScopes() int {
	if a.rec == nil {
		return 0
	}
	return len(a.rec.scopes)
}

type releasedValues struct {
	a          *Analyzer
	destructed map[string][]codex.Class
	seen       []types.ID
	unknown    bool
}

func (r *releasedValues) addRecorded(id types.ID) {
	if id != 0 && !slices.Contains(r.seen, id) {
		r.seen = append(r.seen, id)
		r.add(r.a.arena.Import(r.a.rec.arena.Type(id)))
	}
}

func (r *releasedValues) add(held types.Type) {
	if r.a.holdsNoObject(held) {
		return
	}
	for depth := 0; depth <= deepestLeaves && !held.IsNil(); depth++ {
		r.unknown = r.unknown || r.a.anyUnnamedObject(held)
		r.a.eachObject(held, r.object)
		held = r.a.itemTypes(held)
	}
}

// object notes the destructors that an object of the class or of a subclass may have, and
// whether it may hold others in its properties.
func (r *releasedValues) object(receiver types.Type, k codex.Class) {
	for _, class := range r.destructed[k.Name()] {
		if look, ok := class.Method(token.TextDestructor); ok {
			r.a.noteUse(UseRelease, class.Name(), look.Name())
			r.a.noteLeavingFrom(r.a.inheritedThrows(look))
		}
	}
	r.unknown = r.unknown || !receiver.Instance() && !r.a.cb.Final(k.Name()) || r.holdsObjects(k)
}

func (r *releasedValues) holdsObjects(k codex.Class) bool {
	if r.a.inheritsUnknown(k) || r.a.cb.Builtin(k.Decl().File()) {
		return true
	}
	for look := range k.Members() {
		if m := look.Member(); m.Kind() == symbols.Property && m.Flags()&symbols.Static == 0 && !r.a.holdsNoObject(look.Native(r.a.arena)) {
			return true
		}
	}
	return false
}

// notesAsked notes that a builtin may ask an object it is given for more than what the
// known conversions call.
func (a *Analyzer) notesAsked(d declared, args []argument) {
	if a.rec == nil || !d.ok || !a.cb.Builtin(d.member.File()) {
		return
	}
	name := d.member.Name()
	if d.kind == FunctionCall {
		if name == functionUnserialize {
			a.noteUnknown(UseImplicitCall)
			return
		}
		if _, converts := convertingFunctions[name]; converts || convertsItems(name) || strings.HasPrefix(name, arrayFunctions) || a.testsType(d.member) {
			return
		}
	}
	if pure, _ := a.purityOf(d.member, d.class); pure {
		return
	}
	for i, arg := range args {
		if p, ok := memberParam(d.member, i, arg.name); ok && a.takesCallable(p) {
			continue
		}
		if a.runsUnasked(arg.typ) {
			a.noteUnknown(UseImplicitCall)
			return
		}
	}
}
