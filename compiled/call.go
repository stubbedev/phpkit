package compiled

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

func (a arity) takes(n int) bool { return a.least <= n && n <= a.most }

func (c *compiler) inFunction() bool { return c.unit.kind != branches.UnitFile }

func (c *compiler) inClosure() bool {
	return c.unit.kind == branches.UnitClosure || c.unit.kind == branches.UnitArrowFunction
}

func isPlainList(args ast.ArgList) bool {
	if args.IsNil() || args.CreatesClosure() {
		return false
	}
	for _, arg := range args.Args().All() {
		if arg.Unpack() || !arg.Name().IsNil() {
			return false
		}
	}
	return true
}

// arguments are those of a call. The value that |> passes comes with none that is written.
type arguments struct {
	list  ast.ArgList
	piped bool
}

func (c *compiler) call(n ast.Call, by use) operand {
	return c.calls(n.Callee(), arguments{list: n.Args()}, by)
}

func (c *compiler) calls(to ast.Expr, args arguments, by use) operand {
	at := c.line
	if !c.isNamed(to) {
		c.expr(to)
		c.emit()
		return c.passes(args, callee{}, c.lineAt(args.list.Span().Start))
	}
	name, found := c.callName(to)
	if !found {
		c.emit()
		return c.passes(args, callee{}, at)
	}
	return c.callNamed(name, args, by)
}

func (c *compiler) callName(to ast.Expr) (names.Resolved, bool) {
	if n, ok := ast.As[ast.ConstFetch](to); ok {
		return c.Names.Lookup(n.Name().ID())
	}
	return c.Names.Lookup(to.ID())
}

func (c *compiler) callNamed(name names.Resolved, args arguments, by use) operand {
	at := c.line
	if name.Fallback {
		global := token.ToLowerASCII(name.Global())
		if global == token.TextAssert && !args.list.CreatesClosure() {
			return c.assert(args, callee{}, at)
		}
		return c.callEither(global, args, by, at)
	}
	f, ofPHP := c.functionNamed(name)
	lowered := token.ToLowerASCII(name.Name)
	switch {
	case !f.known:
	case lowered == token.TextAssert && !args.list.CreatesClosure():
		return c.assert(args, f, at)
	case ofPHP && !args.piped && isPlainList(args.list):
		if result, ok := c.special(lowered, args.list, by); ok {
			return result
		}
	}
	c.emit()
	return c.passes(args, f, at)
}

// callEither calls a function of the namespace, or the global one of PHP if there is none. For one
// that takes no frame PHP compiles both calls, with the arguments of each.
func (c *compiler) callEither(global string, args arguments, by use, at uint32) operand {
	_, known := c.builtin(global)
	twice := known && !c.unit.frameless && by == reads && !args.piped && isPlainList(args.list) && frameless[global].takes(args.list.Args().Len()) && frameless[global] != arity{}
	if twice {
		c.unit.frameless = true
		c.emit()
	}
	c.emit()
	result := c.passes(args, callee{}, at)
	if twice {
		c.line = at
		c.emit()
		repeated := c.repeated
		c.repeated = true
		c.framelessCall(args.list, at)
		c.repeated = repeated
		c.unit.frameless = false
	}
	return result
}

func (c *compiler) framelessCall(args ast.ArgList, at uint32) {
	for _, arg := range args.Args().All() {
		c.expr(arg.Value())
	}
	c.emitAt(at)
}

// passes compiles the arguments and the call itself, which is on the line at.
func (c *compiler) passes(args arguments, f callee, at uint32) operand {
	if args.list.CreatesClosure() && !args.piped {
		c.emit()
		return temporary
	}
	c.arguments(args, f)
	c.emitAt(at)
	return operand{kind: isVariable}
}

