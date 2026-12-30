package compiled

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
)

// operandKind is where the result of an expression is, which is what PHP picks instructions by.
type operandKind uint8

const (
	// isTemporary is the result of an instruction.
	isTemporary operandKind = iota
	// isVariable is what an instruction gives that may be a reference, as a call does.
	isVariable
	// isLocal is a variable of the function, which takes no instruction to read.
	isLocal
	isConstant
)

type operand struct {
	kind  operandKind
	value consteval.Value
}

var temporary = operand{kind: isTemporary}

func constant(v consteval.Value) operand { return operand{kind: isConstant, value: v} }

func (o operand) truth() (is, known bool) {
	if o.kind != isConstant {
		return false, false
	}
	return o.value.BoolCast()
}

// use is what a variable is compiled for.
type use uint8

const (
	reads use = iota
	// asks is for isset and ??.
	asks
	writes
	unsets
	// passes is for an argument of which it is not known whether it is by reference.
	passes
)

func (u use) result() operand {
	if u == reads || u == asks {
		return temporary
	}
	return operand{kind: isVariable}
}

// lineOf gives the line that PHP has for an expression: that of the first part which has one, so
// not of an operator, a parenthesis or a keyword before it.
func (c *compiler) lineOf(x ast.Expr) uint32 {
	for {
		inner := c.leading(x)
		if inner.IsNil() {
			return c.ownLine(x)
		}
		x = inner
	}
}

func (c *compiler) leading(x ast.Expr) ast.Expr {
	switch x.Kind() {
	case ast.KindBinary:
		if isJoined(x) {
			return ast.Expr{}
		}
		return ast.Narrow[ast.Binary](x).Left()
	case ast.KindAssign:
		return ast.Narrow[ast.Assign](x).Target()
	case ast.KindTernary:
		return ast.Narrow[ast.Ternary](x).Cond()
	case ast.KindUnary:
		return ast.Narrow[ast.Unary](x).Operand()
	case ast.KindPostfix:
		return ast.Narrow[ast.Postfix](x).Operand()
	case ast.KindCast:
		return ast.Narrow[ast.Cast](x).Operand()
	case ast.KindPrint:
		return ast.Narrow[ast.Print](x).Operand()
	case ast.KindInclude:
		return ast.Narrow[ast.Include](x).Operand()
	case ast.KindEval:
		return ast.Narrow[ast.Eval](x).Operand()
	case ast.KindEmpty:
		return ast.Narrow[ast.Empty](x).Operand()
	case ast.KindThrow:
		return ast.Narrow[ast.Throw](x).Operand()
	case ast.KindYieldFrom:
		return ast.Narrow[ast.YieldFrom](x).Operand()
	case ast.KindYield:
		return ast.Narrow[ast.Yield](x).Value()
	case ast.KindInstanceOf:
		return ast.Narrow[ast.InstanceOf](x).Operand()
	case ast.KindPropertyFetch:
		return ast.Narrow[ast.PropertyFetch](x).Object()
	case ast.KindMethodCall:
		return ast.Narrow[ast.MethodCall](x).Object()
	case ast.KindStaticPropertyFetch:
		return ast.Narrow[ast.StaticPropertyFetch](x).Class()
	case ast.KindStaticCall:
		return ast.Narrow[ast.StaticCall](x).Class()
	case ast.KindClassConstFetch:
		return ast.Narrow[ast.ClassConstFetch](x).Class()
	case ast.KindArrayDimFetch:
		return ast.Narrow[ast.ArrayDimFetch](x).Array()
	case ast.KindVariableVariable:
		return ast.Narrow[ast.VariableVariable](x).Name()
	case ast.KindNew:
		return ast.Narrow[ast.New](x).Class()
	case ast.KindMatch:
		return ast.Narrow[ast.Match](x).Subject()
	case ast.KindIsset:
		return ast.Narrow[ast.Isset](x).Vars().At(0)
	case ast.KindArray:
		return firstItem(ast.Narrow[ast.Array](x).Items())
	case ast.KindList:
		return firstItem(ast.Narrow[ast.List](x).Items())
	case ast.KindInterpolatedString:
		if parts := ast.Narrow[ast.InterpolatedString](x).Parts(); parts.Len() > 0 {
			return parts.At(0)
		}
	}
	return ast.Expr{}
}

