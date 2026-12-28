package analyzer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// UseKind tells what code does with the member or function that a Use names.
type UseKind uint8

const (
	// UseCall is a call that the code writes, by name or through a callable value.
	UseCall UseKind = iota
	// UseImplicitCall is a call that PHP makes without the code writing it: of a
	// method such as __toString(), __get(), offsetGet() or getIterator(), of a
	// property hook, or of the destructor of what is overwritten or unset.
	UseImplicitCall
	// UseCallable makes or hands on a callable, which may be called later.
	UseCallable
	// UseRead, UseWrite, UseTest and UseUnset are of a property: its value is read,
	// it is assigned, it is tested by isset(), empty() or ??, or it is unset.
	UseRead
	UseWrite
	UseTest
	UseUnset
	// UseConstant is of a class constant or an enum case.
	UseConstant
	useKinds

	// offsetCall is what an offset of an object was typed by, bodyThrows what leaves a body and
	// bodyThrowsKnown that nothing else does. Uses gives none of them.
	offsetCall
	bodyThrows
	bodyThrowsKnown
)

const (
	textUseCall         = "calls"
	textUseImplicitCall = "implicitly calls"
	textUseCallable     = "makes callable"
	textUseRead         = "reads"
	textUseWrite        = "writes"
	textUseTest         = "tests"
	textUseUnset        = "unsets"
	textUseConstant     = "fetches"
)

var useKindTexts = [useKinds]string{
	UseCall: textUseCall, UseImplicitCall: textUseImplicitCall, UseCallable: textUseCallable, UseRead: textUseRead,
	UseWrite: textUseWrite, UseTest: textUseTest, UseUnset: textUseUnset, UseConstant: textUseConstant,
}

func (k UseKind) String() string { return useKindTexts[k] }

// Use is one thing that a node of the code may do with a function, a method, a
// property or a constant. Class is the class it is found on, which may inherit it,
// and empty for a function. A property hook is named as PHP does, $name::get.
type Use struct {
	Kind        UseKind
	Class, Name string
}

// Known tells whether it is known what is used. A call or an access that is not
// known may run any code.
func (u Use) Known() bool { return u.Name != token.TextNone }

// Declarations is where a Use finds what it names. A codex.Codebase is one, and what
// session.Session.Read lends.
type Declarations interface {
	Class(name string) (codex.Class, bool)
	Function(name string) (codex.Member, bool)
}

// Declared is the declaration of a function or member, with the class or trait that
// declares it, which is none for a function.
type Declared struct {
	Class  codex.ClassLike
	Member codex.Member
}

// Declared gives the declaration of what is used: of a property for one of its hooks.
func (u Use) Declared(in Declarations) (Declared, bool) {
	if u.Class == token.TextNone {
		fn, ok := in.Function(u.Name)
		return Declared{Member: fn}, ok
	}
	k, ok := in.Class(u.Class)
	if !ok {
		return Declared{}, false
	}
	look, ok := u.member(k)
	if !ok {
		return Declared{}, false
	}
	return Declared{Class: look.Declaring(), Member: look.Member()}, true
}

func (u Use) member(k codex.Class) (codex.Lookup, bool) {
	switch u.Kind {
	case UseRead, UseWrite, UseTest, UseUnset:
		return k.Property(u.Name)
	case UseConstant:
		if look, ok := k.Case(u.Name); ok {
			return look, true
		}
		return k.Constant(u.Name)
	}
	if hook, ok := strings.CutPrefix(u.Name, token.TextVariablePrefix); ok {
		property, _, _ := strings.Cut(hook, token.TextDoubleColon)
		return k.Property(property)
	}
	return k.Method(u.Name)
}

var accessUses = [accesses]UseKind{accessRead: UseRead, accessWrite: UseWrite, accessTest: UseTest, accessUnset: UseUnset}

// Uses gives what running a node may call, access and fetch by itself, not what the
// nodes in it do: one Use for each class its object may have, and one that is not
// Known when there may be others. Of a method, a subclass may have its own, which
// codex.Codebase.Overrides lists. Code that never runs has none, nor does a trait that
// no analysed class uses. Destructors that run when variables go out of scope are left
// out, and so is what a builtin function does with a callable it is given.
func (r Result) Uses(n ast.NodeID) []Use {
	if r.inspection == nil {
		return nil
	}
	found, ok := r.inspection.called(n)
	if !ok {
		return nil
	}
	uses := make([]Use, 0, found.last-found.first)
	for _, c := range r.inspection.callees[found.first:found.last] {
		if c.kind >= useKinds {
			continue
		}
		uses = append(uses, Use{Kind: c.kind, Class: r.inspection.arena.TextAt(c.class), Name: r.inspection.arena.TextAt(c.name)})
	}
	return uses
}

// Throws gives the classes of what may leave a function, method, closure or hook, by the ID
// of its body: what it throws and what its calls declare, less what it catches. They are all
// only where nothing else runs that says not what it throws, such as a function without
// @throws or an access that may run a magic method. An Error that PHP raises itself for a
// value it does not take, such as a TypeError or the ArithmeticError of a negative shift,
// may be missing: Config.EnableProofRules reports those.
func (r Result) Throws(body ast.NodeID) (classes []string, all bool) {
	if r.inspection == nil {
		return nil, false
	}
	found, _ := r.inspection.called(body)
	open := false
	for _, c := range r.inspection.callees[found.first:found.last] {
		switch class := r.inspection.arena.TextAt(c.class); {
		case c.kind == bodyThrowsKnown:
			all = true
		case c.kind != bodyThrows:
		case class == token.TextNone:
			open = true
		default:
			classes = append(classes, class)
		}
	}
	return classes, all && !open
}

