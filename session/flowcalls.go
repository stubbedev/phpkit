package session

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// flowCallee is code of the project that a node may run.
type flowCallee struct {
	path   string
	start  uint32
	params []flowParam
	method string
}

type flowParam struct {
	name            string
	at              uint32
	byRef, variadic bool
}

func calleeOf(m codex.Member) flowCallee {
	c := flowCallee{path: m.File().Path(), start: m.Span().Start}
	for p := range m.Params() {
		c.params = append(c.params, flowParam{name: p.Name(), at: p.Span().Start, byRef: p.Flags()&symbols.ByRef != 0, variadic: p.Flags()&symbols.Variadic != 0})
	}
	return c
}

func (f *flowReader) closure(n ast.NodeID) flowCallee {
	code := f.seen.Tree.Node(n)
	c := flowCallee{path: f.path, start: code.Span().Start}
	for _, p := range ast.ParamsOf(code).All() {
		c.params = append(c.params, flowParam{name: ast.VariableName(f.seen.Src, p.Var()), at: p.Span().Start, byRef: p.ByRef(), variadic: p.Variadic()})
	}
	return c
}

func (c flowCallee) param(p flowParam, kind cellKind) cellKey {
	return cellKey{kind: kind, path: c.path, at: p.at}
}

func (c flowCallee) returned() cellKey { return cellKey{kind: cellReturn, path: c.path, at: c.start} }

// uses follows what a node reads, writes and calls.
func (f *flowReader) uses(n ast.Node) {
	at := f.value(n.ID())
	uses := f.seen.Uses(n.ID())
	f.bindable(n)
	if len(uses) == 0 {
		f.undeclared(n)
	}
	f.takes(n, uses)
	for _, use := range uses {
		switch use.Kind {
		case analyzer.UseRead, analyzer.UseTest, analyzer.UseWrite:
			f.access(n, use)
		case analyzer.UseConstant:
			if of, ok := use.Declared(f.in); ok && of.Member.Kind() == symbols.Constant {
				f.anywhere(f.classConstant(of.Class.Name(), of.Member.Name()), at, FlowConstant)
			} else if !use.Known() {
				f.open(at, n.ID(), use, false)
				f.staticNamed(n)
			}
		case analyzer.UseCallable:
			f.madeCallable(n, use)
		case analyzer.UseCall, analyzer.UseImplicitCall:
			f.called(n, use)
		}
	}
}

// takes notes the closures written in a call that nothing else gets hold of.
func (f *flowReader) takes(n ast.Node, uses []analyzer.Use) {
	call, ok := ast.As[ast.Call](n)
	if !ok {
		return
	}
	f.taken[call.Callee().ID()] = true
	for _, use := range uses {
		fn, ok := f.in.Function(use.Name)
		if use.Kind != analyzer.UseCall || use.Class != token.TextNone || !ok || fn.File().Path() != builtins.Path || slices.Contains(keepsCallables, use.Name) {
			continue
		}
		for _, arg := range call.Args().Args().All() {
			if !arg.Value().IsNil() {
				f.taken[arg.Value().ID()] = slices.ContainsFunc(uses, func(by analyzer.Use) bool {
					return by.Kind == analyzer.UseImplicitCall && by.Closure == arg.Value().ID()
				})
			}
		}
	}
}

// bindable follows what a closure in a class does to $this, which may be bound to an object of
// another one.
func (f *flowReader) bindable(n ast.Node) {
	object, name, static := ast.MemberAccess(n)
	if code := f.now(); static || code.node.Kind() != ast.KindClosure || code.class == token.TextNone || !codex.IsThis(object, f.seen.Src) {
		return
	}
	at := f.value(n.ID())
	named, ok := codex.MemberName(name, f.seen.Src)
	switch {
	case !ok:
	case n.Kind() == ast.KindPropertyFetch:
		bound := cellKey{kind: cellBound, name: named}
		f.anywhere(bound, at, FlowProperty)
		f.anywhere(f.atNode(cellWritten, n.ID()), bound, FlowProperty)
	case !ast.ArgsOf(n).CreatesClosure():
		f.callsAny(n, callsOfBound+strings.ToLower(named), 0)
	}
}

