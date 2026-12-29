package session

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	// programCode is the at of cells of the code of a file.
	programCode = 0
	// anyClass is the class of an object of which it is not known.
	anyClass = token.TextNone
	// anyStatic stands for a class that has the static properties and constants of all, which
	// no object holds.
	anyStatic = token.TextStatic
	// anyRestored stands for the classes that unserialize() makes objects of, anyArguments and
	// anyAttribute for the arguments and the objects of attributes, and anyDefault for the
	// defaults of parameters. None of them is a name that a class can have.
	anyRestored  = "unserialize()"
	anyArguments = "#[()]"
	anyAttribute = "#[]"
	anyDefault   = token.TextDefault

	callsOfCallables    = "callable"
	callsOfConstructors = "new"
	callsOfMethods      = "method"
	answersOfFiles      = "include"
	// callsOfBound is before the name of a method that closures call on what they are bound to.
	callsOfBound = "$this->"
	// byReference is added to the kind of code for what it leaves in its parameters.
	byReference  = "&"
	returnedItem = "return"

	methodCurrent       = "current"
	methodKey           = "key"
	methodGetIterator   = "getIterator"
	methodGetReturn     = "getReturn"
	methodSend          = "send"
	methodFetchObject   = "fetchObject"
	methodFetchObjectOf = "fetch_object"
	functionReduce      = "array_reduce"
	functionUnserialize = "unserialize"
	functionClassVars   = "get_class_vars"
	reflections         = "Reflection"
	// readingProperties are the functions whose result is made of the properties of an object
	// that they are given, and keepingCallables those that keep a callable which another one gives
	// back.
	readingProperties = "json_encode serialize var_export print_r get_object_vars get_mangled_object_vars http_build_query array_column array_walk array_walk_recursive settype iterator_to_array current reset end"
	keepingCallables  = "set_error_handler set_exception_handler spl_autoload_register"
	// reflectedMembers are in the names of the methods of reflection that read or write what
	// properties and constants hold.
	reflectedMembers = "Value StaticProp DefaultProp Constant"
	parameterValue   = "value"
	propertyOfCase   = "value"
)

var (
	readsProperties  = strings.Fields(readingProperties)
	keepsCallables   = strings.Fields(keepingCallables)
	membersReflected = strings.Fields(reflectedMembers)
)

// keyedItem is an item with a name, or without one any or, for theKeys, the keys.
type keyedItem struct {
	name string
	id   itemID
}

func namedItem(name string) keyedItem { return keyedItem{name: name, id: namedItems} }

func itemAt(i int) keyedItem { return namedItem(strconv.Itoa(i)) }

type keyedEdge struct {
	from, to, site cellKey
	item           keyedItem
	kind           FlowKind
	op             flowOp
	pass           flowPass
}

type keyedOpen struct {
	at      cellKey
	node    ast.NodeID
	use     analyzer.Use
	forward bool
}

type classProperty struct {
	class, name string
}

// declaredProperty tells how a class declares a property, and which classes above do so too.
type declaredProperty struct {
	above    []string
	static   bool
	restored bool
}

// fileFlows is what the code of a file leads from and to.
type fileFlows struct {
	edges []keyedEdge
	opens []keyedOpen
	// params are the nodes of the parameters, and above gives the ancestors of a class that has
	// a cell, and the classes of those that declare a property or constant again.
	params   map[cellKey]ast.NodeID
	above    map[string][]string
	declared map[classProperty]declaredProperty
}

type flowVariable struct {
	code ast.NodeID
	name string
}

type flowWrite struct {
	of   flowVariable
	from cellKey
	kind FlowKind
}

// flowCode is code around a node that has variables of its own.
type flowCode struct {
	node      ast.Node
	at        ast.NodeID
	start     uint32
	generator bool
	class     string
	// method is the code whose $this it has.
	method *flowCode
	hook   classProperty
	// refers tells that it returns references.
	refers bool
}

// flowReader reads the flows of one file.
type flowReader struct {
	fileFlows
	s    *Session
	in   Declarations
	seen Inspection
	path string
	code []*flowCode

	writes []flowWrite
	// shared are the variables that have other names, and named those that are read by name in
	// another way. exports is the code of which that may be any.
	shared, named map[flowVariable]bool
	exports       map[ast.NodeID]bool
	// offsets gives the variable whose item is written, by the node of the write, and refers
	// the nodes that a reference is taken to.
	offsets map[ast.NodeID]ast.NodeID
	refers  map[ast.NodeID]bool
	// taken are the closures that only what they are written for calls: the call that they are
	// the callee of, or a function of PHP.
	taken map[ast.NodeID]bool
	// given are the arguments that a call was seen to write to.
	given map[flowGiven]bool
	// restored tells of classes whether unserialize() may write their properties.
	restored map[string]bool
}

func (s *Session) flowsOf(path string, in Declarations, seen Inspection) fileFlows {
	f := flowReader{
		params: map[cellKey]ast.NodeID{}, above: map[string][]string{}, declared: map[classProperty]declaredProperty{},
		s: s, in: in, seen: seen, path: path, shared: map[flowVariable]bool{}, named: map[flowVariable]bool{},
		exports: map[ast.NodeID]bool{programCode: true}, offsets: map[ast.NodeID]ast.NodeID{}, refers: map[ast.NodeID]bool{}, given: map[flowGiven]bool{}, restored: map[string]bool{}, taken: map[ast.NodeID]bool{},
	}
	f.program()
	f.reads()
	f.shares()
	return f.fileFlows
}

func (f *flowReader) now() *flowCode { return f.code[len(f.code)-1] }

func (f *flowReader) value(n ast.NodeID) cellKey {
	return cellKey{kind: cellValue, path: f.path, at: uint32(n)}
}

func (f *flowReader) valueOf(e ast.Expr) cellKey { return f.value(e.ID()) }

func (f *flowReader) atNode(kind cellKind, n ast.NodeID) cellKey {
	return cellKey{kind: kind, path: f.path, at: uint32(n)}
}

func (f *flowReader) inCode(kind cellKind) cellKey { return f.atNode(kind, f.now().at) }