func (c *compiler) arguments(args arguments, f callee) {
	if args.piped {
		if !f.known || f.mode(0) == byReference {
			c.emit()
		}
		return
	}
	if args.list.IsNil() {
		return
	}
	all := args.list.Args()
	line := c.argumentsLine(args.list)
	undefined := false
	for i, arg := range all.All() {
		value := arg.Value()
		if arg.Unpack() {
			f, undefined = callee{}, true
			c.expr(value)
			continue
		}
		by, known := f.mode(i), f.known
		if !arg.Name().IsNil() {
			by, known, undefined = byValue, false, true
		}
		c.argument(value, by, known, line)
	}
	if undefined {
		c.emit()
	}
}

func (c *compiler) argumentsLine(args ast.ArgList) uint32 {
	all := args.Args()
	if all.Len() == 0 {
		return c.lineAt(args.Span().End - 1)
	}
	if name := all.At(0).Name(); !name.IsNil() {
		return c.lineAt(name.Span().Start)
	}
	return c.lineOf(all.At(0).Value())
}

func (c *compiler) argument(x ast.Expr, by mode, known bool, line uint32) {
	switch {
	case c.isCall(x) || c.named(x, token.TextGlobals):
		if result := c.variable(x, reads); result.kind == isVariable && (!known || by != eitherWay) || result.kind != isVariable && (!known || by == byReference) {
			c.emit()
		}
	case c.isVariable(x) && !c.isNullsafe(x):
		c.passVariable(x, by, known, line)
	default:
		if result := c.expr(x); result.kind == isVariable && (!known || by != eitherWay) || result.kind != isVariable && (!known || by == byReference) {
			c.emit()
		}
	}
}

func (c *compiler) passVariable(x ast.Expr, by mode, known bool, line uint32) {
	switch {
	case known && by != byValue:
		c.variable(x, writes)
	case known:
		if c.variable(x, reads).kind == isLocal {
			c.emit()
		}
	case c.named(x, token.TextThis):
		c.line = line
		c.emit()
	case c.isLocal(x):
		c.line = line
	default:
		if x.Kind() == ast.KindVariable {
			c.line = line
		}
		c.emit()
		c.variable(x, passes)
		c.emit()
	}
}

// isNullsafe tells whether a ?-> decides on the whole of a variable.
func (c *compiler) isNullsafe(x ast.Expr) bool {
	for {
		switch x.Kind() {
		case ast.KindPropertyFetch:
			p := ast.Narrow[ast.PropertyFetch](x)
			if p.Nullsafe() {
				return true
			}
			x = p.Object()
		case ast.KindMethodCall:
			m := ast.Narrow[ast.MethodCall](x)
			if m.Nullsafe() {
				return true
			}
			x = m.Object()
		case ast.KindArrayDimFetch:
			x = ast.Narrow[ast.ArrayDimFetch](x).Array()
		default:
			return false
		}
	}
}

func (c *compiler) assert(args arguments, f callee, at uint32) operand {
	c.emit()
	line := c.line
	c.arguments(args, f)
	if args.list.Args().Len() == 1 {
		c.line = line
		if !f.known {
			c.emit()
		}
	}
	c.emitAt(at)
	return temporary
}