// binds leads what closures do to $this to the members of an object that one is bound to.
func (f *flowReader) binds(object ast.Expr) {
	classes, _ := objectsIn(f.seen.TypeOf(object.ID()))
	for _, class := range classes {
		k, ok := f.in.Class(class)
		if !ok {
			continue
		}
		for look := range k.Members() {
			m := look.Member()
			if m.File().Path() == builtins.Path {
				continue
			}
			switch m.Kind() {
			case symbols.Property:
				property, _ := f.property(look.Declaring().Name(), m.Name())
				bound := cellKey{kind: cellBound, name: m.Name()}
				f.anywhere(bound, property, FlowProperty)
				f.anywhere(property, bound, FlowProperty)
			case symbols.Method:
				f.answersAny(calleeOf(m), callsOfBound+strings.ToLower(m.Name()))
			}
		}
	}
}

// rebinds follows a call of the method of a name if it is one of Closure that binds it.
func (f *flowReader) rebinds(n ast.Node, method string) {
	if i, ok := boundObject[method]; ok && i < ast.ArgsOf(n).Args().Len() {
		f.binds(ast.ArgsOf(n).Args().At(i).Value())
	}
}

// answersAny notes that calls of which only the kind is known may run code.
func (f *flowReader) answersAny(c flowCallee, calls string) {
	for i, p := range c.params {
		f.givenByAny(c.param(p, cellParam), i, p.variadic, calls)
	}
	f.anywhere(c.returned(), cellKey{kind: cellAnswers, name: calls}, FlowResult)
}

// boundObject gives the argument of a method of Closure that is the object to bind it to.
var boundObject = map[string]int{token.TextCallClosure: 0, token.TextBindTo: 0, token.TextBind: 1}

// staticUnknown follows a static property or a constant of a class that is computed or not
// declared.
func (f *flowReader) staticUnknown(n ast.Node, kind analyzer.UseKind) {
	use := analyzer.Use{Kind: kind, Why: analyzer.UnknownName}
	receiver, _, _ := ast.MemberAccess(n)
	if class, written := codex.ClassOf(receiver, codex.Source{Path: f.path, Text: f.seen.Src, Names: f.seen.Names}); written {
		use.Why, use.Class = analyzer.UnknownClass, class.Name
	}
	f.open(f.value(n.ID()), n.ID(), use, false)
	f.open(f.atNode(cellWritten, n.ID()), n.ID(), use, true)
	f.staticNamed(n)
}

// undeclared follows the use of a member that the class of the object does not have: that of
// another class, for a closure that is bound to one of its objects.
func (f *flowReader) undeclared(n ast.Node) {
	switch n.Kind() {
	case ast.KindPropertyFetch:
		f.dynamic(n)
	case ast.KindStaticPropertyFetch:
		f.staticUnknown(n, analyzer.UseRead)
	case ast.KindClassConstFetch:
		if f.memberNamed(n) != namedItem(token.TextClass) {
			f.staticUnknown(n, analyzer.UseConstant)
		}
	case ast.KindMethodCall:
		if text, ok := codex.MemberName(ast.Narrow[ast.MethodCall](n).Name(), f.seen.Src); ok && !ast.ArgsOf(n).CreatesClosure() {
			f.calledUnknown(n, analyzer.Use{Kind: analyzer.UseCall, Why: analyzer.UnknownValue, Method: text})
		}
	}
}

func (f *flowReader) access(n ast.Node, use analyzer.Use) {
	at, written := f.value(n.ID()), f.atNode(cellWritten, n.ID())
	reads := use.Kind != analyzer.UseWrite || f.refers[n.ID()]
	writes := use.Kind == analyzer.UseWrite || f.refers[n.ID()]
	of, declared := use.Declared(f.in)
	if declared && of.Member.File().Path() != builtins.Path {
		property, _ := f.property(of.Class.Name(), of.Member.Name())
		if reads {
			f.anywhere(property, at, FlowProperty)
		}
		if writes {
			f.anywhere(written, property, FlowProperty)
		}
		return
	}
	if use.Why == analyzer.UnknownClass {
		f.open(at, n.ID(), use, false)
		f.open(written, n.ID(), use, true)
	}
	f.dynamic(n)
}

// dynamic follows a property that no class declares, or of which the class or the name is not
// known: through all that the objects may hold under the name.
func (f *flowReader) dynamic(n ast.Node) {
	at, written := f.value(n.ID()), f.atNode(cellWritten, n.ID())
	object, _, static := ast.MemberAccess(n)
	if static {
		f.staticNamed(n)
		return
	}
	item := f.memberNamed(n)
	classes, mixed := objectsIn(f.seen.TypeOf(object.ID()))
	if mixed || len(classes) == 0 {
		classes = []string{anyClass}
	}
	for _, class := range classes {
		f.readsHeld(class, at, flowOutOf, item)
		f.writesHeld(class, written, flowInto, item)
	}
	f.outOf(f.valueOf(object), at, item)
}