func (f *flowReader) variable(v flowVariable) cellKey {
	return cellKey{kind: cellVariable, path: f.path, at: uint32(v.code), name: v.name}
}

// runs gives a cell of the code that is run, by where it starts.
func (f *flowReader) runs(kind cellKind) cellKey {
	return cellKey{kind: kind, path: f.path, at: f.now().start}
}

func (f *flowReader) connect(e keyedEdge) {
	if e.from != e.to {
		f.edges = append(f.edges, e)
	}
}

func (f *flowReader) same(from, to cellKey, kind FlowKind) {
	f.connect(keyedEdge{from: from, to: to, kind: kind})
}

func (f *flowReader) anywhere(from, to cellKey, kind FlowKind) {
	f.connect(keyedEdge{from: from, to: to, kind: kind, pass: passAnywhere})
}

func (f *flowReader) makes(from, to cellKey) {
	f.connect(keyedEdge{from: from, to: to, kind: FlowComputes, op: flowMade})
}

func (f *flowReader) into(from, to cellKey, item keyedItem) {
	f.connect(keyedEdge{from: from, to: to, item: item, kind: FlowItem, op: flowInto})
}

func (f *flowReader) outOf(from, to cellKey, item keyedItem) {
	f.connect(keyedEdge{from: from, to: to, item: item, kind: FlowItem, op: flowOutOf})
}

func (f *flowReader) open(at cellKey, node ast.NodeID, use analyzer.Use, forward bool) {
	f.opens = append(f.opens, keyedOpen{at: at, node: node, use: use, forward: forward})
}

func (f *flowReader) program() {
	program := f.seen.Tree.Program().Node()
	f.code = []*flowCode{{node: program}}
	globals := cellKey{kind: cellGlobals}
	in, out := f.inCode(cellScopeIn), f.inCode(cellScopeOut)
	f.anywhere(globals, in, FlowShares)
	f.anywhere(out, globals, FlowShares)
	f.anywhere(cellKey{kind: cellIncludesIn}, in, FlowShares)
	f.anywhere(out, cellKey{kind: cellIncludesOut}, FlowShares)
	f.anywhere(f.runs(cellReturn), cellKey{kind: cellAnswers, name: answersOfFiles}, FlowResult)
	f.within(program)
}

func (f *flowReader) within(n ast.Node) { ast.Children(n, f.visit) }

func (f *flowReader) visit(n ast.Node) {
	switch n.Kind() {
	case ast.KindFunctionDecl, ast.KindMethod, ast.KindPropertyHook, ast.KindClosure, ast.KindArrowFunction:
		f.uses(n)
		f.enter(n)
		return
	}
	f.node(n)
	f.uses(n)
	f.within(n)
}

func (f *flowReader) enter(n ast.Node) {
	code := &flowCode{node: n, at: n.ID(), start: n.Span().Start, generator: yields(n), refers: ast.ReturnsReference(n)}
	outer := f.now()
	class, member := f.seen.Scan.Around(n.Span().Start)
	if class != (codex.ClassLike{}) {
		code.class = class.Name()
	}
	code.method = code
	calls := callsOfCallables
	switch n.Kind() {
	case ast.KindFunctionDecl:
		code.class = token.TextNone
		calls = token.TextNone
	case ast.KindMethod:
		method := ast.Narrow[ast.Method](n)
		calls = callsOfMethods
		switch name := method.Name().Span().Text(f.seen.Src); {
		case token.EqualFoldASCII(name, token.TextConstructor):
			calls = callsOfConstructors
		case token.EqualFoldASCII(name, token.TextCall), token.EqualFoldASCII(name, token.TextCallStatic):
			f.forwardedByAny(code, method.Params())
		}
	case ast.KindPropertyHook:
		hook := ast.Narrow[ast.PropertyHook](n)
		calls = token.TextNone
		code.hook = classProperty{class: code.class, name: member.Name()}
		f.hook(code, hook)
	case ast.KindClosure:
		closure := ast.Narrow[ast.Closure](n)
		code.method = outer.method
		for _, use := range closure.Uses().All() {
			f.captures(use, flowVariable{outer.at, ast.VariableName(f.seen.Src, use.Var())}, n.ID())
		}
	case ast.KindArrowFunction:
		code.method = outer.method
	}
	f.code = append(f.code, code)
	if f.taken[n.ID()] {
		calls = token.TextNone
	}
	for i, p := range ast.ParamsOf(n).All() {
		f.param(i, p, calls)
	}
	if calls != token.TextNone {
		f.anywhere(f.runs(cellReturn), cellKey{kind: cellAnswers, name: calls}, FlowResult)
	}
	if n.Kind() == ast.KindMethod && f.calledFromElsewhere(class, member) {
		f.open(f.runs(cellReturn), n.ID(), analyzer.Use{Kind: analyzer.UseCall, Why: analyzer.UnknownCaller, Class: class.Name(), Method: member.Name()}, true)
	}
	if arrow, ok := ast.As[ast.ArrowFunction](n); ok {
		f.returns(arrow.Body())
	}
	f.within(n)
	f.code = f.code[:len(f.code)-1]
}

// forwardedByAny takes what calls give a method that is not there, of which only __call() and
// __callStatic() are known to run in its place.
func (f *flowReader) forwardedByAny(code *flowCode, params ast.Nodes[ast.Param]) {
	if params.Len() < 2 {
		return
	}
	to := cellKey{kind: cellParam, path: f.path, at: params.At(1).Span().Start}
	for _, calls := range [...]string{callsOfCallables, callsOfMethods} {
		f.connect(keyedEdge{from: cellKey{kind: cellCalls, name: calls}, to: to, kind: FlowArgument, pass: passCall})
	}
	f.anywhere(cellKey{kind: cellReturn, path: f.path, at: code.start}, cellKey{kind: cellAnswers, name: callsOfCallables}, FlowResult)
}

func yields(code ast.Node) (found bool) {
	ast.Walk(code, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindYield, ast.KindYieldFrom:
			found = true
		case ast.KindFunctionDecl, ast.KindMethod, ast.KindPropertyHook, ast.KindClosure, ast.KindArrowFunction:
			return n.ID() == code.ID()
		}
		return !found
	})
	return found
}