func firstItem(items ast.Nodes[ast.ArrayItem]) ast.Expr {
	if items.Len() == 0 || items.At(0).IsNil() {
		return ast.Expr{}
	}
	return items.At(0).Value()
}

func (c *compiler) ownLine(x ast.Expr) uint32 {
	span := x.Span()
	switch x.Kind() {
	case ast.KindCall:
		call := ast.Narrow[ast.Call](x)
		if c.isNamed(call.Callee()) {
			return c.lineAt(call.Callee().Span().Start)
		}
		return c.lineAt(call.Args().Span().Start)
	case ast.KindBinary, ast.KindClone, ast.KindYield, ast.KindMagicConst:
		return c.lineAfter(x.OuterSpan().End)
	case ast.KindExit:
		if args := ast.Narrow[ast.Exit](x).Args(); !args.IsNil() {
			return c.lineAt(args.Span().End - 1)
		}
		return c.lineAfter(span.End)
	case ast.KindArray:
		return c.lineAt(span.End - 1)
	case ast.KindNew:
		if made := ast.Narrow[ast.New](x).Anonymous(); !made.IsNil() {
			return c.keyword(made.Attrs(), made.Span())
		}
	case ast.KindClosure:
		return c.closureLine(ast.Narrow[ast.Closure](x).Attrs(), ast.Narrow[ast.Closure](x).Static(), span)
	case ast.KindArrowFunction:
		return c.closureLine(ast.Narrow[ast.ArrowFunction](x).Attrs(), ast.Narrow[ast.ArrowFunction](x).Static(), span)
	}
	return c.lineAt(span.Start)
}

func (c *compiler) closureLine(attrs ast.Nodes[ast.AttributeGroup], static bool, span ast.Span) uint32 {
	at := span.Start
	if attrs.Len() > 0 {
		at = attrs.At(attrs.Len() - 1).Span().End
	}
	if static {
		at = c.next(at).End
	}
	return c.lineAt(c.next(at).Start)
}

// expr compiles an expression for its value.
func (c *compiler) expr(x ast.Expr) operand {
	if x.IsNil() {
		return constant(consteval.UnknownValue())
	}
	if line, ok := c.foldedLine(x); ok {
		c.line = line
		value, _ := c.fold(x)
		return constant(value)
	}
	c.line = c.lineOf(x)
	if c.writing {
		return temporary
	}
	folding := c.leaveFolding(x)
	result := c.compile(x)
	c.folding = folding
	return result
}

// leaveFolding is called before what PHP does not look into when it folds an array around it. It
// gives what folding was.
func (c *compiler) leaveFolding(x ast.Expr) uint32 {
	folding := c.folding
	if !foldsWithin(x.Kind()) {
		c.folding = 0
	}
	return folding
}