// memberNamed gives the item that a member is under in what an object or anyStatic holds.
func (f *flowReader) memberNamed(n ast.Node) keyedItem {
	_, name, _ := ast.MemberAccess(n)
	if text, ok := codex.MemberName(name, f.seen.Src); ok {
		return namedItem(text)
	}
	if v, ok := ast.As[ast.Variable](name); ok && n.Kind() == ast.KindStaticPropertyFetch {
		return namedItem(ast.VariableName(f.seen.Src, v))
	}
	return f.keyOf(name)
}

// staticNamed follows a static property or a constant of a class that is not known.
func (f *flowReader) staticNamed(n ast.Node) {
	item := f.memberNamed(n)
	f.readsStatic(f.value(n.ID()), flowOutOf, item)
	f.writesStatic(f.atNode(cellWritten, n.ID()), flowInto, item)
}

// madeCallable notes that calls may run code of which only the kind is known there.
func (f *flowReader) madeCallable(n ast.Node, use analyzer.Use) {
	of, ok := use.Declared(f.in)
	if !ok || of.Member.File().Path() == builtins.Path {
		return
	}
	c := calleeOf(of.Member)
	f.answersAny(c, callsOfCallables)
	for _, p := range c.params {
		for _, bound := range ast.ArgsOf(n).Args().All() {
			if ast.ArgsOf(n).CreatesClosure() && !bound.Value().IsNil() {
				f.anywhere(f.valueOf(bound.Value()), c.param(p, cellParam), FlowArgument)
			}
		}
	}
}

// called follows a call of one function, by the code or by PHP itself.
func (f *flowReader) called(n ast.Node, use analyzer.Use) {
	switch {
	case use.Closure != 0:
		f.runsCode(n, use, f.closure(use.Closure))
		return
	case !use.Known():
		f.calledUnknown(n, use)
		return
	}
	of, ok := use.Declared(f.in)
	if !ok {
		f.calledUnknown(n, use)
		return
	}
	if accessor, ok := use.Hook(); ok {
		at := cellKey{path: of.Class.Name(), name: of.Member.Name()}
		if accessor == token.TextHookGet {
			at.kind = cellHookGet
			f.anywhere(at, f.value(n.ID()), FlowResult)
		} else {
			at.kind = cellHookSet
			f.anywhere(f.atNode(cellWritten, n.ID()), at, FlowArgument)
		}
		return
	}
	file := of.Member.File().Path()
	if file == builtins.Path {
		f.runsBuiltin(n, use)
	} else if bodiless := of.Class != (codex.ClassLike{}) && (of.Member.Flags()&symbols.Abstract != 0 || of.Class.Kind() == symbols.Interface); !bodiless {
		f.runsMember(n, use, of.Member)
	}
	if use.Class == token.TextNone || runsNamed(n, f.seen.Src) {
		return
	}
	overrides, _ := f.in.Overrides(use.Class, use.Name)
	for _, look := range overrides {
		if m := look.Member(); m.Flags()&symbols.Abstract == 0 && m.File().Path() != builtins.Path {
			f.runsMember(n, use, m)
		}
	}
}

func (f *flowReader) runsMember(n ast.Node, use analyzer.Use, m codex.Member) {
	if !f.s.analysed(m.File().Path()) {
		f.elsewhere(n, analyzer.Use{Kind: use.Kind, Why: analyzer.UnknownBody, Class: use.Class, Method: m.Name()})
		return
	}
	c := calleeOf(m)
	c.method = m.Name()
	f.runsCode(n, use, c)
}

// calledUnknown follows a call of code that is not known: into all methods of its name, or into
// all code of its kind.
func (f *flowReader) calledUnknown(n ast.Node, use analyzer.Use) {
	if use.Method != token.TextNone && (use.Why == analyzer.UnknownValue || use.Why == analyzer.UnknownHeld) {
		classes, _ := f.in.Having(use.Method)
		for _, k := range classes {
			if look, ok := k.Method(use.Method); ok && look.Member().File().Path() != builtins.Path && look.Member().Flags()&symbols.Abstract == 0 {
				f.runsMember(n, use, look.Member())
			}
		}
		if use.Kind == analyzer.UseImplicitCall {
			return
		}
		f.elsewhere(n, use)
		if f.rebinds(n, use.Method); use.Method == token.TextCallClosure {
			f.callsAny(n, callsOfCallables, 1)
		}
		return
	}
	f.elsewhere(n, use)
	calls := callsOfCallables
	switch {
	case use.Why != analyzer.UnknownName && use.Why != analyzer.UnknownCallable && use.Why != analyzer.UnknownValue:
		return
	case n.Kind() == ast.KindNew:
		calls = callsOfConstructors
	case use.Why == analyzer.UnknownName:
		calls = callsOfMethods
	}
	first := 0
	if _, name, _ := ast.MemberAccess(n); !name.IsNil() && token.EqualFoldASCII(name.Span().Text(f.seen.Src), token.TextCallClosure) {
		first = 1
	}
	f.callsAny(n, calls, first)
}

