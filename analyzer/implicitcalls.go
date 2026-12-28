package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	methodOffsetExists      = "offsetExists"
	methodOffsetUnset       = "offsetUnset"
	methodGetIterator       = "getIterator"
	methodJSONSerialize     = "jsonSerialize"
	methodRewind            = "rewind"
	methodValid             = "valid"
	methodNext              = "next"
	functionSerialize       = "serialize"
	functionFilePutContents = "file_put_contents"
)

var writtenFrom = map[string]int{
	functionVsprintf: secondArg, functionVprintf: secondArg, functionVfprintf: thirdArg, functionStrval: firstArg, functionFputcsv: secondArg, functionFilePutContents: secondArg,
}

type accessed uint8

const (
	accessRead accessed = iota
	accessWrite
	accessTest
	accessUnset
	accesses
)

var (
	propertyMethods = [accesses]string{accessRead: token.TextGet, accessWrite: token.TextSet, accessTest: token.TextIssetMethod, accessUnset: token.TextUnsetMethod}
	offsetMethods   = [accesses]string{accessRead: methodOffsetGet, accessWrite: methodOffsetSet, accessTest: methodOffsetExists, accessUnset: methodOffsetUnset}
)

var accessHooks = [accesses]hookKind{accessRead: getHook, accessWrite: setHook, accessTest: getHook}

var iteratorMethods = [...]string{methodRewind, methodValid, methodCurrent, methodNext}

// implicitWrite is what a method or a hook that PHP called writes on its object.
type implicitWrite struct {
	on    types.Type
	class codex.Class
	by    string
	own   ownUse
}

type conversion struct {
	method string
	within bool
}

var convertingFunctions = map[string]conversion{
	functionCount: {method: functionCount}, functionSizeof: {method: functionCount},
	functionJSONEncode: {method: methodJSONSerialize, within: true}, functionSerialize: {method: token.TextSerializeMethod, within: true},
	functionPrintR: {method: token.TextDebugInfo, within: true}, functionVarDump: {method: token.TextDebugInfo, within: true},
}

func (a *Analyzer) implicitCalls(e ast.Expr, mark int, s *scope) {
	a.notesModified(e.Node())
	if array, ok := ast.As[ast.Array](e); ok {
		a.spreadRuns(array, mark, s)
	}
	switch e.Kind() {
	case ast.KindPropertyFetch, ast.KindArrayDimFetch:
		a.readRuns(e, mark, s)
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](e)
		if codex.Destructured(as.Target()).Len() > 0 {
			a.methodRuns(a.heldOperand(as.Value(), mark, s), methodOffsetGet, as.Value().Span())
		}
		a.accessRuns(as.Target(), accessWrite, mark, s)
	case ast.KindPostfix, ast.KindUnary:
		if operand, _, steps := stepped(e); steps {
			a.accessRuns(operand, accessWrite, mark, s)
		}
	case ast.KindClone:
		if operand := ast.Narrow[ast.Clone](e).Operand(); !operand.IsNil() {
			a.methodRuns(a.heldOperand(operand, mark, s), token.TextCloneMethod, e.Span())
		}
	case ast.KindBinary:
		a.comparisonRuns(ast.Narrow[ast.Binary](e), mark, s)
	case ast.KindYieldFrom:
		operand := ast.Narrow[ast.YieldFrom](e).Operand()
		a.traversalRuns(a.heldOperand(operand, mark, s), false, operand.Span())
	}
}

// followsImplicitCalls tells whether to look for what PHP calls unasked.
func (a *Analyzer) followsImplicitCalls() bool { return a.rec != nil || a.mattersImplicitly() }

// mattersImplicitly tells whether what PHP calls unasked changes anything: by what it
// throws, or for what is known here of a property or of a variable that other code may write.
func (a *Analyzer) mattersImplicitly() bool {
	return a.within != nil && a.within.vars.count(pathVariable) > 0 || a.forgetsRan() || a.reports(codes(UncaughtError))
}

func (a *Analyzer) entersWithin(s *scope) (outer *scope) {
	outer, a.within = a.within, s
	return outer
}