func (c *compiler) compile(x ast.Expr) operand {
	switch x.Kind() {
	case ast.KindVariable, ast.KindVariableVariable, ast.KindArrayDimFetch, ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return c.place(x, reads)
	case ast.KindCall:
		return c.call(ast.Narrow[ast.Call](x), reads)
	case ast.KindMethodCall:
		return c.methodCall(ast.Narrow[ast.MethodCall](x))
	case ast.KindStaticCall:
		return c.staticCall(ast.Narrow[ast.StaticCall](x))
	case ast.KindExit:
		return c.exitCall(ast.Narrow[ast.Exit](x))
	case ast.KindClone:
		return c.clone(ast.Narrow[ast.Clone](x))
	case ast.KindNew:
		return c.create(ast.Narrow[ast.New](x))
	case ast.KindAssign:
		return c.assign(ast.Narrow[ast.Assign](x))
	case ast.KindBinary:
		return c.binary(ast.Narrow[ast.Binary](x))
	case ast.KindUnary:
		return c.unary(ast.Narrow[ast.Unary](x))
	case ast.KindPostfix:
		return c.step(ast.Narrow[ast.Postfix](x).Operand())
	case ast.KindCast:
		c.expr(ast.Narrow[ast.Cast](x).Operand())
		c.emit()
		return temporary
	case ast.KindTernary:
		return c.ternary(ast.Narrow[ast.Ternary](x))
	case ast.KindPrint:
		c.expr(ast.Narrow[ast.Print](x).Operand())
		c.emit()
		return constant(consteval.IntValue(1))
	case ast.KindInclude:
		c.expr(ast.Narrow[ast.Include](x).Operand())
		c.emit()
		return operand{kind: isVariable}
	case ast.KindEval:
		c.expr(ast.Narrow[ast.Eval](x).Operand())
		c.emit()
		return operand{kind: isVariable}
	case ast.KindThrow:
		c.expr(ast.Narrow[ast.Throw](x).Operand())
		c.emit()
		return constant(consteval.BoolValue(true))
	case ast.KindYield:
		c.expr(ast.Narrow[ast.Yield](x).Key())
		c.yielded(ast.Narrow[ast.Yield](x).Value())
		c.emit()
		return operand{kind: isVariable}
	case ast.KindYieldFrom:
		c.expr(ast.Narrow[ast.YieldFrom](x).Operand())
		c.emit()
		return temporary
	case ast.KindInstanceOf:
		return c.instanceOf(ast.Narrow[ast.InstanceOf](x))
	case ast.KindIsset:
		return c.isset(ast.Narrow[ast.Isset](x).Vars())
	case ast.KindEmpty:
		return c.empty(ast.Narrow[ast.Empty](x).Operand())
	case ast.KindArray:
		return c.array(ast.Narrow[ast.Array](x))
	case ast.KindInterpolatedString:
		return c.interpolated(ast.Narrow[ast.InterpolatedString](x))
	case ast.KindClassConstFetch:
		return c.classConst(ast.Narrow[ast.ClassConstFetch](x))
	case ast.KindClosure:
		return c.closure(ast.Narrow[ast.Closure](x))
	case ast.KindArrowFunction:
		return c.arrow(ast.Narrow[ast.ArrowFunction](x))
	case ast.KindMatch:
		return c.match(ast.Narrow[ast.Match](x))
	}
	if value, ok := c.fold(x); ok {
		return constant(value)
	}
	c.emit()
	return temporary
}

func (c *compiler) isVariable(x ast.Expr) bool {
	switch x.Kind() {
	case ast.KindVariable, ast.KindVariableVariable, ast.KindArrayDimFetch, ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return true
	}
	return c.isCall(x)
}

func (c *compiler) isCall(x ast.Expr) bool {
	switch x.Kind() {
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindExit, ast.KindClone:
		return true
	case ast.KindBinary:
		return ast.Narrow[ast.Binary](x).Op() == token.Pipe
	}
	return false
}

// variable compiles what can be written to, or a call.
func (c *compiler) variable(x ast.Expr, by use) operand {
	switch x.Kind() {
	case ast.KindVariable, ast.KindVariableVariable, ast.KindArrayDimFetch, ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		c.line = c.lineOf(x)
		return c.place(x, by)
	case ast.KindCall:
		c.line = c.lineOf(x)
		if c.writing {
			return temporary
		}
		folding := c.leaveFolding(x)
		result := c.call(ast.Narrow[ast.Call](x), by)
		c.folding = folding
		return result
	}
	return c.expr(x)
}

// place compiles a variable, an item or a property without going to its line first, as PHP does
// for what is inside of another.
func (c *compiler) place(x ast.Expr, by use) operand {
	switch x.Kind() {
	case ast.KindVariable:
		return c.simple(x, by)
	case ast.KindVariableVariable:
		c.expr(ast.Narrow[ast.VariableVariable](x).Name())
		c.emit()
		return by.result()
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](x)
		if c.named(d.Array(), token.TextGlobals) {
			c.expr(d.Dim())
			c.emit()
			return by.result()
		}
		c.base(d.Array(), by)
		if dim := d.Dim(); !dim.IsNil() {
			c.expr(dim)
		}
		c.emit()
		return by.result()
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](x)
		if c.object(p.Object(), by) && p.Nullsafe() {
			c.decide(JumpNullsafe, c.branchOf(x.ID(), branches.KindNullsafeProperty), branches.NullsafeValue, branches.NullsafeNull)
		}
		c.expr(p.Name())
		c.emit()
		return by.result()
	case ast.KindStaticPropertyFetch:
		p := ast.Narrow[ast.StaticPropertyFetch](x)
		c.classRef(p.Class())
		c.expr(p.Name())
		if name := p.Name(); name.Kind() == ast.KindVariable {
			c.line = c.lineAt(name.Span().Start)
		}
		c.emit()
		return by.result()
	}
	return c.variable(x, by)
}

