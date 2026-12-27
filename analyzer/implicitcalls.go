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
	if array, ok := ast.As[ast.Array](e); ok {
		a.spreadRuns(array, mark, s)
	}
	if !a.followsImplicitCalls() {
		return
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

func (a *Analyzer) followsImplicitCalls() bool {
	return a.strict&StrictAliases != 0 || a.reports(codes(UncaughtError))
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
	a.ranImplicitly = a.ranImplicitly || a.strict&StrictAliases != 0 && !a.keepsState(d, nil)
}

// implicitlyRan forgets what the methods that PHP called may have changed.
func (a *Analyzer) implicitlyRan(s *scope) {
	if a.ranImplicitly {
		a.ranImplicitly = false
		a.anythingRan(s)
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

func (a *Analyzer) spreadRuns(array ast.Array, mark int, s *scope) {
	for _, item := range array.Items().All() {
		if !item.IsNil() && item.Unpack() {
			spread := a.heldOperand(item.Value(), mark, s)
			a.traversalRuns(spread, false, item.Span())
			a.traversedWhole(item.Value(), spread, s)
		}
	}
}

func (a *Analyzer) heldOperand(e ast.Expr, mark int, s *scope) types.Type {
	if t, ok := a.evaluatedType(e, mark); ok {
		return t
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
	name, named := codex.MemberName(p.Name(), a.src.Text)
	a.eachObject(object, func(receiver types.Type, k codex.Class) {
		held, ok := k.Property(name)
		if named && ok && a.visible(visibilityQuery{receiver: k, owner: held.Declaring(), kind: symbols.Property, name: name}, held.Visibility()) {
			a.hookWrites(held, accessHooks[by], receiver.Instance())
		} else if look, ok := k.Method(method); ok {
			a.implicitlyRun(declaredOn(receiver, k, look), p.Span())
		}
	})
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
	kind := StaticCall
	if _, ok := k.Method(magicCalls[MethodCall]); ok && onThis {
		kind = MethodCall
	}
	a.unnamedRuns(a.arena.Named(k.Name(), types.Exact), name, magicCalls[kind], at)
}

func (a *Analyzer) methodRuns(object types.Type, method string, at ast.Span) {
	a.eachDeclared(object, method, func(d declared) { a.implicitlyRun(d, at) })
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
	if !a.followsImplicitCalls() {
		return
	}
	for depth := 0; depth <= deepestLeaves && !l.IsNil() && !r.IsNil(); depth++ {
		for _, pair := range [...][2]types.Type{{l, r}, {r, l}} {
			if a.anyOf(pair[0], stringLike) {
				a.methodRuns(pair[1], token.TextToString, at)
			}
		}
		l, r = a.itemTypes(l), a.itemTypes(r)
	}
}

func (a *Analyzer) textRuns(accepted, given types.Type, at ast.Span) {
	if given.IsNil() || accepted.IsNil() || !a.followsImplicitCalls() || !a.anyOf(accepted, isPlainString) {
		return
	}
	for atom := range given.Atoms() {
		if !a.check.Contains(accepted, atom) {
			a.conversionRuns(atom, at)
		}
	}
}

func (a *Analyzer) itemTypes(t types.Type) types.Type {
	arrays := a.filter(t, isArray)
	if arrays.Kind() == types.KindNever {
		return types.Type{}
	}
	_, items := a.keyValue(arrays)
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
func (a *Analyzer) hookWrites(look codex.Lookup, hook hookKind, exactly bool) {
	m := look.Member()
	if a.strict&StrictAliases == 0 || m.Body()&hook.declared == 0 || a.fn.hooked == m.Name() {
		return
	}
	a.ranImplicitly = a.ranImplicitly || !exactly && overridable(look) || !a.hookOnlyReads(hook.of(m))
}

func (a *Analyzer) hookOnlyReads(hook codex.Code) bool {
	if reads, known := a.readingHooks[hook]; known {
		return reads
	}
	reads := false
	if a.readable(hook.File()) {
		in := a.fileInput(hook.File())
		reads = codex.OnlyReadsIn(bodyOf(in, hook), in.Src)
	}
	a.readingHooks[hook] = reads
	return reads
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
		a.methodRuns(args[firstArg].typ, converted.method, at)
		a.ranImplicitly = a.ranImplicitly || converted.within && a.strict&StrictAliases != 0 && a.reachesObject(args[firstArg].typ)
	}
	compares := convertsItems(d.member.Name())
	from, written := formattedFrom[d.member.Name()]
	if !written {
		from, written = writtenFrom[d.member.Name()]
	}
	for i, arg := range args {
		p, ok := memberParam(d.member, i, arg.name)
		if !ok || arg.typ.IsNil() {
			continue
		}
		items := a.itemTypes(arg.typ)
		if compares {
			a.eachDeclared(arg.typ, token.TextToString, a.implicitlyWrites)
			a.eachDeclared(items, token.TextToString, a.implicitlyWrites)
		}
		if written && i >= from {
			a.conversionRuns(arg.typ, arg.span)
			a.conversionRuns(items, arg.span)
			continue
		}
		accepted := a.arena.Import(p.Type())
		a.textRuns(accepted, arg.typ, arg.span)
		a.textRuns(a.itemTypes(accepted), items, arg.span)
	}
}