func (a *Analyzer) forgetsAliases() bool { return a.strict&StrictAliases != 0 }

// forgetsRan tells whether anything is forgotten or doubted once any other code ran.
func (a *Analyzer) forgetsRan() bool {
	return a.forgetsAliases() || a.asksForeign(a.within)
}

// implicitlyRun notes what a method that PHP calls without being told may do:
// throw, and change what is known of properties.
func (a *Analyzer) implicitlyRun(d declared, at ast.Span) {
	if a.reports(codes(UncaughtError)) && !a.cb.Builtin(d.member.File()) {
		a.declaredThrows(a.inheritedThrows(d.look), at)
	}
	a.implicitlyWrites(d)
}

func (a *Analyzer) implicitlyWrites(d declared) {
	a.noteUse(UseImplicitCall, d.class.Name(), d.look.Name())
	a.noteLeavingFrom(a.inheritedThrows(d.look))
	a.writesOnObject(d)
}

// writesOnObject notes what a method writes that is called on the object without its name.
func (a *Analyzer) writesOnObject(d declared) {
	if !a.mattersImplicitly() {
		return
	}
	if a.forgetsRan() {
		a.ranImplicitly = a.ranImplicitly || !a.keepsState(d, nil)
		a.foreign.implicitly = a.foreign.implicitly || a.asksForeign(a.within) && a.runsForeign(d, nil)
	}
	if a.forgetsAliases() {
		return
	}
	if a.cb.Builtin(d.member.File()) {
		return
	}
	var own ownUse
	a.callsWrite(d.class, []ownCall{{look: d.look, exact: true}}, a.file, &own)
	a.implicitlyWritten(implicitWrite{on: d.receiver, class: d.class, by: d.look.Name(), own: own})
}

// anyImplicitly notes whether PHP called code of which nothing is known.
func (a *Analyzer) anyImplicitly(ran bool) {
	a.ranImplicitly, a.foreign.implicitly = a.ranImplicitly || ran, a.foreign.implicitly || ran
}

func (a *Analyzer) implicitlyWritten(w implicitWrite) {
	if !w.own.unknown && len(w.own.properties) > 0 {
		a.implicitWrites = append(a.implicitWrites, w)
	}
}

// implicitlyRan forgets what the methods that PHP called may have changed. Without
// StrictAliases it only doubts what they are known to write on the objects named in
// the code that made PHP call them.
func (a *Analyzer) implicitlyRan(s *scope, within ast.Node) {
	if a.foreign.implicitly {
		a.foreign.implicitly = false
		a.foreignRan(s)
	}
	if a.ranImplicitly {
		a.ranImplicitly = false
		a.stateWrittenOutside(s)
	}
	if len(a.implicitWrites) == 0 {
		return
	}
	ast.Walk(within, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction, ast.KindClassDecl:
			return false
		}
		if e, ok := ast.As[ast.Expr](n); ok {
			a.implicitWritesOn(e, s)
		}
		return true
	})
	clear(a.implicitWrites)
	a.implicitWrites = a.implicitWrites[:0]
}

func (a *Analyzer) implicitWritesOn(object ast.Expr, s *scope) {
	key, ok := a.stateKey(object)
	if !ok {
		return
	}
	held, ok := s.get(key)
	if !ok {
		return
	}
	for _, w := range a.implicitWrites {
		if !a.check.Disjoint(held.typ, w.on) {
			a.doubtWrites(key, a.touchedBy(w.class, w.by, w.own), s)
		}
	}
}

func destructor(m codex.Member) bool {
	return m.Kind() == symbols.Method && token.EqualFoldASCII(m.Name(), token.TextDestructor)
}

func (a *Analyzer) destructorThrows(k codex.Class, at ast.Span) {
	if look, ok := k.Method(token.TextDestructor); ok && a.reports(codes(UncaughtError)) {
		a.knownThrows(a.inheritedThrows(look), at)
	}
}