func (c *compiler) simple(x ast.Expr, by use) operand {
	if c.named(x, token.TextThis) || c.isGlobal(x) {
		c.emit()
		return by.result()
	}
	return operand{kind: isLocal}
}

func (c *compiler) base(x ast.Expr, by use) {
	c.place(x, by)
	if (by == writes || by == unsets) && c.isCall(x) {
		c.emit()
	}
}

// object compiles what a member is taken of. It tells whether that may be null, which $this is not.
func (c *compiler) object(x ast.Expr, by use) bool {
	if c.named(x, token.TextThis) {
		if !c.hasThis() {
			c.emit()
		}
		return false
	}
	c.base(x, by)
	return true
}

// hasThis tells whether the code always has a $this, so that it takes no instruction.
func (c *compiler) hasThis() bool { return !c.class.node.IsNil() && !c.unit.static }

func (c *compiler) named(x ast.Expr, name string) bool {
	return x.Kind() == ast.KindVariable && ast.VariableName(c.Text, ast.Narrow[ast.Variable](x)) == name
}

func (c *compiler) isGlobal(x ast.Expr) bool {
	return x.Kind() == ast.KindVariable && token.IsSuperglobal(ast.VariableName(c.Text, ast.Narrow[ast.Variable](x)))
}

func (c *compiler) isNamed(x ast.Expr) bool {
	return x.Kind() == ast.KindConstFetch || x.Kind() == ast.KindIdentifierExpr || x.Kind() == ast.KindName
}

// classRef compiles the class before ::, or that of new and instanceof.
func (c *compiler) classRef(x ast.Expr) {
	if x.IsNil() || c.isNamed(x) {
		return
	}
	if c.expr(x).kind != isConstant {
		c.emit()
	}
}

func (c *compiler) assign(a ast.Assign) operand {
	target, value := a.Target(), a.Value()
	switch {
	case a.ByRef():
		return c.assignRef(target, value)
	case a.Op() == token.CoalesceEqual:
		return c.assignCoalesce(a)
	case a.Op() != token.Equals:
		c.place(target, writes)
		c.assignedValue(target, value)
		if c.isPlain(target) {
			c.emit()
		}
		return temporary
	case c.isList(target):
		return c.assignList(target, value)
	}
	c.place(target, writes)
	c.assignedValue(target, value)
	if c.isPlain(target) {
		c.line = c.lineOf(target)
		c.emit()
	}
	return temporary
}

// isPlain tells of a target that is a variable by itself, for which assigning is an instruction
// after that which computes the value.
func (c *compiler) isPlain(target ast.Expr) bool {
	switch target.Kind() {
	case ast.KindVariable, ast.KindVariableVariable:
		return true
	case ast.KindArrayDimFetch:
		return c.named(ast.Narrow[ast.ArrayDimFetch](target).Array(), token.TextGlobals)
	}
	return false
}

func (c *compiler) isList(x ast.Expr) bool {
	return x.Kind() == ast.KindList || x.Kind() == ast.KindArray
}

// assignedValue compiles the value for a target. PHP reads $a first in $a[0] = $a.
func (c *compiler) assignedValue(target, value ast.Expr) {
	if target.Kind() == ast.KindVariable || value.Kind() != ast.KindVariable || c.isGlobal(value) || c.named(value, token.TextThis) {
		c.expr(value)
		return
	}
	base := target
	for {
		inner := c.leading(base)
		if inner.IsNil() {
			break
		}
		base = inner
	}
	if base.Kind() == ast.KindVariable && base.Span().Text(c.Text) == value.Span().Text(c.Text) && target.Kind() == ast.KindArrayDimFetch {
		c.emit()
		return
	}
	c.expr(value)
}