// special compiles a function that PHP has an instruction for.
func (c *compiler) special(name string, list ast.ArgList, by use) (operand, bool) {
	args := list.Args()
	n := args.Len()
	switch name {
	case token.TextClone:
		if n == 1 {
			c.expr(args.At(0).Value())
			c.emit()
			return temporary, true
		}
	case token.TextDefined:
		if n == 1 && args.At(0).Value().Kind() == ast.KindLiteral {
			return c.definedConstant(args.At(0).Value())
		}
	case token.TextFuncNumArgs, token.TextFuncGetArgs:
		if n == 0 && c.inFunction() {
			c.emit()
			return temporary, true
		}
	case functionArraySlice:
		if n == 2 && c.inFunction() && c.isFuncGetArgs(args.At(0).Value()) && args.At(1).Value().Kind() == ast.KindLiteral {
			c.emit()
			return temporary, true
		}
	case functionCallUserFunc:
		if n >= 1 {
			c.userCallee(args.At(0).Value())
			for i := 1; i < n; i++ {
				c.expr(args.At(i).Value())
				c.emit()
			}
			c.emit()
			return operand{kind: isVariable}, true
		}
	case functionCallUserArray:
		if n == 2 {
			c.userCallee(args.At(0).Value())
			c.expr(args.At(1).Value())
			c.emit()
			return operand{kind: isVariable}, true
		}
	case functionInArray:
		if (n == 2 || n == 3) && c.isLookup(args) {
			c.expr(args.At(0).Value())
			c.emit()
			return temporary, true
		}
	case token.TextSprintf:
		if result, ok := c.sprintf(args); ok {
			return result, true
		}
	}
	if of, ok := instructed[name]; ok && of.takes(n) && (by == reads || name != functionChr && name != functionOrd) {
		return c.instruction(name, args), true
	}
	if of, ok := frameless[name]; ok && of.takes(n) && by == reads {
		c.framelessCall(list, c.line)
		return temporary, true
	}
	return operand{}, false
}

func (c *compiler) instruction(name string, args ast.Nodes[ast.Arg]) operand {
	folds := false
	for _, arg := range args.All() {
		value := c.expr(arg.Value())
		switch name {
		case functionStrlen:
			folds = value.kind == isConstant && value.value.Kind() == consteval.String
		case functionChr:
			at, is := value.value.Int()
			folds = is && at >= 0 && at <= 255 && arg.Value().Kind() == ast.KindLiteral
		case functionOrd:
			folds = value.value.Kind() == consteval.String && arg.Value().Kind() == ast.KindLiteral
		}
		folds = folds && value.kind == isConstant
	}
	if folds {
		return constant(consteval.UnknownValue())
	}
	c.emit()
	return temporary
}

func (c *compiler) definedConstant(x ast.Expr) (operand, bool) {
	value, _ := c.fold(x)
	name, is := value.Text()
	if !is || name == token.TextNone || strings.ContainsAny(name, token.TextDoubleColon) || name[0] == token.CharBackslash {
		return operand{}, false
	}
	if _, known := c.ofPlatform(name); known {
		return constant(consteval.BoolValue(true)), true
	}
	c.emit()
	return temporary, true
}

func (c *compiler) isFuncGetArgs(x ast.Expr) bool {
	call, ok := ast.As[ast.Call](x)
	return ok && call.Args().Args().Len() == 0 && c.isNamed(call.Callee()) &&
		token.EqualFoldASCII(strings.TrimPrefix(call.Callee().Span().Text(c.Text), token.TextNamespaceSeparator), token.TextFuncGetArgs)
}

// userCallee compiles the callback of call_user_func(), and the start of the call.
func (c *compiler) userCallee(x ast.Expr) {
	if x.Kind() == ast.KindLiteral {
		value, _ := c.fold(x)
		if name, is := value.Text(); is {
			if _, known := c.builtin(name); known {
				c.emit()
				return
			}
		}
	}
	c.expr(x)
	c.emit()
}

// isLookup tells whether the array of in_array() is one that PHP can look the value up in.
func (c *compiler) isLookup(args ast.Nodes[ast.Arg]) bool {
	list, ok := ast.As[ast.Array](args.At(1).Value())
	if !ok {
		return false
	}
	strict := false
	if args.Len() == 3 {
		x := args.At(2).Value()
		value, folds := c.fold(x)
		if !folds || x.Kind() != ast.KindLiteral && x.Kind() != ast.KindConstFetch {
			return false
		}
		strict, _ = value.BoolCast()
	}
	if _, folds := c.fold(list.Expr()); !folds {
		c.replacedWithin(list.Expr())
		return false
	}
	for _, item := range list.Items().All() {
		if item.IsNil() || item.ByRef() || item.Unpack() {
			return false
		}
		value, _ := c.fold(item.Value())
		text, isText := value.Text()
		if !isText && (!strict || value.Kind() != consteval.Int) {
			return false
		}
		if _, numeric := consteval.NumericString(text); isText && !strict && numeric {
			return false
		}
	}
	return true
}