// calledFromElsewhere tells of a method that overrides one whose code is not analysed.
func (f *flowReader) calledFromElsewhere(class codex.ClassLike, m codex.Member) bool {
	k, ok := f.in.Class(class.Name())
	if !ok {
		return false
	}
	for _, above := range k.DeclaredAbove(m.Name()) {
		if !f.s.analysed(above.File().Path()) {
			return true
		}
	}
	return false
}

func (f *flowReader) captures(use ast.ClosureUse, outer flowVariable, closure ast.NodeID) {
	f.anywhere(f.value(use.Var().ID()), f.value(use.ID()), FlowShares)
	if use.ByRef() {
		f.joins(f.variable(outer), f.variable(flowVariable{closure, outer.name}))
		f.shared[outer], f.shared[flowVariable{closure, outer.name}] = true, true
	}
}

func (f *flowReader) joins(x, y cellKey) {
	f.anywhere(x, y, FlowShares)
	f.anywhere(y, x, FlowShares)
}

func (f *flowReader) param(i int, p ast.Param, calls string) {
	code, name := f.now(), ast.VariableName(f.seen.Src, p.Var())
	at := cellKey{kind: cellParam, path: f.path, at: p.Span().Start}
	f.params[at] = p.ID()
	v := flowVariable{code.at, name}
	f.writes = append(f.writes, flowWrite{of: v, from: at, kind: FlowIs})
	if !p.Default().IsNil() {
		f.same(f.valueOf(p.Default()), at, FlowDefault)
		f.anywhere(f.valueOf(p.Default()), reflected(anyDefault), FlowDefault)
	}
	if p.ByRef() {
		f.shared[v] = true
		f.same(f.variable(v), cellKey{kind: cellParamOut, path: f.path, at: p.Span().Start}, FlowArgument)
	}
	if p.Modifiers().Len() > 0 {
		property, _ := f.property(code.class, name)
		f.anywhere(at, property, FlowProperty)
	}
	if code.hook.name != token.TextNone {
		f.anywhere(cellKey{kind: cellHookSet, path: code.hook.class, name: code.hook.name}, at, FlowProperty)
		return
	}
	if calls != token.TextNone {
		f.givenByAny(at, i, p.Variadic(), calls)
	}
	if code.node.Kind() == ast.KindMethod {
		if class, m := f.seen.Scan.Around(code.start); f.calledFromElsewhere(class, m) {
			f.open(at, p.ID(), analyzer.Use{Kind: analyzer.UseCall, Why: analyzer.UnknownCaller, Class: class.Name(), Method: m.Name()}, false)
		}
	}
}

// givenByAny takes what calls give a parameter of which only the kind of code is known.
func (f *flowReader) givenByAny(param cellKey, i int, variadic bool, calls string) {
	e := keyedEdge{from: cellKey{kind: cellCalls, name: calls}, to: param, item: itemAt(i), kind: FlowArgument, op: flowOutOf, pass: passCall}
	if variadic {
		e.op = flowSame
	}
	f.connect(e)
	param.kind = cellParamOut
	f.connect(keyedEdge{from: param, to: cellKey{kind: cellAnswers, name: calls + byReference}, item: e.item, kind: FlowArgument, op: flowInto, pass: passAnywhere})
}

func (f *flowReader) hook(code *flowCode, hook ast.PropertyHook) {
	get, set := cellKey{kind: cellHookGet, path: code.hook.class, name: code.hook.name}, cellKey{kind: cellHookSet, path: code.hook.class, name: code.hook.name}
	if codex.IsHook(hook, token.TextHookGet, f.seen.Src) {
		f.anywhere(cellKey{kind: cellReturn, path: f.path, at: code.start}, get, FlowResult)
		if body, ok := ast.As[ast.Expr](hook.Body()); ok {
			f.same(f.valueOf(body), cellKey{kind: cellReturn, path: f.path, at: code.start}, FlowIs)
		}
	} else {
		f.anywhere(set, f.variable(flowVariable{code.at, parameterValue}), FlowProperty)
		if body, ok := ast.As[ast.Expr](hook.Body()); ok {
			own, _ := f.property(code.class, code.hook.name)
			f.anywhere(f.valueOf(body), own, FlowProperty)
		}
	}
	_, above := f.property(code.class, code.hook.name)
	for _, class := range above {
		f.anywhere(cellKey{kind: cellHookSet, path: class, name: code.hook.name}, set, FlowProperty)
		f.anywhere(get, cellKey{kind: cellHookGet, path: class, name: code.hook.name}, FlowProperty)
	}
}

func (f *flowReader) returns(e ast.Expr) {
	if e.IsNil() {
		return
	}
	if f.now().generator {
		f.into(f.valueOf(e), f.runs(cellReturn), namedItem(returnedItem))
		return
	}
	if f.now().refers {
		f.anywhere(f.runs(cellReturnIn), f.bound(e), FlowShares)
	}
	f.same(f.valueOf(e), f.runs(cellReturn), FlowIs)
}

// class notes the ancestors of a class that has cells.
func (f *flowReader) class(name string) []string {
	above, ok := f.above[name]
	if ok || name == anyClass {
		return above
	}
	if k, ok := f.in.Class(name); ok {
		for a := range k.Ancestors() {
			above = append(above, a.Name())
		}
	}
	above = append(above, anyClass)
	f.above[name] = above
	return above
}

// property gives the cell of a property that a class declares, and the classes above it that
// declare it as well.
func (f *flowReader) property(class, name string) (cellKey, []string) {
	at := cellKey{kind: cellProperty, path: class, name: name}
	of := classProperty{class: class, name: name}
	found, ok := f.declared[of]
	if ok {
		return at, found.above
	}
	if k, ok := f.in.Class(class); ok {
		f.class(k.Name())
		if look, ok := k.Property(name); ok {
			found.static = look.Member().Flags()&symbols.Static != 0
		}
		found.restored = !found.static && f.restoredBelow(k)
		for a := range k.Ancestors() {
			if a.Declares(codex.Unnoted{}, symbols.Property, name) {
				found.above = append(found.above, a.Name())
				f.property(a.Name(), name)
			}
		}
	}
	f.declared[of] = found
	return at, found.above
}