func (in *inspection) called(n ast.NodeID) (callRange, bool) {
	i, ok := slices.BinarySearchFunc(in.calls, n, func(c callRange, id ast.NodeID) int { return cmp.Compare(c.node, id) })
	if !ok {
		return callRange{}, false
	}
	return in.calls[i], true
}

// entersUse makes a node the one whose uses are noted.
func (a *Analyzer) entersUse(n ast.NodeID) (outer calleeSite) {
	outer = a.useSite
	if a.rec != nil {
		a.useSite = calleeSite{node: n, pass: a.rec.passes, user: a.rec.user}
	}
	return outer
}

func (a *Analyzer) leavesUse(outer calleeSite) { a.useSite = outer }

func (a *Analyzer) staticPropertyRead(k codex.Class, look codex.Lookup) {
	switch {
	case look.Member().Flags()&symbols.Static == 0:
	case a.undefinedRead == issetRead:
		a.noteUse(UseTest, k.Name(), look.Name())
	default:
		a.noteUse(UseRead, k.Name(), look.Name())
	}
}

func (a *Analyzer) noteUse(kind UseKind, class, name string) {
	if a.rec != nil {
		a.rec.sites = append(a.rec.sites, resolution{site: a.useSite, callee: Callee{Class: class, Name: name}, kind: kind})
	}
}

// noteUnnamed notes that an object is used of which it is not known what its class is.
func (a *Analyzer) noteUnnamed(kind UseKind, object types.Type) {
	if a.rec == nil || object.IsNil() {
		return
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.receivers(object, a.typeBuf)
	if slices.ContainsFunc(a.typeBuf[mark:], a.unnamedObject) {
		a.noteUnknown(kind)
	}
}

func (a *Analyzer) noteUnknown(kind UseKind) { a.noteUse(kind, token.TextNone, token.TextNone) }

// noteValueCalled notes what a value that is called may be.
func (a *Analyzer) noteValueCalled(kind UseKind, callable types.Type) {
	if a.rec == nil || callable.IsNil() {
		return
	}
	for atom := range callable.Atoms() {
		if d, ok := a.calleeOf(atom); ok {
			a.noteUse(kind, className(d.class), d.member.Name())
		} else if !isNull(atom) {
			a.noteUnknown(kind)
		}
	}
}

func hookName(hook hookKind, property string) string {
	name := token.TextHookGet
	if hook.accessor == codex.Setter {
		name = token.TextHookSet
	}
	return token.TextVariablePrefix + property + token.TextDoubleColon + name
}

// notesModified notes the properties that a node writes to, or to an item of which.
func (a *Analyzer) notesModified(n ast.Node) {
	if a.rec == nil {
		return
	}
	codex.WriteTargets(n, a.noteModified)
}

func (a *Analyzer) noteModified(target ast.Expr) {
	if a.rec == nil || target.IsNil() {
		return
	}
	if written := codex.OffsetsRemoved(target); isProperty(written) {
		a.rec.nodes[written.ID()].fact |= factModified
	}
}

// notesThrown notes what leaves a body that ends here.
func (a *Analyzer) notesThrown(body ast.NodeID, points []throwPoint) {
	if a.rec == nil {
		return
	}
	defer a.leavesUse(a.entersUse(body))
	if a.flow.anything {
		a.noteUnknown(bodyThrows)
	} else {
		a.noteUnknown(bodyThrowsKnown)
	}
	for _, p := range points {
		for atom := range p.typ.Atoms() {
			switch atom.Kind() {
			case types.KindNever:
			case types.KindNamed:
				a.noteUse(bodyThrows, atom.Class(), token.TextNone)
			default:
				a.noteUnknown(bodyThrows)
			}
		}
	}
}

// followsThrows tells whether to keep what each part of the code may throw.
func (a *Analyzer) followsThrows() bool {
	return a.rec != nil || a.enabled.intersects(throwPointCodes)
}

// addModified adds that what the node reads is written too, as by $x->list[] = 1 and $x->n++.
func (in *recorder) addModified(first uint32) {
	for _, c := range in.callees[first:] {
		if c.kind == UseRead {
			in.addCallee(resolution{callee: in.callee(c), kind: UseWrite}, first)
		}
	}
}

// tellsClass tells whether a value that new is given names a class, or one and its subclasses.
func (a *Analyzer) tellsClass(source types.Type) bool {
	_, literal := a.classObject(source)
	return literal || source.Kind() == types.KindNamed || source.Kind() == types.KindClassString && !source.Of().IsNil()
}

// writesCall tells whether a node is a call that something has to be found for.
// A class without a constructor needs none.
func (in *recorder) writesCall(n ast.NodeID) bool {
	switch in.tree.Node(n).Kind() {
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		return true
	}
	return false
}

// directUse tells how a node uses what resolving its call found. Which of the methods of
// ArrayAccess an offset runs is noted where PHP calls them.
func (in *recorder) directUse(n ast.NodeID) UseKind {
	node := in.tree.Node(n)
	switch {
	case node.Kind() == ast.KindArrayDimFetch:
		return offsetCall
	case ast.ArgsOf(node).CreatesClosure():
		return UseCallable
	}
	return UseCall
}