// callsAny gives the arguments of a call from the first on to code of which only the kind is
// known, and takes what that returns.
func (f *flowReader) callsAny(n ast.Node, calls string, first int) {
	to := cellKey{kind: cellCalls, name: calls}
	if left, ok := piped(n); ok {
		f.connect(keyedEdge{from: f.valueOf(left), to: to, site: f.value(n.ID()), item: itemAt(0), op: flowInto, kind: FlowArgument, pass: passAnywhere})
	}
	for i, arg := range ast.ArgsOf(n).Args().All() {
		if i < first {
			continue
		}
		i -= first
		e := keyedEdge{from: f.valueOf(arg.Value()), to: to, site: f.value(n.ID()), item: itemAt(i), op: flowInto, kind: FlowArgument, pass: passAnywhere}
		switch {
		case arg.Unpack():
			e.op = flowSame
		case !arg.Name().IsNil():
			e.item = keyedItem{}
		}
		f.connect(e)
	}
	if n.Kind() != ast.KindNew {
		f.anywhere(cellKey{kind: cellAnswers, name: calls}, f.value(n.ID()), FlowResult)
	}
}

// elsewhere notes that a node runs code that is not there to follow, which may give back what it
// is given.
func (f *flowReader) elsewhere(n ast.Node, use analyzer.Use) {
	at := f.value(n.ID())
	f.open(at, n.ID(), use, false)
	if left, ok := piped(n); ok {
		f.makes(f.valueOf(left), at)
		f.open(f.valueOf(left), n.ID(), use, true)
	}
	if f.refers[n.ID()] {
		f.open(f.atNode(cellWritten, n.ID()), n.ID(), use, true)
	}
	for _, arg := range ast.ArgsOf(n).Args().All() {
		value := f.valueOf(arg.Value())
		f.makes(value, at)
		f.open(value, n.ID(), use, true)
		f.writesArgument(n, arg)
		f.open(f.value(arg.ID()), n.ID(), use, false)
		for _, calls := range [...]string{callsOfCallables, callsOfMethods, callsOfConstructors} {
			f.connect(keyedEdge{from: cellKey{kind: cellAnswers, name: calls + byReference}, to: f.value(arg.ID()), op: flowOutOf, kind: FlowArgument, pass: passAnywhere})
		}
	}
	if object, _, static := ast.MemberAccess(n); !object.IsNil() && !static {
		f.makes(f.valueOf(object), at)
	}
}

// writesArgument follows what a call writes to an argument that it takes by reference.
func (f *flowReader) writesArgument(call ast.Node, arg ast.Arg) {
	switch codex.OffsetsRemoved(arg.Value()).Kind() {
	case ast.KindVariable, ast.KindPropertyFetch, ast.KindStaticPropertyFetch, ast.KindVariableVariable:
		if of := (flowGiven{call.ID(), arg.ID()}); !f.given[of] {
			f.given[of] = true
			f.write(f.value(arg.ID()), arg.Value(), FlowArgument)
		}
	}
}

type flowGiven struct{ call, arg ast.NodeID }

// piped gives what |> gives to the callable on its right, as the only argument.
func piped(n ast.Node) (ast.Expr, bool) {
	b, ok := ast.As[ast.Binary](n)
	if !ok || b.Op() != token.Pipe {
		return ast.Expr{}, false
	}
	return b.Left(), true
}