// holds gives the cells that together hold what an object of a class holds, or that are given
// what it is.
func (f *flowReader) holds(class string) []cellKey {
	cells := []cellKey{{kind: cellHeldOutBelow, path: class}}
	for _, a := range f.class(class) {
		cells = append(cells, cellKey{kind: cellHeldOut, path: a})
	}
	return cells
}

func (f *flowReader) readsHeld(class string, to cellKey, op flowOp, item keyedItem) {
	for _, held := range f.holds(class) {
		f.connect(keyedEdge{from: held, to: to, item: item, op: op, kind: FlowProperty, pass: passAnywhere})
	}
}

func (f *flowReader) writesHeld(class string, from cellKey, op flowOp, item keyedItem) {
	f.class(class)
	f.connect(keyedEdge{from: from, to: cellKey{kind: cellHeldIn, path: class}, item: item, op: op, kind: FlowProperty, pass: passAnywhere})
}

// readsStatic leads the static properties and constants of all classes to a cell.
func (f *flowReader) readsStatic(to cellKey, op flowOp, item keyedItem) {
	f.connect(keyedEdge{from: cellKey{kind: cellHeldOut, path: anyStatic}, to: to, item: item, op: op, kind: FlowProperty, pass: passAnywhere})
}

func (f *flowReader) writesStatic(from cellKey, op flowOp, item keyedItem) {
	f.connect(keyedEdge{from: from, to: cellKey{kind: cellHeldIn, path: anyStatic}, item: item, op: op, kind: FlowProperty, pass: passAnywhere})
}

// objectsIn gives the classes of the objects that a value is or has as items. Mixed tells that it
// may be any other value too.
func objectsIn(t types.Type) (classes []string, mixed bool) {
	if t.IsNil() {
		return nil, false
	}
	add := func(class string) {
		if !slices.Contains(classes, class) {
			classes = append(classes, class)
		}
	}
	t.WalkValues(func(part types.Type) bool {
		switch part.Kind() {
		case types.KindNamed:
			add(part.Class())
		case types.KindObject, types.KindObjectShape:
			add(anyClass)
		case types.KindMixed, types.KindTemplate:
			mixed = true
		}
		return true
	})
	return classes, mixed
}

func (f *flowReader) keyOf(e ast.Expr) keyedItem {
	if e.IsNil() {
		return keyedItem{}
	}
	if text, ok := ast.StringValue(e, f.seen.Src); ok {
		return namedItem(text)
	}
	t := f.seen.TypeOf(e.ID())
	if t.IsNil() {
		return keyedItem{}
	}
	if t.Kind() == types.KindIntLit {
		return namedItem(strconv.FormatInt(t.IntValue(), 10))
	}
	if text, ok := t.StringValue(); ok {
		return namedItem(text)
	}
	return keyedItem{}
}

func (f *flowReader) node(n ast.Node) {
	at := f.value(n.ID())
	switch n.Kind() {
	case ast.KindVariable:
		f.variableNamed(ast.Narrow[ast.Variable](n), at)
	case ast.KindVariableVariable:
		f.exports[f.now().at] = true
		f.connect(keyedEdge{from: f.inCode(cellScopeOut), to: at, op: flowOutOf, kind: FlowIs, pass: passAnywhere})
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](n)
		then := t.Then()
		if then.IsNil() {
			then = t.Cond()
		}
		f.same(f.valueOf(then), at, FlowIs)
		f.same(f.valueOf(t.Else()), at, FlowIs)
	case ast.KindMatch:
		for _, arm := range ast.Narrow[ast.Match](n).Arms().All() {
			f.same(f.valueOf(arm.Body()), at, FlowIs)
		}
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](n)
		if b.Op() == token.Coalesce {
			f.same(f.valueOf(b.Left()), at, FlowIs)
			f.same(f.valueOf(b.Right()), at, FlowIs)
			return
		}
		if b.Op() == token.Pipe {
			return
		}
		f.madeOfParts(n)
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](n)
		switch u.Op() {
		case token.At:
			f.same(f.valueOf(u.Operand()), at, FlowIs)
		case token.Increment, token.Decrement:
			f.makes(f.valueOf(u.Operand()), at)
			f.write(at, u.Operand(), FlowIs)
		default:
			f.makes(f.valueOf(u.Operand()), at)
		}
	case ast.KindPostfix:
		p := ast.Narrow[ast.Postfix](n)
		f.makes(f.valueOf(p.Operand()), at)
		f.write(at, p.Operand(), FlowIs)
	case ast.KindCast:
		cast := ast.Narrow[ast.Cast](n)
		f.makes(f.valueOf(cast.Operand()), at)
		if cast.Token() == token.ObjectCast || cast.Token() == token.ArrayCast {
			f.same(f.valueOf(cast.Operand()), at, FlowIs)
			f.heldBy(cast.Operand(), at)
			f.writesHeld(token.TextStdClass, f.valueOf(cast.Operand()), flowSame, keyedItem{})
		}
	case ast.KindInterpolatedString, ast.KindIsset, ast.KindEmpty, ast.KindInstanceOf, ast.KindPrint:
		f.madeOfParts(n)
	case ast.KindClone:
		f.same(f.valueOf(ast.Narrow[ast.Clone](n).Operand()), at, FlowIs)
	case ast.KindArray:
		f.array(ast.Narrow[ast.Array](n).Items(), at)
	case ast.KindArrayDimFetch:
		f.offset(ast.Narrow[ast.ArrayDimFetch](n))
	case ast.KindAssign:
		f.assign(ast.Narrow[ast.Assign](n))
	case ast.KindForeach:
		f.loop(ast.Narrow[ast.Foreach](n))
	case ast.KindReturn:
		f.returns(ast.Narrow[ast.Return](n).Value())
	case ast.KindYield:
		f.yield(ast.Narrow[ast.Yield](n))
	case ast.KindYieldFrom:
		from := f.valueOf(ast.Narrow[ast.YieldFrom](n).Operand())
		f.same(from, f.runs(cellReturn), FlowIs)
		f.outOf(from, at, namedItem(returnedItem))
	case ast.KindThrow:
		f.anywhere(f.valueOf(ast.Narrow[ast.Throw](n).Operand()), cellKey{kind: cellThrown}, FlowThrown)
	case ast.KindCatch:
		if v := ast.Narrow[ast.Catch](n).Var(); !v.IsNil() {
			f.anywhere(cellKey{kind: cellThrown}, at, FlowThrown)
			f.write(at, v.Expr(), FlowIs)
		}
	case ast.KindGlobal:
		for _, e := range ast.Narrow[ast.Global](n).Vars().All() {
			f.global(e)
		}
	case ast.KindStaticVar:
		v := ast.Narrow[ast.StaticVar](n)
		f.shared[f.variableOf(v.Var())] = true
		if !v.Default().IsNil() {
			f.anywhere(f.valueOf(v.Default()), f.variable(f.variableOf(v.Var())), FlowDefault)
		}
	case ast.KindPropertyItem:
		item := ast.Narrow[ast.PropertyItem](n)
		if class, _ := f.seen.Scan.Around(n.Span().Start); !item.Default().IsNil() {
			property, _ := f.property(class.Name(), ast.VariableName(f.seen.Src, item.Var()))
			f.anywhere(f.valueOf(item.Default()), property, FlowDefault)
		}
	case ast.KindConstItem:
		f.constantItem(ast.Narrow[ast.ConstItem](n))
	case ast.KindEnumCase:
		c := ast.Narrow[ast.EnumCase](n)
		if class, _ := f.seen.Scan.Around(n.Span().Start); !c.Value().IsNil() {
			property, _ := f.property(class.Name(), propertyOfCase)
			f.anywhere(f.valueOf(c.Value()), property, FlowConstant)
		}
	case ast.KindConstFetch:
		if r, ok := f.seen.Names.Lookup(ast.Narrow[ast.ConstFetch](n).Name().ID()); ok && r.Symbol == names.Constant {
			f.anywhere(cellKey{kind: cellConstant, name: resolvedName(r, f.in)}, at, FlowConstant)
		}
	case ast.KindInclude:
		f.include(n)
	case ast.KindAttribute:
		f.attribute(ast.Narrow[ast.Attribute](n))
	case ast.KindEval:
		f.exports[f.now().at] = true
		use := analyzer.Use{Kind: analyzer.UseCall, Why: analyzer.UnknownCode}
		f.makes(f.valueOf(ast.Narrow[ast.Eval](n).Operand()), at)
		f.open(at, n.ID(), use, false)
		f.open(f.inCode(cellScopeIn), n.ID(), use, false)
		f.open(f.inCode(cellScopeOut), n.ID(), use, true)
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindNew:
		f.receives(n)
	}
}