// releasedRuns follows the destructors of what a variable, a property or an item held
// before it is written or unset.
func (a *Analyzer) releasedRuns(target ast.Expr, s *scope) {
	a.followedRelease(target, s)
	if a.rec == nil && !a.forgetsRan() {
		return
	}
	held := a.releasedValue(target, s)
	switch {
	case held.IsNil():
		if key, ok := a.stateKey(target); ok && a.rec != nil {
			if _, ok := s.get(key); ok {
				a.notesDestroyed(held)
			}
		}
	case !a.allOf(held, isScalar):
		a.destroys(held)
		a.unknownDestroyed(held)
	}
}

// notesDestroyed notes the destructors that run where a value is written over or unset.
func (a *Analyzer) notesDestroyed(held types.Type) {
	if a.rec == nil || a.destructed().none() {
		return
	}
	released := releasedValues{a: a, kind: UseImplicitCall}
	if released.add(held); released.unknown {
		a.noteUnknown(UseImplicitCall)
		a.noteAnythingLeaving()
	}
}

// releasedValue is what is known of a value without evaluating the code that names it.
func (a *Analyzer) releasedValue(target ast.Expr, s *scope) types.Type {
	if key, ok := a.stateKey(target); ok {
		if held, ok := s.get(key); ok {
			return held.typ
		}
	}
	switch target.Kind() {
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](target)
		if d.Dim().IsNil() {
			return types.Type{}
		}
		if array := a.releasedValue(d.Array(), s); !array.IsNil() {
			return a.releasedItem(array, d.Dim())
		}
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](target)
		if name, named := codex.PropertyName(p, a.src.Text); named {
			return a.propertyOfEach(a.releasedValue(p.Object(), s), name)
		}
	}
	return types.Type{}
}