// runsCode follows a call into code of the project and back.
func (f *flowReader) runsCode(n ast.Node, use analyzer.Use, c flowCallee) {
	at := f.value(n.ID())
	args := ast.ArgsOf(n)
	direct := use.Kind == analyzer.UseCall
	if !direct && token.EqualFoldASCII(c.method, token.TextToString) {
		f.converted(n, c)
		return
	}
	switch {
	case direct && (token.EqualFoldASCII(c.method, token.TextCall) || token.EqualFoldASCII(c.method, token.TextCallStatic)) && !namesMethod(n, c.method, f.seen.Src):
		f.forwarded(args, c, at)
	case direct:
		f.arguments(n, args, c)
	default:
		f.handedOn(n, args, c)
	}
	if object, _, static := ast.MemberAccess(n); !object.IsNil() && !static && direct {
		f.connect(keyedEdge{from: f.valueOf(object), to: cellKey{kind: cellThis, path: c.path, at: c.start}, site: at, kind: FlowArgument, pass: passCall})
	}
	if n.Kind() == ast.KindNew {
		if direct {
			f.connect(keyedEdge{from: at, to: cellKey{kind: cellThis, path: c.path, at: c.start}, site: at, kind: FlowArgument, pass: passCall})
		}
		return
	}
	f.answers(n, use, c)
	if f.refers[n.ID()] {
		f.anywhere(f.atNode(cellWritten, n.ID()), cellKey{kind: cellReturnIn, path: c.path, at: c.start}, FlowShares)
	}
}

// converted follows the text that PHP makes of an object to the expression that gives the object,
// or to what is written to a property.
func (f *flowReader) converted(n ast.Node, c flowCallee) {
	site := f.value(n.ID())
	from := func(at cellKey) {
		f.connect(keyedEdge{from: c.returned(), to: at, site: site, op: flowMade, kind: FlowComputes, pass: passReturn})
		f.connect(keyedEdge{from: at, to: cellKey{kind: cellThis, path: c.path, at: c.start}, site: site, kind: FlowArgument, pass: passCall})
	}
	if n.Kind() == ast.KindPropertyFetch || n.Kind() == ast.KindStaticPropertyFetch {
		from(f.atNode(cellWritten, n.ID()))
		return
	}
	ast.Children(n, func(part ast.Node) {
		if e, ok := ast.As[ast.Expr](part); ok {
			from(f.valueOf(e))
		}
	})
	for _, arg := range ast.ArgsOf(n).Args().All() {
		if !arg.Value().IsNil() {
			from(f.valueOf(arg.Value()))
		}
	}
}

func namesMethod(n ast.Node, method, src string) bool {
	_, name, _ := ast.MemberAccess(n)
	return !name.IsNil() && token.EqualFoldASCII(name.Span().Text(src), method)
}

// answers follows what code returns to the node that runs it.
func (f *flowReader) answers(n ast.Node, use analyzer.Use, c flowCallee) {
	at := f.value(n.ID())
	e := keyedEdge{from: c.returned(), to: at, site: at, kind: FlowResult, pass: passReturn}
	if n.Kind() == ast.KindForeach || n.Kind() == ast.KindArrayItem {
		switch {
		case token.EqualFoldASCII(c.method, methodGetIterator):
			if n.Kind() == ast.KindForeach {
				e.op = flowOutOf
				key := e
				key.to, key.item = f.atNode(cellLoopKey, n.ID()), keyedItem{id: theKeys}
				f.connect(key)
			}
		case token.EqualFoldASCII(c.method, methodKey):
			e.to = f.atNode(cellLoopKey, n.ID())
		case !token.EqualFoldASCII(c.method, methodCurrent):
			return
		}
	} else if use.Kind == analyzer.UseImplicitCall && !ast.ArgsOf(n).IsNil() {
		e.op = flowMade
	}
	f.connect(e)
}

func (f *flowReader) arguments(n ast.Node, args ast.ArgList, c flowCallee) {
	site := f.value(n.ID())
	if left, ok := piped(n); ok && len(c.params) > 0 {
		e := keyedEdge{from: f.valueOf(left), to: c.param(c.params[0], cellParam), site: site, item: itemAt(0), kind: FlowArgument, pass: passCall}
		if c.params[0].variadic {
			e.op = flowInto
		}
		f.connect(e)
	}
	for i, arg := range args.Args().All() {
		value := f.valueOf(arg.Value())
		if !arg.Name().IsNil() {
			f.argumentNamed(site, arg, c)
			continue
		}
		if i >= len(c.params) && (len(c.params) == 0 || !c.params[len(c.params)-1].variadic) {
			extra := cellKey{kind: cellExtra, path: c.path, at: c.start}
			e := keyedEdge{from: value, to: extra, site: site, item: itemAt(i), op: flowInto, kind: FlowArgument, pass: passCall}
			if arg.Unpack() {
				e.op = flowSame
			}
			f.connect(e)
			continue
		}
		for j, p := range c.params[min(i, len(c.params)-1):] {
			at := min(i, len(c.params)-1) + j
			e := keyedEdge{from: value, to: c.param(p, cellParam), site: site, kind: FlowArgument, pass: passCall}
			switch {
			case arg.Unpack() && p.variadic:
			case arg.Unpack():
				e.op, e.item = flowOutOf, itemAt(at-i)
				f.connect(e)
				e.item = namedItem(p.name)
			case p.variadic:
				e.op, e.item = flowInto, itemAt(i-at)
			}
			f.connect(e)
			if p.byRef {
				f.referred(n, arg, c, p)
			}
			if !arg.Unpack() {
				break
			}
		}
	}
}