func (f *flowReader) madeOfParts(n ast.Node) {
	ast.Children(n, func(c ast.Node) {
		if e, ok := ast.As[ast.Expr](c); ok {
			f.makes(f.valueOf(e), f.value(n.ID()))
		}
	})
}

func (f *flowReader) variableNamed(v ast.Variable, at cellKey) {
	switch name := ast.VariableName(f.seen.Src, v); {
	case name == token.TextThis:
		code := f.now()
		if code.method == nil {
			return
		}
		e := keyedEdge{from: cellKey{kind: cellThis, path: f.path, at: code.method.start}, to: at, kind: FlowIs}
		if code.method != code {
			e.pass = passAnywhere
		}
		f.connect(e)
	case name == token.TextGlobals:
		f.anywhere(cellKey{kind: cellGlobals}, at, FlowIs)
	case analyzer.Superglobal(name):
		f.anywhere(cellKey{kind: cellSuperglobal, name: name}, at, FlowIs)
	}
}

func (f *flowReader) variableOf(v ast.Variable) flowVariable {
	return flowVariable{f.now().at, ast.VariableName(f.seen.Src, v)}
}

func (f *flowReader) global(e ast.Expr) {
	v, ok := ast.As[ast.Variable](e)
	if !ok {
		return
	}
	of, globals := f.variableOf(v), cellKey{kind: cellGlobals}
	f.shared[of] = true
	f.connect(keyedEdge{from: globals, to: f.variable(of), item: namedItem(of.name), op: flowOutOf, kind: FlowShares, pass: passAnywhere})
	f.connect(keyedEdge{from: f.variable(of), to: globals, item: namedItem(of.name), op: flowInto, kind: FlowShares, pass: passAnywhere})
}

func (f *flowReader) constantItem(item ast.ConstItem) {
	name, from := item.Name().Span().Text(f.seen.Src), f.valueOf(item.Value())
	if class, _ := f.seen.Scan.Around(item.Span().Start); class != (codex.ClassLike{}) {
		f.anywhere(from, f.classConstant(class.Name(), name), FlowConstant)
		return
	}
	for c := range f.seen.Scan.Constants() {
		if c.NameSpan().Start == item.Name().Span().Start {
			f.anywhere(from, f.globalConstant(c.Name()), FlowConstant)
		}
	}
}

// globalConstant gives the cell of a constant that is of no class. A computed name finds it
// among those of the classes.
func (f *flowReader) globalConstant(name string) cellKey {
	at := cellKey{kind: cellConstant, name: name}
	f.connect(keyedEdge{from: at, to: cellKey{kind: cellHeldOut, path: anyStatic}, item: namedItem(name), op: flowInto, kind: FlowConstant, pass: passAnywhere})
	return at
}

// classConstant gives the cell of a constant, which those above it may stand for by static.
func (f *flowReader) classConstant(class, name string) cellKey {
	at := cellKey{kind: cellClassConstant, path: class, name: name}
	f.connect(keyedEdge{from: at, to: cellKey{kind: cellHeldOut, path: anyStatic}, item: namedItem(name), op: flowInto, kind: FlowConstant, pass: passAnywhere})
	if k, ok := f.in.Class(class); ok {
		for a := range k.Ancestors() {
			if a.Declares(codex.Unnoted{}, symbols.Constant, name) {
				f.anywhere(at, cellKey{kind: cellClassConstant, path: a.Name(), name: name}, FlowConstant)
			}
		}
	}
	return at
}