func (c *compiler) assignRef(target, value ast.Expr) operand {
	c.place(target, writes)
	c.variable(value, writes)
	if target.Kind() != ast.KindPropertyFetch && target.Kind() != ast.KindStaticPropertyFetch || !c.isLocal(value) {
		c.emit()
	}
	return operand{kind: isVariable}
}

func (c *compiler) isLocal(x ast.Expr) bool {
	return x.Kind() == ast.KindVariable && !c.isGlobal(x) && !c.named(x, token.TextThis)
}

func (c *compiler) assignList(target, value ast.Expr) operand {
	switch {
	case c.takesReferences(target):
		c.variable(value, writes)
		c.emit()
	case c.isLocal(value):
		c.emit()
	default:
		c.expr(value)
	}
	c.listAssign(target)
	return temporary
}

func (c *compiler) listItems(list ast.Expr) ast.Nodes[ast.ArrayItem] {
	if n, ok := ast.As[ast.Array](list); ok {
		return n.Items()
	}
	return ast.Narrow[ast.List](list).Items()
}

func (c *compiler) takesReferences(list ast.Expr) bool {
	if !c.isList(list) {
		return false
	}
	for _, item := range c.listItems(list).All() {
		if !item.IsNil() && !item.Value().IsNil() && (item.ByRef() || c.takesReferences(item.Value())) {
			return true
		}
	}
	return false
}

func (c *compiler) listAssign(list ast.Expr) {
	for _, item := range c.listItems(list).All() {
		if item.IsNil() || item.Value().IsNil() {
			continue
		}
		if key := item.Key(); !key.IsNil() {
			c.expr(key)
		}
		c.emit()
		if c.isList(item.Value()) {
			c.listAssign(item.Value())
			continue
		}
		c.assigned(item.Value(), item.ByRef())
	}
}

// assigned gives a target a value that is there already.
func (c *compiler) assigned(target ast.Expr, byRef bool) {
	c.line = c.lineOf(target)
	c.place(target, writes)
	if byRef && target.Kind() == ast.KindArrayDimFetch {
		c.emit()
	}
	if c.isPlain(target) {
		c.line = c.lineOf(target)
		c.emit()
	}
}

func (c *compiler) assignCoalesce(a ast.Assign) operand {
	target := a.Target()
	c.place(target, asks)
	c.decide(JumpCoalesce, c.branchOf(a.ID(), branches.KindCoalesceAssign), branches.CoalesceValue, branches.CoalesceFallback)
	c.assignedValue(target, a.Value())
	c.writing = true
	c.variable(target, writes)
	c.writing = false
	c.emit()
	return temporary
}

func (c *compiler) step(x ast.Expr) operand {
	c.variable(x, writes)
	if x.Kind() != ast.KindPropertyFetch && x.Kind() != ast.KindStaticPropertyFetch {
		c.emit()
	}
	return temporary
}

var shortCircuits = map[token.Kind]branches.Kind{
	token.BooleanAnd: branches.KindAnd, token.And: branches.KindLogicalAnd, token.BooleanOr: branches.KindOr, token.Or: branches.KindLogicalOr,
}

func (c *compiler) binary(n ast.Binary) operand {
	if isJoined(n.Expr()) {
		value, _ := c.fold(n.Expr())
		return constant(value)
	}
	switch op := n.Op(); op {
	case token.BooleanAnd, token.And, token.BooleanOr, token.Or:
		return c.shortCircuit(n, shortCircuits[op])
	case token.Coalesce:
		c.variable(n.Left(), asks)
		c.decide(JumpCoalesce, c.branchOf(n.ID(), branches.KindCoalesce), branches.CoalesceValue, branches.CoalesceFallback)
		c.expr(n.Right())
		c.emit()
		return temporary
	case token.Pipe:
		return c.pipe(n)
	}
	left, right := c.expr(n.Left()), c.expr(n.Right())
	if left.kind == isConstant && right.kind == isConstant {
		if value, ok := foldBinary(n.Op(), left.value, right.value); ok {
			return constant(value)
		}
	}
	c.emit()
	return temporary
}