func (f *flowReader) argumentNamed(site cellKey, arg ast.Arg, c flowCallee) {
	name := arg.Name().Span().Text(f.seen.Src)
	for _, p := range c.params {
		if p.name != name && !p.variadic {
			continue
		}
		e := keyedEdge{from: f.valueOf(arg.Value()), to: c.param(p, cellParam), site: site, kind: FlowArgument, pass: passCall}
		if p.variadic {
			e.op, e.item = flowInto, namedItem(name)
		}
		f.connect(e)
		if p.byRef {
			f.referred(f.seen.Tree.Node(ast.NodeID(site.at)), arg, c, p)
		}
		return
	}
}

// referred follows what code leaves in a parameter that it takes by reference.
func (f *flowReader) referred(n ast.Node, arg ast.Arg, c flowCallee, p flowParam) {
	e := keyedEdge{from: c.param(p, cellParamOut), to: f.value(arg.ID()), site: f.value(n.ID()), kind: FlowArgument, pass: passReturn}
	if p.variadic {
		e.op = flowOutOf
	}
	f.connect(e)
	f.writesArgument(n, arg)
}

// forwarded gives __call() the arguments as a list.
func (f *flowReader) forwarded(args ast.ArgList, c flowCallee, site cellKey) {
	if len(c.params) < 2 {
		return
	}
	to := c.param(c.params[1], cellParam)
	for i, arg := range args.Args().All() {
		e := keyedEdge{from: f.valueOf(arg.Value()), to: to, site: site, item: itemAt(i), op: flowInto, kind: FlowArgument, pass: passCall}
		switch {
		case arg.Unpack():
			e.op = flowSame
		case !arg.Name().IsNil():
			e.item = namedItem(arg.Name().Span().Text(f.seen.Src))
		}
		f.connect(e)
	}
	if _, name, _ := ast.MemberAccess(f.seen.Tree.Node(ast.NodeID(site.at))); !name.IsNil() {
		f.connect(keyedEdge{from: f.valueOf(name), to: c.param(c.params[0], cellParam), site: site, kind: FlowArgument, pass: passCall})
	}
}

// handedOn follows a call that PHP makes by itself: any parameter may be any of what the node
// has, or be made of it.
func (f *flowReader) handedOn(n ast.Node, args ast.ArgList, c flowCallee) {
	site := f.value(n.ID())
	for i, p := range c.params {
		to := c.param(p, cellParam)
		give := func(from cellKey, op flowOp) {
			f.connect(keyedEdge{from: from, to: to, site: site, op: op, kind: FlowArgument, pass: passCall})
		}
		last := i == len(c.params)-1 && i > 0
		if d, ok := ast.As[ast.ArrayDimFetch](n); ok {
			if last {
				give(f.atNode(cellWritten, n.ID()), flowSame)
			} else if !d.Dim().IsNil() {
				give(f.valueOf(d.Dim()), flowSame)
			}
			continue
		}
		if _, name, _ := ast.MemberAccess(n); args.IsNil() && !name.IsNil() {
			if last {
				give(f.atNode(cellWritten, n.ID()), flowSame)
			} else {
				give(f.valueOf(name), flowSame)
			}
			continue
		}
		if args.IsNil() {
			ast.Children(n, func(part ast.Node) {
				if e, ok := ast.As[ast.Expr](part); ok {
					give(f.valueOf(e), flowMade)
				}
			})
		}
		for _, arg := range args.Args().All() {
			if arg.Value().Kind() != ast.KindClosure && arg.Value().Kind() != ast.KindArrowFunction {
				give(f.valueOf(arg.Value()), flowMade)
			}
			if p.byRef {
				f.connect(keyedEdge{from: c.param(p, cellParamOut), to: f.value(arg.ID()), site: site, op: flowMade, kind: FlowArgument, pass: passReturn})
			}
		}
	}
	if len(c.params) > 0 && f.callsAgain(n) {
		f.connect(keyedEdge{from: c.returned(), to: c.param(c.params[0], cellParam), op: flowSame, kind: FlowArgument, pass: passAnywhere})
	}
}