// longestFormat is how long the format of sprintf() is at most when PHP compiles it.
const longestFormat = 255

func (c *compiler) sprintf(args ast.Nodes[ast.Arg]) (operand, bool) {
	if args.Len() == 0 {
		return operand{}, false
	}
	value, folds := c.fold(args.At(0).Value())
	format, is := value.Text()
	if !folds || !is || len(format) > longestFormat {
		return operand{}, false
	}
	placeholders, casts := 0, false
	for i := 0; i < len(format); i++ {
		if format[i] != token.CharPercent {
			continue
		}
		if i++; i == len(format) {
			return operand{}, false
		}
		switch format[i] {
		case charDecimal:
			placeholders, casts = placeholders+1, true
		case charString:
			placeholders++
		case token.CharPercent:
		default:
			return operand{}, false
		}
	}
	if placeholders != args.Len()-1 {
		return operand{}, false
	}
	constants := 0
	for i := 1; i < args.Len(); i++ {
		if c.expr(args.At(i).Value()).kind == isConstant {
			constants++
		}
	}
	if placeholders == 0 || constants == 1 && !casts && len(format) == len(formatString) {
		return constant(consteval.UnknownValue()), true
	}
	c.emit()
	return temporary, true
}

const (
	charDecimal  = 'd'
	charString   = 's'
	formatString = "%s"
)

func (c *compiler) methodCall(n ast.MethodCall) operand {
	if c.object(n.Object(), reads) {
		if n.Nullsafe() {
			c.decide(JumpNullsafe, c.branchOf(n.ID(), branches.KindNullsafeMethodCall), branches.NullsafeValue, branches.NullsafeNull)
		}
	}
	return c.member(n.Name(), arguments{list: n.Args()}, c.ownMethod(n.Object(), n.Name()))
}

// member calls the method that a name or an expression gives.
func (c *compiler) member(name ast.Expr, args arguments, f callee) operand {
	at := c.lineOf(name)
	c.expr(name)
	c.emit()
	return c.passes(args, f, at)
}

// ownMethod gives a method of $this that no other class can override.
func (c *compiler) ownMethod(object, name ast.Expr) callee {
	if !c.named(object, token.TextThis) || !c.hasThis() || !c.scopeKnown() || name.Kind() != ast.KindIdentifierExpr {
		return callee{}
	}
	m, ok := c.declaredMethod(c.class.node, name.Span().Text(c.Text), c.class.at)
	if !ok || !hasModifier(m.Modifiers(), token.Private) && !hasModifier(m.Modifiers(), token.Final) {
		return callee{}
	}
	return written(m.Params())
}

// declaredMethod finds a method that a class declares up to a place.
func (c *compiler) declaredMethod(class ast.Node, name string, upTo uint32) (found ast.Method, ok bool) {
	ast.Children(class, func(n ast.Node) {
		if m, is := ast.As[ast.Method](n); is && n.Span().Start <= upTo && token.EqualFoldASCII(m.Name().Span().Text(c.Text), name) {
			found, ok = m, true
		}
	})
	return found, ok
}

func (c *compiler) staticCall(n ast.StaticCall) operand {
	c.classRef(n.Class())
	return c.member(n.Name(), arguments{list: n.Args()}, c.staticMethod(n))
}