func (f *flowReader) array(items ast.Nodes[ast.ArrayItem], at cellKey) {
	next, counted := 0, true
	for _, item := range items.All() {
		if item.IsNil() {
			return
		}
		key := keyedItem{}
		switch {
		case item.Unpack():
			counted = false
			f.same(f.valueOf(item.Value()), at, FlowItem)
			f.iterated(item.Value(), item.Node(), at)
			continue
		case !item.Key().IsNil():
			key = f.keyOf(item.Key())
			f.into(f.valueOf(item.Key()), at, keyedItem{id: theKeys})
			if number, err := strconv.Atoi(key.name); key.id != namedItems || err == nil && number < 0 {
				counted = false
			} else if err == nil {
				next = max(next, number+1)
			}
		case counted:
			key = itemAt(next)
			next++
		}
		f.into(f.valueOf(item.Value()), at, key)
		if item.ByRef() {
			target, use := f.bound(item.Value()), analyzer.Use{Kind: analyzer.UseWrite, Why: analyzer.UnknownReference}
			f.connect(keyedEdge{from: f.refersFrom(item.Value()), to: at, item: key, op: flowInto, kind: FlowItem, pass: passAnywhere})
			f.open(target, item.ID(), use, false)
			f.open(cellKey{kind: cellReferred}, item.ID(), use, true)
		}
	}
}

func (f *flowReader) offset(d ast.ArrayDimFetch) {
	at, base := f.value(d.ID()), f.valueOf(d.Array())
	key := f.keyOf(d.Dim())
	f.outOf(base, at, key)
	f.heldAt(d, func(class string) { f.readsHeld(class, at, flowOutOf, key) })
	if f.refers[d.ID()] {
		f.connect(keyedEdge{from: f.bound(d.Array()), to: at, item: key, op: flowOutOf, kind: FlowItem, pass: passAnywhere})
	}
}

// heldAt gives the classes of PHP whose objects hold what is at an offset.
func (f *flowReader) heldAt(d ast.ArrayDimFetch, visit func(class string)) {
	t := f.seen.TypeOf(d.Array().ID())
	if t.IsNil() {
		return
	}
	for atom := range t.Atoms() {
		switch {
		case atom.Kind() == types.KindNamed && f.ofPHP(atom.Class()):
			visit(atom.Class())
		case atom.Kind() == types.KindMixed || atom.Kind() == types.KindObject:
			visit(token.TextArrayAccess)
		}
	}
}

// ofPHP tells of a class that PHP declares, or that extends one of which it has the state.
func (f *flowReader) ofPHP(class string) bool {
	k, ok := f.in.Class(class)
	if !ok {
		return false
	}
	if k.Decl().File().Path() == builtins.Path {
		return true
	}
	for a := range k.Ancestors() {
		if a.File().Path() == builtins.Path && a.Kind() == symbols.Class {
			return true
		}
	}
	return false
}

func (f *flowReader) assign(as ast.Assign) {
	at, target, value := f.value(as.ID()), as.Target(), as.Value()
	switch {
	case as.ByRef():
		f.refer(target, value)
		f.same(f.valueOf(value), at, FlowIs)
	case as.Op() == token.Equals:
		f.same(f.valueOf(value), at, FlowIs)
		f.write(f.valueOf(value), target, FlowIs)
		if codex.AssignTargets(target, func(ast.Expr) {}) {
			f.boundItems(codex.Destructured(target), f.refersFrom(value), f.bound(value))
		}
	case as.Op() == token.CoalesceEqual:
		f.same(f.valueOf(target), at, FlowIs)
		f.same(f.valueOf(value), at, FlowIs)
		f.write(f.valueOf(value), target, FlowIs)
	default:
		f.makes(f.valueOf(target), at)
		f.makes(f.valueOf(value), at)
		f.write(at, target, FlowIs)
	}
}

// refer binds two expressions to the same value.
func (f *flowReader) refer(x, y ast.Expr) {
	f.boundTo(x, y, flowSame, keyedItem{})
}

func (f *flowReader) boundTo(x, y ast.Expr, op flowOp, item keyedItem) {
	out, back := flowOutOf, flowInto
	if op == flowSame {
		out, back = flowSame, flowSame
	}
	xIn, yIn := f.bound(x), f.bound(y)
	f.connect(keyedEdge{from: f.refersFrom(y), to: xIn, item: item, op: out, kind: FlowShares, pass: passAnywhere})
	f.connect(keyedEdge{from: f.refersFrom(x), to: yIn, item: item, op: back, kind: FlowShares, pass: passAnywhere})
}

// boundItems binds the parts of an array that a target takes references to. It is read and
// written by cells.
func (f *flowReader) boundItems(items ast.Nodes[ast.ArrayItem], read, written cellKey) {
	next := 0
	for _, item := range items.All() {
		if item.IsNil() {
			next++
			continue
		}
		key := f.keyOf(item.Key())
		if item.Key().IsNil() {
			key = itemAt(next)
			next++
		}
		readItem, writtenItem := f.value(item.ID()), f.atNode(cellWritten, item.ID())
		f.connect(keyedEdge{from: read, to: readItem, item: key, op: flowOutOf, kind: FlowItem, pass: passAnywhere})
		f.connect(keyedEdge{from: writtenItem, to: written, item: key, op: flowInto, kind: FlowItem, pass: passAnywhere})
		if inner := codex.Destructured(item.Value()); inner.Len() > 0 {
			f.boundItems(inner, readItem, writtenItem)
		} else if item.ByRef() {
			f.anywhere(readItem, f.bound(item.Value()), FlowShares)
			f.anywhere(f.refersFrom(item.Value()), writtenItem, FlowShares)
		}
	}
}