// releasedItem gives what an array holds under an offset: null where nothing is there.
func (a *Analyzer) releasedItem(array types.Type, dim ast.Expr) types.Type {
	key, literal := a.literalOffset(dim)
	if !literal {
		return a.itemTypes(array)
	}
	arrays := a.filter(array, isArray)
	if arrays.Kind() == types.KindNever {
		return types.Type{}
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for atom := range arrays.Atoms() {
		item, ok := a.arrayElement(atom, key)
		if !ok {
			item = a.arena.Null()
		}
		a.typeBuf = append(a.typeBuf, item)
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func (a *Analyzer) destroys(held types.Type) {
	for depth := 0; depth <= deepestLeaves && a.carriesObject(held, depth); depth++ {
		a.eachDeclared(held, token.TextDestructor, a.implicitlyWrites)
		held = a.itemTypes(held)
	}
}

// unknownDestroyed notes that a value which is let go may be or hold an object of a class that
// is not known, whose destructor may do anything. Of code that is followed followedRelease
// tells this.
func (a *Analyzer) unknownDestroyed(held types.Type) {
	a.notesDestroyed(held)
	if !a.fn.foreign && a.asksForeign(a.within) {
		a.foreign.implicitly = a.foreign.implicitly || a.holdsUnnamed(held, 0)
	}
}

// holdsUnnamed tells whether a value may be an object of a class that is not known, or an array
// or an object that holds one.
func (a *Analyzer) holdsUnnamed(t types.Type, depth int) bool {
	if a.anyUnnamedObject(t) || a.anyOf(t, a.reachesUnnamed) {
		return true
	}
	if depth == deepestLeaves {
		return false
	}
	for atom := range t.Atoms() {
		if !isArray(atom) {
			continue
		}
		if atom.Kind() != types.KindShape || atom.Unsealed() {
			if a.holdsUnnamed(a.orMixed(atom.Value()), depth+1) {
				return true
			}
		}
		if atom.Kind() != types.KindShape {
			continue
		}
		for item := range atom.Elems() {
			if a.holdsUnnamed(item.Value(), depth+1) {
				return true
			}
		}
	}
	return false
}

func isTraversable(atom types.Type) bool {
	return atom.Kind() == types.KindIterable || atom.Kind() == types.KindNamed && strings.EqualFold(atom.Class(), token.TextTraversable)
}

func (a *Analyzer) spreadRuns(array ast.Array, mark int, s *scope) {
	evaluated := a.evaluationsInTurn(mark)
	for _, item := range array.Items().All() {
		if !item.IsNil() && item.Unpack() {
			spread := a.heldAmong(item.Value(), evaluated, s)
			a.traversalRuns(spread, false, item.Span())
			a.traversedWhole(item.Value(), spread, s)
		}
	}
}

func (a *Analyzer) heldOperand(e ast.Expr, mark int, s *scope) types.Type {
	return a.heldAmong(e, func(e ast.Expr) (evaluation, bool) { return a.evaluation(e, mark) }, s)
}

func (a *Analyzer) heldAmong(e ast.Expr, evaluated func(ast.Expr) (evaluation, bool), s *scope) types.Type {
	if ev, ok := evaluated(e); ok {
		return a.followedType(ev)
	}
	if v, ok := ast.As[ast.Variable](e); ok {
		held, _ := s.get(ast.VariableName(a.src.Text, v))
		return held.typ
	}
	return types.Type{}
}

func (a *Analyzer) readRuns(e ast.Expr, mark int, s *scope) {
	switch whole := e.ID() == a.testedWhole; {
	case a.undefinedRead == issetRead && whole:
		a.accessRuns(e, accessTest, mark, s)
	case a.undefinedRead == issetRead:
		a.accessRuns(e, accessTest, mark, s)
		a.accessRuns(e, accessRead, mark, s)
	case a.undefinedRead.unsets() && whole:
		a.accessRuns(e, accessUnset, mark, s)
	default:
		a.accessRuns(e, accessRead, mark, s)
	}
}

func (a *Analyzer) accessRuns(e ast.Expr, by accessed, mark int, s *scope) {
	if !a.followsImplicitCalls() {
		return
	}
	defer a.leavesUse(a.entersUse(e.ID()))
	switch e.Kind() {
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](e)
		a.propertyRuns(p, a.heldOperand(p.Object(), mark, s), by)
	case ast.KindArrayDimFetch:
		a.methodRuns(a.heldOperand(ast.Narrow[ast.ArrayDimFetch](e).Array(), mark, s), offsetMethods[by], e.Span())
	}
}

func (a *Analyzer) propertyRuns(p ast.PropertyFetch, object types.Type, by accessed) {
	method := propertyMethods[by]
	if codex.IsThis(p.Object(), a.src.Text) && a.fn.inClass && strings.EqualFold(a.fn.subject.name, method) {
		return
	}
	name, named := codex.PropertyName(p, a.src.Text)
	if !named {
		a.noteUnknown(accessUses[by])
	} else {
		a.noteUnnamed(accessUses[by], object)
	}
	a.unknownRuns(object)
	a.eachObject(object, func(receiver types.Type, k codex.Class) {
		k = a.reachedOn(k, name, codex.Class.Property)
		held, ok := k.Property(name)
		if named && ok && a.visible(visibilityQuery{receiver: k, owner: held.Declaring(), kind: symbols.Property, name: name}, held.Visibility()) {
			a.noteUse(accessUses[by], k.Name(), held.Name())
			a.hookWrites(declaredOn(receiver, k, held), accessHooks[by])
			a.unsetRuns(receiver, k, name, method)
		} else if look, ok := k.Method(method); ok {
			a.implicitlyRun(declaredOn(receiver, k, look), p.Span())
		}
	})
}

// unsetRuns notes the method that PHP calls for a declared property once it is unset.
func (a *Analyzer) unsetRuns(receiver types.Type, k codex.Class, name, method string) {
	if !a.asksForeign(a.within) || !a.cb.MayBeUnset(k.Name(), name) {
		return
	}
	if look, ok := k.Method(method); ok {
		a.implicitlyWrites(declaredOn(receiver, k, look))
	}
	a.foreign.implicitly = a.foreign.implicitly || a.accessedBeneath(receiver, k)
}

// accessedBeneath tells whether an object may be of a subclass which has a method that PHP
// calls for a property that is unset.
func (a *Analyzer) accessedBeneath(receiver types.Type, k codex.Class) bool {
	return !receiver.Instance() && !a.cb.Final(k.Name()) && a.cb.SubclassAccesses(k.Name())
}

func (a *Analyzer) unnamedRuns(object types.Type, name, method string, at ast.Span) {
	if !a.reports(codes(UncaughtError)) {
		return
	}
	a.eachMethod(object, method, func(k codex.Class, look codex.Lookup) {
		if _, ok := k.Method(name); !ok {
			a.declaredThrows(a.inheritedThrows(look), at)
		}
	})
}

func (a *Analyzer) unnamedStaticRuns(k codex.Class, onThis bool, name string, at ast.Span) {
	a.unnamedRuns(a.arena.Named(k.Name(), types.Exact), name, magicCalls[unnamedStaticKind(k, onThis)], at)
}

func unnamedStaticKind(k codex.Class, onThis bool) CallKind {
	if _, ok := k.Method(magicCalls[MethodCall]); ok && onThis {
		return MethodCall
	}
	return StaticCall
}

// unnamedStaticWrites forgets what the handler of a static call of no method may write.
func (a *Analyzer) unnamedStaticWrites(k codex.Class, onThis bool, s *scope) {
	kind := unnamedStaticKind(k, onThis)
	switch look, ok := k.Method(magicCalls[kind]); {
	case !ok:
	case kind == MethodCall:
		a.unknownMethodCalled(s)
	default:
		a.staticStateWritten(k, look, s)
	}
}

func (a *Analyzer) methodRuns(object types.Type, method string, at ast.Span) {
	if a.followsImplicitCalls() {
		a.unknownRuns(object)
		a.eachDeclared(object, method, func(d declared) { a.implicitlyRun(d, at) })
	}
}

func (a *Analyzer) eachMethod(object types.Type, method string, visit func(k codex.Class, look codex.Lookup)) {
	a.eachReceived(object, method, func(k codex.Class, look codex.Lookup) {
		if !a.cb.Builtin(look.Member().File()) {
			visit(k, look)
		}
	})
}

func (a *Analyzer) eachReceived(object types.Type, method string, visit func(k codex.Class, look codex.Lookup)) {
	a.eachDeclared(object, method, func(d declared) { visit(d.class, d.look) })
}

func (a *Analyzer) eachDeclared(object types.Type, method string, visit func(d declared)) {
	a.eachObject(object, func(receiver types.Type, k codex.Class) {
		k = a.reachedOn(k, method, codex.Class.Method)
		if look, ok := k.Method(method); ok {
			visit(declaredOn(receiver, k, look))
		}
	})
}

func declaredOn(receiver types.Type, k codex.Class, look codex.Lookup) declared {
	return declared{member: look.Member(), look: look, class: k, receiver: receiver, kind: MethodCall, ok: true}
}

func (a *Analyzer) eachObject(object types.Type, visit func(receiver types.Type, k codex.Class)) {
	if object.IsNil() {
		return
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.receivers(object, a.typeBuf)
	for _, atom := range a.typeBuf[mark:] {
		if isIntersection(atom) {
			for part := range atom.Elems() {
				a.eachObject(part, visit)
			}
			continue
		}
		if atom.Kind() != types.KindNamed {
			continue
		}
		if k, ok := a.classNamed(atom.Class()); ok {
			visit(atom, k)
		}
	}
}

func (a *Analyzer) traversalRuns(iterated types.Type, keyed bool, at ast.Span) {
	if iterated.IsNil() || !a.followsImplicitCalls() {
		return
	}
	iterator := iterated
	a.eachDeclared(iterated, methodGetIterator, func(d declared) {
		a.implicitlyRun(d, at)
		if !a.cb.Builtin(d.member.File()) {
			iterator = a.expand(a.arena.Import(d.member.Type()))
		}
	})
	for _, method := range iteratorMethods {
		a.methodRuns(iterator, method, at)
	}
	if keyed {
		a.methodRuns(iterator, methodKey, at)
	}
}

func (a *Analyzer) comparisonRuns(b ast.Binary, mark int, s *scope) {
	if op := b.Op(); !comparisonOperators[op] && op != token.IsEqual && op != token.IsNotEqual {
		return
	}
	a.comparedRuns(a.heldOperand(b.Left(), mark, s), a.heldOperand(b.Right(), mark, s), b.Span())
}

func (a *Analyzer) comparedRuns(l, r types.Type, at ast.Span) {
	if !a.followsImplicitCalls() || !a.mayHoldObject(l) && !a.mayHoldObject(r) {
		return
	}
	for depth := 0; depth <= deepestLeaves && !l.IsNil() && !r.IsNil(); depth++ {
		for _, pair := range [...][2]types.Type{{l, r}, {r, l}} {
			if a.anyOf(pair[0], stringLike) || a.anyUnnamedObject(pair[0]) {
				a.methodRuns(pair[1], token.TextToString, at)
			}
		}
		l, r = a.itemTypes(l), a.itemTypes(r)
	}
}

func (a *Analyzer) textRuns(accepted, given types.Type, at ast.Span) {
	if given.IsNil() || accepted.IsNil() || !a.followsImplicitCalls() {
		return
	}
	for atom := range given.Atoms() {
		if (atom.Kind() == types.KindNamed || a.unnamedObject(atom)) && a.anyOf(accepted, isPlainString) && !a.check.Contains(accepted, atom) {
			a.conversionRuns(atom, at)
		}
	}
}

// itemsFound is what itemTypes found last.
type itemsFound struct{ of, items types.Type }

func (a *Analyzer) itemTypes(t types.Type) types.Type {
	if a.lastItems.of == t {
		return a.lastItems.items
	}
	var items types.Type
	if arrays := a.filter(t, isArray); arrays.Kind() != types.KindNever {
		items = a.iteratedValue(arrays)
	}
	a.lastItems = itemsFound{of: t, items: items}
	return items
}

// convertsItems tells whether a function compares or casts the items it is given,
// which calls __toString().
func convertsItems(function string) bool {
	_, compares := comparedValuesOf[function]
	_, casts := castedArgumentsOf[function]
	_, mayCast := moreCastedArgumentsOf[function]
	return compares || casts || mayCast
}

// reachesObject tells whether a value may be an object or hold one in an array.
func (a *Analyzer) reachesObject(t types.Type) bool {
	for depth := 0; depth <= deepestLeaves && !t.IsNil(); depth++ {
		if !a.allOf(t, cannotHoldObject) {
			return true
		}
		t = a.itemTypes(t)
	}
	return !t.IsNil()
}

// hookWrites notes that a hook of a property runs that may change what is known of
// others. The hook runs for nothing but the property it belongs to.
func (a *Analyzer) hookWrites(d declared, hook hookKind) {
	if d.member.Stated()&hook.declared == 0 || a.fn.hooked == d.member.Name() {
		return
	}
	a.noteUse(UseImplicitCall, d.class.Name(), hookName(hook, d.look.Name()))
	a.noteLeavingFrom(hook.of(d.member))
	if !a.mattersImplicitly() {
		return
	}
	ran := a.hookRan(hook.of(d.member))
	if a.forgetsRan() {
		a.anyImplicitly(!d.receiver.Instance() && overridable(d.look) || !ran.plainly)
	}
	if a.forgetsAliases() {
		return
	}
	a.implicitlyWritten(implicitWrite{on: d.receiver, class: d.class, by: d.look.Name(), own: ownUse{properties: ran.writes}})
}

// ranHook is what running the body of a hook does.
type ranHook struct {
	// plainly tells that it only reads, and asks no value for more than what it is.
	plainly bool
	writes  []string
}

func (a *Analyzer) hookRan(hook codex.Code) ranHook {
	if ran, known := a.ranHooks[hook]; known {
		return ran
	}
	var ran ranHook
	if a.readable(hook.File()) {
		in := a.fileInput(hook.File())
		body := bodyOf(in, hook)
		ran.plainly = codex.OnlyReadsIn(body, in.Src) && !codex.AsksValuesIn(body, in.Src) && !a.hookConverts(hook)
		codex.WalkOwnCode(body, func(n ast.Node) bool {
			codex.WriteTargets(n, func(target ast.Expr) {
				if state := codex.StateOf(target, token.TextThis, in.Src); state.Written == codex.WritesThis && state.Property != hook.Name() {
					ran.writes = addName(ran.writes, state.Property)
				}
			})
			return n.Kind() != ast.KindClosure && n.Kind() != ast.KindArrowFunction
		})
	}
	a.ranHooks[hook] = ran
	return ran
}

// hookConverts tells whether PHP makes a string of an object that a hook gives, as it does
// where the file does not declare strict types.
func (a *Analyzer) hookConverts(hook codex.Code) bool {
	return !hook.File().StrictTypes() && a.anyOf(a.arena.Import(hook.Type()), isString)
}

// convertedWhole follows what a function calls that converts a value and, if it goes
// within, all the value holds.
func (a *Analyzer) convertedWhole(t types.Type, by conversion, at ast.Span) {
	a.anyImplicitly(by.within && a.forgetsRan() && a.reachesObject(t))
	a.unknownRuns(t)
	for depth := 0; depth <= deepestLeaves && a.carriesObject(t, depth); depth++ {
		a.methodRuns(t, by.method, at)
		if !by.within {
			return
		}
		t = a.itemTypes(t)
	}
}

// mayHoldObject tells whether a type names an object, may be one, or is an array that may
// hold one.
func (a *Analyzer) mayHoldObject(t types.Type) bool {
	return a.carriesObject(t, 0) || a.asksForeign(a.within) && a.reachesObject(t)
}

// carriesObject tells whether a type names an object or an array that holds one.
func (a *Analyzer) carriesObject(t types.Type, depth int) bool {
	return !t.IsNil() && a.anyOf(t, func(atom types.Type) bool {
		switch atom.Kind() {
		case types.KindNamed, types.KindTemplate, types.KindConditional, types.KindRecursive, types.KindIntersection:
			return true
		case types.KindArray, types.KindList:
			return depth < deepestLeaves && a.carriesObject(atom.Value(), depth+1)
		case types.KindShape:
			for item := range atom.Elems() {
				if depth < deepestLeaves && a.carriesObject(item.Value(), depth+1) {
					return true
				}
			}
			return atom.Unsealed()
		}
		return false
	})
}

func (a *Analyzer) convertedRuns(d declared, args []argument, at ast.Span) {
	if !a.followsImplicitCalls() {
		return
	}
	for _, arg := range args {
		if arg.unpack {
			a.traversalRuns(arg.typ, false, arg.span)
		}
	}
	if d.kind != FunctionCall || !a.cb.Builtin(d.member.File()) {
		return
	}
	if converted, converts := convertingFunctions[d.member.Name()]; converts && len(args) > 0 {
		a.convertedWhole(args[firstArg].typ, converted, at)
	}
	compares := convertsItems(d.member.Name())
	from, written := formattedFrom[d.member.Name()]
	if !written {
		from, written = writtenFrom[d.member.Name()]
	}
	for i, arg := range args {
		p, ok := memberParam(d.member, i, arg.name)
		if !ok || !a.mayHoldObject(arg.typ) {
			continue
		}
		items := a.itemTypes(arg.typ)
		if compares {
			a.eachDeclared(arg.typ, token.TextToString, a.implicitlyWrites)
			a.eachDeclared(items, token.TextToString, a.implicitlyWrites)
			a.unknownRuns(arg.typ)
			a.unknownRuns(items)
		}
		if written && i >= from {
			a.conversionRuns(arg.typ, arg.span)
			a.conversionRuns(items, arg.span)
			continue
		}
		accepted := a.arena.Import(p.Type())
		if a.anyOf(accepted, isTraversable) {
			a.unknownRuns(arg.typ)
			a.eachDeclared(arg.typ, methodGetIterator, a.implicitlyWrites)
			for _, method := range iteratorMethods {
				a.eachDeclared(arg.typ, method, a.implicitlyWrites)
			}
		}
		a.textRuns(accepted, arg.typ, arg.span)
		a.textRuns(a.itemTypes(accepted), items, arg.span)
	}
}