func (c *compiler) staticMethod(n ast.StaticCall) callee {
	if !c.isNamed(n.Class()) || n.Name().Kind() != ast.KindIdentifierExpr {
		return callee{}
	}
	class, name := n.Class().Span().Text(c.Text), n.Name().Span().Text(c.Text)
	if token.EqualFoldASCII(name, token.TextConstructor) {
		return callee{}
	}
	if token.EqualFoldASCII(class, token.TextSelf) {
		if !c.scopeKnown() {
			return callee{}
		}
		return c.methodOf(c.class.node, name, c.class.at)
	}
	if token.IsReservedClassName(class, c.Tree.Version) {
		return callee{}
	}
	named := c.className(n.Class())
	if !c.class.node.IsNil() && token.EqualFoldASCII(named, c.class.name) {
		return c.methodOf(c.class.node, name, c.class.at)
	}
	if node, ok := c.classes[token.ToLowerASCII(named)]; ok {
		return c.methodOf(node, name, node.Span().End)
	}
	if k, ok := c.builtinClass(named); ok {
		if m, has := k.Method(name); has {
			f := callee{known: true}
			for p := range m.Params() {
				by := byValue
				if p.Flags()&symbols.ByRef != 0 {
					by = byReference
				}
				f.params, f.variadic = append(f.params, by), p.Flags()&symbols.Variadic != 0
			}
			return f
		}
	}
	return callee{}
}

func (c *compiler) methodOf(class ast.Node, name string, upTo uint32) callee {
	if m, ok := c.declaredMethod(class, name, upTo); ok {
		return written(m.Params())
	}
	return callee{}
}

func (c *compiler) exitCall(n ast.Exit) operand {
	at := c.line
	c.emit()
	return c.passes(arguments{list: n.Args()}, callee{known: true}, at)
}

func (c *compiler) clone(n ast.Clone) operand {
	if args := n.Args(); !args.IsNil() {
		f, _ := c.builtin(token.TextClone)
		if isPlainList(args) {
			if result, ok := c.special(token.TextClone, args, reads); ok {
				return result
			}
		}
		at := c.line
		c.emit()
		return c.passes(arguments{list: args}, f, at)
	}
	c.expr(n.Operand())
	c.emit()
	return temporary
}

func (c *compiler) create(n ast.New) operand {
	args, at := n.Args(), c.line
	if made := n.Anonymous(); !made.IsNil() {
		c.members(made.Node(), token.TextNone, made.Members(), false)
		args, c.line = made.Args(), at
	} else {
		c.classRef(n.Class())
	}
	c.emit()
	if !args.IsNil() && args.Args().Len() > 0 {
		c.passes(arguments{list: args}, callee{}, at)
	}
	return operand{kind: isVariable}
}

func (c *compiler) shell(n ast.InterpolatedString) operand {
	at := c.line
	f, _ := c.builtin(functionShellExec)
	c.emit()
	if result := c.rope(n); result.kind == isVariable || !f.known {
		c.emit()
	}
	c.emitAt(at)
	return operand{kind: isVariable}
}

// pipe compiles $x |> f(...) as the call f($x).
func (c *compiler) pipe(n ast.Binary) operand {
	left := c.expr(n.Left())
	if left.kind == isLocal || left.kind == isVariable {
		c.emit()
	}
	piped := arguments{piped: true}
	to := n.Right()
	switch to.Kind() {
	case ast.KindCall:
		if call := ast.Narrow[ast.Call](to); call.Args().CreatesClosure() && c.isNamed(call.Callee()) {
			c.line = c.lineOf(to)
			return c.calls(call.Callee(), piped, reads)
		}
	case ast.KindStaticCall:
		if call := ast.Narrow[ast.StaticCall](to); call.Args().CreatesClosure() {
			c.line = c.lineOf(to)
			c.classRef(call.Class())
			return c.member(call.Name(), piped, c.staticMethod(call))
		}
	case ast.KindMethodCall:
		if call := ast.Narrow[ast.MethodCall](to); call.Args().CreatesClosure() && !call.Nullsafe() {
			c.line = c.lineOf(to)
			c.object(call.Object(), reads)
			return c.member(call.Name(), piped, c.ownMethod(call.Object(), call.Name()))
		}
	}
	c.expr(to)
	c.emit()
	return c.passes(piped, callee{}, c.line)
}