// bound gives the cell of what a reference is taken to, as it is written by another name.
func (f *flowReader) bound(e ast.Expr) cellKey {
	switch e.Kind() {
	case ast.KindVariable:
		v := ast.Narrow[ast.Variable](e)
		name := ast.VariableName(f.seen.Src, v)
		if name == token.TextThis {
			return f.valueOf(e)
		}
		if analyzer.Superglobal(name) {
			return superglobalCell(name)
		}
		f.shared[f.variableOf(v)] = true
		return f.variable(f.variableOf(v))
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch, ast.KindArrayDimFetch:
		at := f.atNode(cellWritten, e.ID())
		if !f.refers[e.ID()] {
			f.refers[e.ID()] = true
			f.writtenInto(e)
		}
		return at
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		f.refers[e.ID()] = true
		return f.atNode(cellWritten, e.ID())
	}
	return f.valueOf(e)
}

func (f *flowReader) refersFrom(e ast.Expr) cellKey {
	if e.Kind() == ast.KindVariable {
		return f.bound(e)
	}
	return f.valueOf(e)
}

func superglobalCell(name string) cellKey {
	if name == token.TextGlobals {
		return cellKey{kind: cellGlobals}
	}
	return cellKey{kind: cellSuperglobal, name: name}
}

// write follows a value into what it is assigned to.
func (f *flowReader) write(from cellKey, target ast.Expr, kind FlowKind) {
	if items := codex.Destructured(target); items.Len() > 0 {
		next := 0
		for _, item := range items.All() {
			if item.IsNil() {
				next++
				continue
			}
			key := f.keyOf(item.Key())
			if item.Key().IsNil() {
				key = itemAt(next)
				next++
			}
			at := f.value(item.ID())
			f.outOf(from, at, key)
			f.write(at, item.Value(), FlowIs)
		}
		return
	}
	switch target.Kind() {
	case ast.KindVariable:
		v := ast.Narrow[ast.Variable](target)
		if name := ast.VariableName(f.seen.Src, v); analyzer.Superglobal(name) {
			f.anywhere(from, superglobalCell(name), kind)
			return
		}
		f.writes = append(f.writes, flowWrite{of: f.variableOf(v), from: from, kind: kind})
	case ast.KindVariableVariable:
		f.connect(keyedEdge{from: from, to: f.inCode(cellScopeIn), op: flowInto, kind: kind, pass: passAnywhere})
	default:
		f.same(from, f.atNode(cellWritten, target.ID()), kind)
		f.writtenInto(target)
	}
}

// writtenInto follows what is written to an item into the array.
func (f *flowReader) writtenInto(target ast.Expr) {
	d, ok := ast.As[ast.ArrayDimFetch](target)
	if !ok {
		return
	}
	if v, ok := ast.As[ast.Variable](codex.OffsetsRemoved(target)); ok {
		f.offsets[target.ID()] = v.ID()
	}
	array := d.Array()
	item, whole, key := f.atNode(cellWritten, d.ID()), f.atNode(cellWritten, array.ID()), f.keyOf(d.Dim())
	f.into(item, whole, key)
	f.anywhere(item, cellKey{kind: cellReferred}, FlowItem)
	if !d.Dim().IsNil() {
		f.into(f.valueOf(d.Dim()), whole, keyedItem{id: theKeys})
	}
	f.heldAt(d, func(class string) { f.writesHeld(class, whole, flowSame, keyedItem{}) })
	if array.Kind() == ast.KindVariable || array.Kind() == ast.KindVariableVariable {
		f.write(whole, array, FlowIs)
		return
	}
	f.writtenInto(array)
}

func (f *flowReader) loop(loop ast.Foreach) {
	at, key := f.value(loop.ID()), f.atNode(cellLoopKey, loop.ID())
	subject := f.valueOf(loop.Subject())
	f.outOf(subject, at, keyedItem{})
	f.outOf(subject, key, keyedItem{id: theKeys})
	f.iterated(loop.Subject(), loop.Node(), at)
	f.write(at, loop.Value(), FlowIs)
	if !loop.Key().IsNil() {
		f.write(key, loop.Key(), FlowIs)
	}
	if loop.ByRef() {
		f.boundTo(loop.Value(), loop.Subject(), flowOutOf, keyedItem{})
		f.sweeps(loop)
	} else if codex.AssignTargets(loop.Value(), func(ast.Expr) {}) {
		written := f.atNode(cellWritten, loop.ID())
		f.connect(keyedEdge{from: written, to: f.bound(loop.Subject()), op: flowInto, kind: FlowItem, pass: passAnywhere})
		f.boundItems(codex.Destructured(loop.Value()), at, written)
	}
}

// sweeps follows what a loop by reference writes to the properties of an object.
func (f *flowReader) sweeps(loop ast.Foreach) {
	t := f.seen.TypeOf(loop.Subject().ID())
	if t.IsNil() {
		return
	}
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindNamed:
			f.writesHeld(atom.Class(), f.refersFrom(loop.Value()), flowInto, keyedItem{})
		case types.KindMixed, types.KindObject, types.KindTemplate:
			f.writesHeld(anyClass, f.refersFrom(loop.Value()), flowInto, keyedItem{})
		}
	}
}

// iterated takes what the objects among the values that are gone through hold.
func (f *flowReader) iterated(subject ast.Expr, by ast.Node, to cellKey) {
	t := f.seen.TypeOf(subject.ID())
	if t.IsNil() {
		return
	}
	op := flowOutOf
	if by.Kind() != ast.KindForeach {
		op = flowSame
	}
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindNamed:
			if k, ok := f.in.Class(atom.Class()); ok && k.Extends(token.TextTraversable) && !f.ofPHP(k.Name()) {
				continue
			}
			f.readsHeld(atom.Class(), to, op, keyedItem{})
			f.readsHeld(atom.Class(), to, flowSame, keyedItem{})
		case types.KindMixed, types.KindObject, types.KindTemplate:
			f.open(to, by.ID(), analyzer.Use{Kind: analyzer.UseRead, Why: analyzer.UnknownValue}, false)
		}
	}
}