// callsAgain tells of a function that gives its callback what that returned before.
func (f *flowReader) callsAgain(n ast.Node) bool {
	for _, use := range f.seen.Uses(n.ID()) {
		if use.Kind == analyzer.UseCall && use.Class == token.TextNone && use.Name == functionReduce {
			return true
		}
	}
	return false
}

// receives follows what a call of PHP's own does with the variables around it.
func (f *flowReader) receives(n ast.Node) {
	for _, use := range f.seen.Uses(n.ID()) {
		if use.Kind != analyzer.UseCall || use.Class != token.TextNone {
			continue
		}
		at, args := f.value(n.ID()), ast.ArgsOf(n).Args()
		switch use.Name {
		case token.TextExtract:
			f.unnamed(args, f.inCode(cellScopeIn))
		case token.TextCompact:
			f.compacted(args, at)
		case token.TextGetDefinedVars:
			f.exports[f.now().at] = true
			f.anywhere(f.inCode(cellScopeOut), at, FlowIs)
		case token.TextFuncGetArgs, token.TextFuncGetArg:
			f.allArguments(at)
		case token.TextDefine:
			if args.Len() > 1 {
				if name := f.keyOf(args.At(0).Value()); name.id == namedItems {
					f.anywhere(f.valueOf(args.At(1).Value()), f.globalConstant(name.name), FlowConstant)
				}
			}
		case token.TextConstantFunction:
			if args.Len() > 0 {
				if name := f.keyOf(args.At(0).Value()); name.id == namedItems && !strings.Contains(name.name, token.TextDoubleColon) {
					f.anywhere(cellKey{kind: cellConstant, name: name.name}, at, FlowConstant)
				} else {
					f.open(at, n.ID(), analyzer.Use{Kind: analyzer.UseConstant, Why: analyzer.UnknownName}, false)
					f.readsStatic(at, flowOutOf, keyedItem{})
				}
			}
		}
	}
}

func (f *flowReader) unnamed(args ast.Nodes[ast.Arg], in cellKey) {
	for _, arg := range args.All() {
		e := keyedEdge{from: f.valueOf(arg.Value()), to: in, kind: FlowIs}
		if args.Len() > 1 {
			e.op = flowMade
		}
		f.connect(e)
	}
}

func (f *flowReader) compacted(args ast.Nodes[ast.Arg], to cellKey) {
	for _, arg := range args.All() {
		name := f.keyOf(arg.Value())
		if name.id != namedItems {
			f.exports[f.now().at] = true
			f.anywhere(f.inCode(cellScopeOut), to, FlowIs)
			continue
		}
		of := flowVariable{f.now().at, name.name}
		f.named[of] = true
		f.connect(keyedEdge{from: f.variable(of), to: to, item: name, op: flowInto, kind: FlowItem, pass: passAnywhere})
	}
}

func (f *flowReader) allArguments(to cellKey) {
	for i, p := range ast.ParamsOf(f.now().node).All() {
		f.into(cellKey{kind: cellParam, path: f.path, at: p.Span().Start}, to, itemAt(i))
	}
	f.same(f.runs(cellExtra), to, FlowIs)
}

// runsBuiltin follows a call of a function or method of PHP: its result is made of what it
// is given, as is what it writes to an argument.
func (f *flowReader) runsBuiltin(n ast.Node, use analyzer.Use) {
	at, args := f.value(n.ID()), ast.ArgsOf(n).Args()
	if use.Class != token.TextNone {
		f.runsBuiltinMethod(n, use)
	} else if fn, ok := f.in.Function(use.Name); ok {
		if use.Name == functionClassVars {
			f.readsHeld(anyClass, at, flowMade, keyedItem{})
			f.readsStatic(at, flowMade, keyedItem{})
		}
		if use.Name == functionUnserialize {
			made := analyzer.Use{Kind: analyzer.UseWrite, Why: analyzer.UnknownHeld}
			f.open(at, n.ID(), made, true)
			f.class(anyClass)
			f.open(cellKey{kind: cellHeldIn, path: anyClass}, n.ID(), made, false)
		}
		f.writesArguments(n, fn)
	}
	reads := use.Class == token.TextNone && slices.Contains(readsProperties, use.Name)
	if left, ok := piped(n); ok {
		f.makes(f.valueOf(left), at)
		f.handsOver(left, n, reads)
	}
	for _, arg := range args.All() {
		value := f.valueOf(arg.Value())
		if use.Kind == analyzer.UseCall && !reuses(use) {
			f.makes(value, at)
		}
		if use.Kind == analyzer.UseCall {
			f.handsOver(arg.Value(), n, reads)
		}
	}
}