func (c *compiler) shortCircuit(n ast.Binary, kind branches.Kind) operand {
	left := c.expr(n.Left())
	or := kind == branches.KindOr || kind == branches.KindLogicalOr
	if left.kind == isConstant {
		if is, known := left.truth(); known && is == or {
			return constant(consteval.BoolValue(is))
		}
		right := c.expr(n.Right())
		if right.kind == isConstant {
			if is, known := right.truth(); known {
				return constant(consteval.BoolValue(is))
			}
			return right
		}
		c.emit()
		return temporary
	}
	whenTrue, whenFalse := branches.Evaluate, branches.ShortCircuit
	if or {
		whenTrue, whenFalse = whenFalse, whenTrue
	}
	c.decide(JumpShortCircuit, c.branchOf(n.ID(), kind), whenTrue, whenFalse)
	c.expr(n.Right())
	c.emit()
	return temporary
}

func (c *compiler) unary(n ast.Unary) operand {
	switch n.Op() {
	case token.Increment, token.Decrement:
		return c.step(n.Operand())
	case token.At:
		return c.silence(n.Operand())
	}
	if x := c.expr(n.Operand()); x.kind == isConstant {
		if value, ok := foldUnary(n.Op(), x.value); ok {
			return constant(value)
		}
	}
	c.emit()
	return temporary
}

func (c *compiler) silence(x ast.Expr) operand {
	c.emit()
	if x.Kind() == ast.KindVariable {
		c.line = c.lineOf(x)
		c.emit()
	} else {
		c.expr(x)
	}
	c.emit()
	return temporary
}

func (c *compiler) ternary(n ast.Ternary) operand {
	c.expr(n.Cond())
	if n.Then().IsNil() {
		c.decide(JumpShortTernary, c.branchOf(n.ID(), branches.KindShortTernary), branches.TernaryValue, branches.TernaryFallback)
	} else {
		c.decide(JumpTest, c.branchOf(n.ID(), branches.KindTernary), branches.IfTrue, branches.IfFalse)
		c.expr(n.Then())
		c.emit()
	}
	c.expr(n.Else())
	c.emit()
	return temporary
}

func (c *compiler) yielded(x ast.Expr) {
	if !x.IsNil() && c.unit.byRef && c.isVariable(x) {
		c.variable(x, writes)
		return
	}
	c.expr(x)
}

func (c *compiler) instanceOf(n ast.InstanceOf) operand {
	if c.expr(n.Operand()).kind == isConstant {
		return constant(consteval.BoolValue(false))
	}
	c.classRef(n.Class())
	c.emit()
	return temporary
}

func (c *compiler) isset(vars ast.Nodes[ast.Expr]) operand {
	c.askedSet(vars.At(0))
	for i := 1; i < vars.Len(); i++ {
		c.decide(JumpShortCircuit, c.branchOf(vars.At(i-1).ID(), branches.KindIsset), branches.Evaluate, branches.ShortCircuit)
		c.askedSet(vars.At(i))
		c.emit()
	}
	return temporary
}

func (c *compiler) askedSet(x ast.Expr) {
	c.line = c.lineOf(x)
	if c.named(x, token.TextGlobals) {
		return
	}
	if c.place(x, asks).kind == isLocal {
		c.emit()
	}
}

func (c *compiler) empty(x ast.Expr) operand {
	if c.isVariable(x) && !c.isCall(x) {
		c.askedSet(x)
		return temporary
	}
	value := c.expr(x)
	if is, known := value.truth(); known {
		return constant(consteval.BoolValue(!is))
	}
	c.emit()
	return temporary
}

func (c *compiler) array(n ast.Array) operand {
	if value, ok := c.fold(n.Expr()); ok {
		return constant(value)
	}
	if c.folding == 0 {
		c.folding = c.line
	}
	for _, item := range n.Items().All() {
		if item.IsNil() {
			continue
		}
		if key := item.Key(); !key.IsNil() {
			c.expr(key)
		}
		if item.ByRef() {
			c.variable(item.Value(), writes)
		} else {
			c.expr(item.Value())
		}
		c.emit()
	}
	return temporary
}

func (c *compiler) interpolated(n ast.InterpolatedString) operand {
	if n.Token() == token.Backtick {
		return c.shell(n)
	}
	return c.rope(n)
}