func (f *flowReader) yield(y ast.Yield) {
	returned := f.runs(cellReturn)
	if !y.Value().IsNil() {
		key := keyedItem{}
		if !y.Key().IsNil() {
			key = f.keyOf(y.Key())
			f.into(f.valueOf(y.Key()), returned, keyedItem{id: theKeys})
		}
		f.into(f.valueOf(y.Value()), returned, key)
		if f.now().refers {
			f.connect(keyedEdge{from: f.runs(cellReturnIn), to: f.bound(y.Value()), item: key, op: flowOutOf, kind: FlowShares, pass: passAnywhere})
		}
	}
	f.anywhere(cellKey{kind: cellSent}, f.value(y.ID()), FlowArgument)
}

func (f *flowReader) include(n ast.Node) {
	code := f.now().at
	f.exports[code] = true
	at, in, out := f.value(n.ID()), f.inCode(cellScopeIn), f.inCode(cellScopeOut)
	for _, use := range f.seen.Uses(n.ID()) {
		if use.Kind != analyzer.UseInclude {
			continue
		}
		if use.Known() && f.s.analysed(use.Name) {
			f.anywhere(out, cellKey{kind: cellScopeIn, path: use.Name}, FlowShares)
			f.anywhere(cellKey{kind: cellScopeOut, path: use.Name}, in, FlowShares)
			f.anywhere(cellKey{kind: cellReturn, path: use.Name}, at, FlowResult)
			continue
		}
		if use.Known() {
			use = analyzer.Use{Kind: use.Kind, Why: analyzer.UnknownBody, Method: use.Name}
		} else {
			f.anywhere(out, cellKey{kind: cellIncludesIn}, FlowShares)
			f.anywhere(cellKey{kind: cellIncludesOut}, in, FlowShares)
			f.anywhere(cellKey{kind: cellAnswers, name: answersOfFiles}, at, FlowResult)
		}
		f.open(at, n.ID(), use, false)
		f.open(in, n.ID(), use, false)
		f.open(out, n.ID(), use, true)
	}
}

// reads leads what set each variable to where it is read.
func (f *flowReader) reads() {
	program := f.seen.Tree.Program().ID()
	within := f.codeAround()
	for read := range f.seen.VariableReads() {
		at, code := f.value(read.Node), read.Code
		if code == program {
			code = programCode
		}
		of := flowVariable{code, read.Name}
		pass := passHere
		if within[read.Node] != code {
			pass = passAnywhere
		}
		for _, by := range read.By {
			f.connect(keyedEdge{from: f.setBy(by, read.Name), to: at, kind: FlowIs, pass: pass})
		}
		if read.Shared {
			f.shared[of] = true
		}
		if f.shared[of] {
			f.anywhere(f.variable(of), at, FlowShares)
		}
		if read.Unnamed {
			f.connect(keyedEdge{from: f.atNode(cellScopeIn, code), to: at, item: namedItem(read.Name), op: flowOutOf, kind: FlowShares, pass: passAnywhere})
		}
	}
}

// codeAround gives the code that each variable is in.
func (f *flowReader) codeAround() map[ast.NodeID]ast.NodeID {
	within := map[ast.NodeID]ast.NodeID{}
	var walk func(n ast.Node, code ast.NodeID)
	walk = func(n ast.Node, code ast.NodeID) {
		ast.Children(n, func(c ast.Node) {
			switch c.Kind() {
			case ast.KindVariable:
				within[c.ID()] = code
			case ast.KindClosure:
				for _, use := range ast.Narrow[ast.Closure](c).Uses().All() {
					defer func() { within[use.Var().ID()] = code }()
				}
				walk(c, c.ID())
			case ast.KindFunctionDecl, ast.KindMethod, ast.KindPropertyHook, ast.KindArrowFunction:
				walk(c, c.ID())
			default:
				walk(c, code)
			}
		})
	}
	walk(f.seen.Tree.Program().Node(), programCode)
	return within
}

// setBy gives the cell of a node that analyzer.VariableRead tells to have set a variable.
func (f *flowReader) setBy(by ast.NodeID, name string) cellKey {
	switch n := f.seen.Tree.Node(by); n.Kind() {
	case ast.KindParam:
		return cellKey{kind: cellParam, path: f.path, at: n.Span().Start}
	case ast.KindForeach:
		if v, ok := ast.As[ast.Variable](codex.OffsetsRemoved(ast.Narrow[ast.Foreach](n).Key())); ok && ast.VariableName(f.seen.Src, v) == name {
			return f.atNode(cellLoopKey, by)
		}
	case ast.KindArg:
		if of, ok := f.offsets[ast.Narrow[ast.Arg](n).Value().ID()]; ok {
			return f.atNode(cellWritten, of)
		}
	case ast.KindArrayDimFetch:
		if of, ok := f.offsets[by]; ok {
			return f.atNode(cellWritten, of)
		}
	}
	return f.value(by)
}

// shares leads what is written to the variables that have other names into their cells.
func (f *flowReader) shares() {
	exported := map[flowVariable]bool{}
	for _, others := range []map[flowVariable]bool{f.shared, f.named} {
		for of := range others {
			f.connect(keyedEdge{from: f.atNode(cellScopeIn, of.code), to: f.variable(of), item: namedItem(of.name), op: flowOutOf, kind: FlowShares, pass: passAnywhere})
		}
	}
	for _, w := range f.writes {
		if f.shared[w.of] || f.named[w.of] || f.exports[w.of.code] {
			f.same(w.from, f.variable(w.of), w.kind)
		}
		if f.exports[w.of.code] {
			exported[w.of] = true
		}
	}
	for of := range f.shared {
		if f.exports[of.code] {
			exported[of] = true
		}
	}
	for _, of := range slices.SortedFunc(maps.Keys(exported), func(x, y flowVariable) int {
		if x.code != y.code {
			return int(x.code) - int(y.code)
		}
		return strings.Compare(x.name, y.name)
	}) {
		f.connect(keyedEdge{from: f.variable(of), to: f.atNode(cellScopeOut, of.code), item: namedItem(of.name), op: flowInto, kind: FlowShares, pass: passAnywhere})
	}
}