// reuses tells of the functions whose result Flow follows by itself.
func reuses(use analyzer.Use) bool {
	return use.Class == token.TextNone && (use.Name == token.TextCompact || use.Name == token.TextExtract)
}

// handsOver takes what the objects that a function of PHP is given hold.
func (f *flowReader) handsOver(value ast.Expr, n ast.Node, reads bool) {
	classes, mixed := objectsIn(f.seen.TypeOf(value.ID()))
	for _, class := range classes {
		if reads || f.ofPHP(class) {
			f.readsHeld(class, f.value(n.ID()), flowMade, keyedItem{})
		}
	}
	if mixed && reads {
		unknown := analyzer.Use{Kind: analyzer.UseRead, Why: analyzer.UnknownValue}
		f.open(f.value(n.ID()), n.ID(), unknown, false)
		f.open(cellKey{kind: cellHeldOutBelow, path: anyClass}, n.ID(), unknown, true)
	}
}

func (f *flowReader) heldBy(value ast.Expr, to cellKey) {
	classes, _ := objectsIn(f.seen.TypeOf(value.ID()))
	for _, class := range classes {
		f.readsHeld(class, to, flowSame, keyedItem{})
	}
}

func (f *flowReader) writesArguments(n ast.Node, m codex.Member) {
	args := ast.ArgsOf(n).Args()
	for i, arg := range args.All() {
		at := min(i, m.NumParams()-1)
		if at < 0 || m.Param(at).Flags()&symbols.ByRef == 0 {
			continue
		}
		for _, other := range args.All() {
			f.makes(f.valueOf(other.Value()), f.value(arg.ID()))
		}
		f.writesArgument(n, arg)
	}
}

// reflectsValues tells of the methods of reflection that read or write what members hold.
func reflectsValues(method string) bool {
	return slices.ContainsFunc(membersReflected, func(held string) bool { return strings.Contains(method, held) })
}

// runsBuiltinMethod follows what an object of PHP keeps of what it is given.
func (f *flowReader) runsBuiltinMethod(n ast.Node, use analyzer.Use) {
	at := f.value(n.ID())
	reflects := strings.HasPrefix(use.Class, reflections) && reflectsValues(use.Name)
	if of, ok := use.Declared(f.in); ok {
		f.writesArguments(n, of.Member)
	}
	for _, arg := range ast.ArgsOf(n).Args().All() {
		f.writesHeld(use.Class, f.valueOf(arg.Value()), flowMade, keyedItem{})
		if reflects {
			f.writesHeld(anyClass, f.valueOf(arg.Value()), flowMade, keyedItem{})
			f.writesStatic(f.valueOf(arg.Value()), flowMade, keyedItem{})
		}
		if token.EqualFoldASCII(use.Name, methodSend) {
			f.anywhere(f.valueOf(arg.Value()), cellKey{kind: cellSent}, FlowArgument)
		}
	}
	if use.Class == token.TextClosure {
		f.rebinds(n, use.Name)
	}
	if use.Name == methodFetchObject || use.Name == methodFetchObjectOf {
		f.writesHeld(anyClass, at, flowMade, keyedItem{})
	}
	if n.Kind() == ast.KindNew {
		return
	}
	if n.Kind() == ast.KindForeach {
		f.readsHeld(use.Class, at, flowMade, keyedItem{})
		f.readsHeld(use.Class, f.atNode(cellLoopKey, n.ID()), flowMade, keyedItem{})
		return
	}
	f.readsHeld(use.Class, at, flowMade, keyedItem{})
	if reflects {
		f.readsHeld(anyClass, at, flowMade, keyedItem{})
		f.readsStatic(at, flowMade, keyedItem{})
	}
	object, _, static := ast.MemberAccess(n)
	if object.IsNil() || static {
		return
	}
	switch {
	case token.EqualFoldASCII(use.Name, methodCurrent), token.EqualFoldASCII(use.Name, methodSend):
		f.outOf(f.valueOf(object), at, keyedItem{})
	case token.EqualFoldASCII(use.Name, methodKey):
		f.outOf(f.valueOf(object), at, keyedItem{id: theKeys})
	case token.EqualFoldASCII(use.Name, methodGetReturn):
		f.outOf(f.valueOf(object), at, namedItem(returnedItem))
	default:
		f.makes(f.valueOf(object), at)
	}
}