// rope compiles a string with variables in it. Parts of text next to each other are one.
func (c *compiler) rope(n ast.InterpolatedString) operand {
	line := c.line
	var first, last uint32
	elements := 0
	text := uint32(0)
	add := func(at uint32) {
		if elements++; elements == 1 {
			first = at
		} else if elements > 2 {
			c.emitAt(last)
		}
		last = at
	}
	for _, part := range n.Parts().All() {
		if part.Kind() == ast.KindStringPart {
			c.line = c.lineAt(part.Span().Start)
			if text == 0 && part.Span().Start < part.Span().End {
				text = c.line
			}
			continue
		}
		if c.expr(part).kind == isConstant {
			if text == 0 {
				text = c.line
			}
			continue
		}
		if text != 0 {
			add(text)
			text = 0
		}
		add(c.line)
	}
	if elements == 0 {
		if text == 0 {
			c.line = line
		}
		return constant(consteval.UnknownValue())
	}
	if text != 0 {
		add(text)
	}
	if elements > 2 {
		c.emitAt(first)
	}
	c.emitAt(last)
	return temporary
}

func (c *compiler) closure(n ast.Closure) operand {
	for range n.Uses().Len() {
		c.emit()
	}
	c.emit()
	uses := n.Uses()
	c.function(unitScope{kind: branches.UnitClosure, byRef: n.ByRef(), static: n.Static() || !c.hasThis(), generator: ast.HasYield(n), never: c.isNever(n.ReturnType())},
		n.Node(), n.Params(), c.lineAt(n.Span().End-1), func() {
			for _, u := range uses.All() {
				c.line = c.lineAt(u.Var().Span().Start)
				c.emit()
			}
			c.block(n.Body())
		})
	return temporary
}

func (c *compiler) arrow(n ast.ArrowFunction) operand {
	c.emit()
	binds := c.bindsImplicitly(n)
	c.function(unitScope{kind: branches.UnitArrowFunction, byRef: n.ByRef(), static: n.Static() || !c.hasThis(), generator: ast.HasYield(n), never: c.isNever(n.ReturnType())},
		n.Node(), n.Params(), c.lineAfter(n.Span().End), func() {
			if binds {
				c.emit()
			}
			if c.unit.never {
				c.expr(n.Body())
				return
			}
			c.returns(n.Body())
		})
	return temporary
}

// bindsImplicitly tells whether an arrow function takes over a variable of the code around it.
func (c *compiler) bindsImplicitly(n ast.ArrowFunction) bool {
	binds := false
	var visit func(ast.Node)
	visit = func(x ast.Node) {
		switch x.Kind() {
		case ast.KindVariable:
			name := ast.VariableName(c.Text, ast.Narrow[ast.Variable](x))
			binds = binds || name != token.TextThis && !token.IsSuperglobal(name) && !c.takes(n.Params(), name)
			return
		case ast.KindClosure:
			for _, u := range ast.Narrow[ast.Closure](x).Uses().All() {
				visit(u.Var().Node())
			}
			return
		case ast.KindClassDecl:
			return
		case ast.KindArrowFunction:
			visit(ast.Narrow[ast.ArrowFunction](x).Body().Node())
			return
		case ast.KindStaticPropertyFetch:
			p := ast.Narrow[ast.StaticPropertyFetch](x)
			visit(p.Class().Node())
			if p.Name().Kind() != ast.KindVariable {
				visit(p.Name().Node())
			}
			return
		}
		ast.Children(x, visit)
	}
	visit(n.Body().Node())
	return binds
}

func (c *compiler) takes(params ast.Nodes[ast.Param], name string) bool {
	for _, p := range params.All() {
		if ast.VariableName(c.Text, p.Var()) == name {
			return true
		}
	}
	return false
}

func (c *compiler) classConst(n ast.ClassConstFetch) operand {
	if value, ok := c.fold(n.Expr()); ok {
		return constant(value)
	}
	c.classRef(n.Class())
	if !token.EqualFoldASCII(n.Name().Span().Text(c.Text), token.TextClass) {
		c.expr(n.Name())
	}
	c.emit()
	return temporary
}
