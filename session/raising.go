package session

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// held is a set of the kinds of values that an expression may have.
type held uint8

const (
	heldNull held = 1 << iota
	heldBool
	heldInt
	heldFloat
	heldString
	heldArray
	heldObject
	heldOther

	heldNumber  = heldInt | heldFloat
	heldText    = heldString | heldInt | heldBool | heldNull
	heldOrdered = heldText | heldFloat
	heldKey     = heldInt | heldString | heldBool
)

var heldBy = map[types.Kind]held{
	types.KindNull: heldNull, types.KindBool: heldBool, types.KindTrue: heldBool, types.KindFalse: heldBool, types.KindInt: heldInt, types.KindIntLit: heldInt,
	types.KindFloat: heldFloat, types.KindFloatLit: heldFloat, types.KindString: heldString, types.KindStringLit: heldString, types.KindClassString: heldString,
	types.KindClassStringLit: heldString, types.KindArray: heldArray, types.KindList: heldArray, types.KindShape: heldArray, types.KindNamed: heldObject,
	types.KindEnumCase: heldObject, types.KindObject: heldObject, types.KindObjectShape: heldObject, types.KindArrayKey: heldInt | heldString,
	types.KindScalar: heldBool | heldInt | heldFloat | heldString,
}

// holds gives what PHP itself shows an expression to have.
func (e effectSite) holds(x ast.Expr) (all held) {
	t := e.seen.NativeTypeOf(x.ID())
	if t.IsNil() {
		return heldOther
	}
	for atom := range t.Atoms() {
		kind, ok := heldBy[atom.Kind()]
		if !ok {
			kind = heldOther
		}
		all |= kind
	}
	if !e.seen.Beside(x.ID()) {
		return all
	}
	if e.seen.Overflows(x.ID()) {
		return all | heldNumber
	}
	return all | heldOther
}

func (h held) within(others held) bool { return h&^others == 0 }

// tested tells whether PHP makes a bool of a value without a word, which it does not of NAN.
func (e effectSite) tested(x ast.Expr) bool {
	return x.IsNil() || e.seen.Tree.Version < token.PHP85 || e.holds(x).within(^(heldFloat | heldOther))
}

// quiet tells whether PHP does what a node says without a warning and without an Error, once the
// nodes in it are evaluated. What is not known to be quiet is not.
func (j *judge) quiet(e effectSite) bool {
	n := e.node
	if x, ok := ast.As[ast.Expr](n); ok {
		return j.quietExpr(e, x)
	}
	switch n.Kind() {
	case ast.KindParam:
		j.how[ast.Narrow[ast.Param](n).Var().ID()] = accessWrite
		return true
	case ast.KindName, ast.KindIdentifier, ast.KindArg, ast.KindArgList, ast.KindMatchArm, ast.KindBlock, ast.KindNop, ast.KindExprStmt, ast.KindBreak, ast.KindContinue, ast.KindReturn,
		ast.KindInlineHTML, ast.KindStatic, ast.KindNamedType, ast.KindNullableType, ast.KindUnionType, ast.KindIntersectionType, ast.KindModifier,
		ast.KindFunctionDecl, ast.KindMethod, ast.KindPropertyHook, ast.KindTry, ast.KindArrayItem:
		return true
	case ast.KindIf:
		return e.tested(ast.Narrow[ast.If](n).Cond())
	case ast.KindElseIf:
		return e.tested(ast.Narrow[ast.ElseIf](n).Cond())
	case ast.KindWhile:
		return e.tested(ast.Narrow[ast.While](n).Cond())
	case ast.KindDoWhile:
		return e.tested(ast.Narrow[ast.DoWhile](n).Cond())
	case ast.KindFor:
		conds := ast.Narrow[ast.For](n).Cond()
		return conds.Len() == 0 || e.tested(conds.At(conds.Len()-1))
	case ast.KindEcho:
		for _, x := range ast.Narrow[ast.Echo](n).Exprs().All() {
			if !e.holds(x).within(heldText) {
				return false
			}
		}
		return true
	case ast.KindUnset:
		for _, x := range ast.Narrow[ast.Unset](n).Vars().All() {
			j.reach(x, accessWrite)
			if x.Kind() != ast.KindVariable {
				return false
			}
		}
		return true
	case ast.KindGlobal:
		for _, v := range ast.Narrow[ast.Global](n).Vars().All() {
			j.reach(v, accessWrite)
		}
		return true
	case ast.KindStaticVar:
		j.how[ast.Narrow[ast.StaticVar](n).Var().ID()] = accessWrite
		return true
	case ast.KindCatch:
		if v := ast.Narrow[ast.Catch](n).Var(); !v.IsNil() {
			j.how[v.ID()] = accessWrite
		}
		return true
	case ast.KindForeach:
		return j.quietLoop(e, ast.Narrow[ast.Foreach](n))
	case ast.KindCase:
		return true
	case ast.KindSwitch:
		s := ast.Narrow[ast.Switch](n)
		for _, c := range s.Cases().All() {
			if !c.Cond().IsNil() && !e.comparable(s.Subject(), c.Cond()) {
				return false
			}
		}
		return true
	}
	return false
}

func (j *judge) quietLoop(e effectSite, loop ast.Foreach) bool {
	if !loop.Key().IsNil() {
		j.reach(loop.Key(), accessWrite)
	}
	j.reach(loop.Value(), accessWrite)
	if loop.ByRef() {
		j.reach(loop.Subject(), accessUpdate)
	}
	return e.holds(loop.Subject()).within(heldArray) && loop.Value().Kind() == ast.KindVariable && (loop.Key().IsNil() || loop.Key().Kind() == ast.KindVariable)
}

// comparable tells whether two values can be told apart by == or < whatever they are.
func (e effectSite) comparable(x, y ast.Expr) bool {
	return e.holds(x).within(heldOrdered) && e.holds(y).within(heldOrdered)
}

func (j *judge) quietExpr(e effectSite, x ast.Expr) bool {
	if name := nameIn(x); !name.IsNil() {
		j.names[name.ID()] = true
		e.loads(name)
	}
	switch x.Kind() {
	case ast.KindLiteral, ast.KindMagicConst, ast.KindStringPart, ast.KindIdentifierExpr:
		return true
	case ast.KindClosure, ast.KindArrowFunction:
		j.closure(e)
		return true
	case ast.KindVariableVariable:
		j.unnamed = j.unnamed || j.own != nil
		return false
	case ast.KindInterpolatedString:
		s := ast.Narrow[ast.InterpolatedString](x)
		for _, part := range s.Parts().All() {
			if part.Kind() != ast.KindStringPart && !e.holds(part).within(heldText) {
				return false
			}
		}
		return s.Token() != token.Backtick
	case ast.KindConstFetch:
		return j.names[x.ID()] || e.knownConstant(ast.Narrow[ast.ConstFetch](x))
	case ast.KindArray:
		if j.how[x.ID()] >= accessWrite {
			return false
		}
		return j.quietArray(e, ast.Narrow[ast.Array](x))
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](x)
		return j.quietUnary(e, u)
	case ast.KindPostfix:
		operand := ast.Narrow[ast.Postfix](x).Operand()
		j.reach(operand, accessUpdate)
		return j.steps(e, operand)
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](x)
		op := b.Op().Canonical()
		if op == token.Coalesce {
			j.reach(b.Left(), accessTest)
			return true
		}
		return e.operates(op, b.Left(), b.Right())
	case ast.KindAssign:
		return j.quietAssign(e, ast.Narrow[ast.Assign](x))
	case ast.KindTernary:
		return e.tested(ast.Narrow[ast.Ternary](x).Cond())
	case ast.KindCast:
		return e.casts(ast.Narrow[ast.Cast](x))
	case ast.KindInstanceOf:
		return ast.Narrow[ast.InstanceOf](x).Class().Kind() == ast.KindConstFetch
	case ast.KindIsset:
		for _, v := range ast.Narrow[ast.Isset](x).Vars().All() {
			j.reach(v, accessTest)
		}
		return true
	case ast.KindEmpty:
		operand := ast.Narrow[ast.Empty](x).Operand()
		j.reach(operand, accessTest)
		return e.tested(operand)
	case ast.KindPrint:
		return e.holds(ast.Narrow[ast.Print](x).Operand()).within(heldText)
	case ast.KindMatch:
		m := ast.Narrow[ast.Match](x)
		for _, arm := range m.Arms().All() {
			if arm.Conds().Len() == 0 {
				return true
			}
		}
		return e.seen.Answer(analyzer.AskMatched, m.ID()).Native == types.AlwaysTruthy
	case ast.KindArrayDimFetch:
		return j.quietItem(e, ast.Narrow[ast.ArrayDimFetch](x))
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](x)
		objects := heldObject
		if p.Nullsafe() {
			objects |= heldNull
		}
		if j.how[x.ID()] == accessTest {
			return p.Name().Kind() == ast.KindIdentifierExpr
		}
		return e.holds(p.Object()).within(objects) && j.quietProperty(e, j.how[x.ID()], codex.IsThis(p.Object(), e.seen.Src))
	case ast.KindStaticPropertyFetch:
		j.names[ast.Narrow[ast.StaticPropertyFetch](x).Name().ID()] = true
		return j.how[x.ID()] == accessTest || j.quietProperty(e, j.how[x.ID()], false)
	case ast.KindClassConstFetch:
		return e.quietConstant(ast.Narrow[ast.ClassConstFetch](x))
	case ast.KindCall:
		c := ast.Narrow[ast.Call](x)
		if namesVariables[token.ToLowerASCII(ast.FunctionName(e.seen.Src, c))] {
			j.unnamed = j.unnamed || j.own != nil
			return false
		}
		return j.quietCall(e, c.Args())
	case ast.KindNew:
		made := ast.Narrow[ast.New](x)
		return made.Anonymous().IsNil() && made.Class().Kind() == ast.KindConstFetch && e.instantiable(made) && j.quietCall(e, made.Args())
	case ast.KindMethodCall:
		c := ast.Narrow[ast.MethodCall](x)
		objects := heldObject
		if c.Nullsafe() {
			objects |= heldNull
		}
		return e.holds(c.Object()).within(objects) && j.quietCall(e, c.Args())
	case ast.KindStaticCall:
		return j.quietCall(e, ast.Narrow[ast.StaticCall](x).Args())
	}
	return false
}

const (
	callExtract   = "extract"
	callCompact   = "compact"
	callDefined   = "get_defined_vars"
	callParse     = "parse_str"
	callArguments = "func_get_args"
	callArgument  = "func_get_arg"
	callCount     = "count"
	callSizeof    = "sizeof"
)

// namesVariables are the functions that get to the variables of their caller.
var namesVariables = map[string]bool{callExtract: true, callCompact: true, callDefined: true, callParse: true, callArguments: true, callArgument: true}

func (j *judge) quietArray(e effectSite, a ast.Array) bool {
	for _, item := range a.Items().All() {
		switch {
		case item.IsNil():
			return false
		case item.ByRef():
			j.reach(item.Value(), accessUpdate)
			return false
		case item.Unpack() && !e.holds(item.Value()).within(heldArray):
			return false
		case !item.Key().IsNil() && !e.holds(item.Key()).within(heldKey):
			return false
		}
	}
	return true
}

func (j *judge) quietUnary(e effectSite, u ast.Unary) bool {
	switch u.Op() {
	case token.Bang:
		return e.tested(u.Operand())
	case token.Plus, token.Minus:
		return e.holds(u.Operand()).within(heldNumber | heldBool | heldNull)
	case token.Tilde:
		return e.holds(u.Operand()).within(heldInt)
	case token.Increment, token.Decrement:
		j.reach(u.Operand(), accessUpdate)
		return j.steps(e, u.Operand())
	}
	return false
}

// steps tells of a variable that ++ and -- count with.
func (j *judge) steps(e effectSite, operand ast.Expr) bool {
	return operand.Kind() == ast.KindVariable && e.holds(operand).within(heldNumber)
}

func (e effectSite) operates(op token.Kind, left, right ast.Expr) bool {
	l, r := e.holds(left), e.holds(right)
	numbers := heldNumber | heldBool | heldNull
	switch op {
	case token.IsIdentical, token.IsNotIdentical:
		return true
	case token.IsEqual, token.IsNotEqual, token.LessThan, token.GreaterThan, token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.Spaceship:
		return e.comparable(left, right)
	case token.BooleanAnd, token.BooleanOr, token.And, token.Or, token.Xor:
		return e.tested(left) && e.tested(right)
	case token.Dot:
		return l.within(heldText) && r.within(heldText)
	case token.Plus:
		return l.within(numbers) && r.within(numbers) || l.within(heldArray) && r.within(heldArray)
	case token.Minus, token.Asterisk:
		return l.within(numbers) && r.within(numbers)
	case token.Slash:
		return l.within(numbers) && e.literal(right, 1)
	case token.Percent:
		return l.within(heldInt) && e.literal(right, 1)
	case token.Pow:
		return l.within(heldNumber) && e.literal(right, 0)
	case token.ShiftLeft, token.ShiftRight:
		return l.within(heldInt) && e.literal(right, 0)
	case token.Ampersand, token.BitwiseOr, token.BitwiseXor:
		return l.within(heldInt) && r.within(heldInt) || l.within(heldString) && r.within(heldString)
	}
	return false
}

// literal tells of a written integer that is no less than another.
func (e effectSite) literal(x ast.Expr, least int64) bool {
	if x.Kind() != ast.KindLiteral {
		return false
	}
	t := e.seen.NativeTypeOf(x.ID())
	return !t.IsNil() && t.Kind() == types.KindIntLit && t.IntValue() >= least
}

func (j *judge) quietAssign(e effectSite, as ast.Assign) bool {
	target := as.Target()
	op := as.Op().Compounds()
	how := accessWrite
	if op != token.Invalid && op != token.Coalesce || as.ByRef() {
		how = accessUpdate
	}
	j.reach(target, how)
	switch {
	case as.ByRef():
		j.reach(as.Value(), accessUpdate)
		return false
	case op == token.Coalesce:
		if v, ok := ast.As[ast.Variable](target); ok && j.own != nil {
			j.variable(j.own, ast.VariableName(e.seen.Src, v), accessRead)
		}
		return target.Kind() == ast.KindVariable
	case op != token.Invalid:
		return target.Kind() == ast.KindVariable && e.operates(op, target, as.Value())
	}
	switch target.Kind() {
	case ast.KindVariable:
		return true
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return j.takes(e, target, as.Value())
	}
	return false
}

// takes tells whether a property can be given a value as it is.
func (j *judge) takes(e effectSite, target, value ast.Expr) bool {
	uses := e.seen.Uses(target.ID())
	for _, use := range uses {
		of, ok := use.Declared(e.in)
		if use.Kind != analyzer.UseWrite || !ok || of.Member.Flags()&symbols.Readonly != 0 || of.Member.SetVisibility() != symbols.Public && !e.inside(of.Class) || !j.accepted(e, of.Member.Native(), value) {
			return false
		}
	}
	return len(uses) > 0
}

// accepted tells whether a value fits a declared type, without PHP making another of it than a
// float of an integer.
func (j *judge) accepted(e effectSite, declared types.Type, value ast.Expr) bool {
	if declared.IsNil() {
		return true
	}
	given := e.seen.NativeTypeOf(value.ID())
	if given.IsNil() || e.holds(value)&heldOther != 0 && declared.Kind() != types.KindMixed {
		return false
	}
	if j.checker.Contains(declared, given) {
		return true
	}
	takes := held(0)
	for atom := range declared.Atoms() {
		takes |= heldBy[atom.Kind()]
	}
	return takes&heldFloat != 0 && e.holds(value).within(heldNumber)
}

func (e effectSite) inside(class codex.ClassLike) bool {
	around, _ := e.seen.Scan.Around(e.node.Span().Start)
	return around != (codex.ClassLike{}) && around.Name() == class.Name()
}

func (j *judge) quietItem(e effectSite, d ast.ArrayDimFetch) bool {
	if !d.Dim().IsNil() && !e.holds(d.Dim()).within(heldKey) {
		return false
	}
	switch j.how[d.ID()] {
	case accessTest:
		return true
	case accessRead:
		return e.seen.OffsetExists(d.ID()) && e.holds(d.Array()).within(heldArray)
	}
	return false
}

func (j *judge) quietProperty(e effectSite, how access, ofThis bool) bool {
	uses := e.seen.Uses(e.node.ID())
	for _, use := range uses {
		of, ok := use.Declared(e.in)
		if !ok || use.Kind == analyzer.UseImplicitCall || of.Member.Visibility() != symbols.Public && !e.inside(of.Class) {
			return false
		}
		if how == accessWrite {
			continue
		}
		m := of.Member
		if how != accessRead || !m.Native().IsNil() && m.Value().IsNil() && (m.Flags()&symbols.Promoted == 0 || !e.constructs(use.Class) || ofThis && e.constructing()) {
			return false
		}
	}
	return len(uses) > 0
}

// constructs tells whether every object of a class has been through the constructor of it.
func (e effectSite) constructs(class string) bool {
	k, ok := e.in.Class(class)
	if !ok {
		return false
	}
	if k.Decl().Flags()&symbols.Final != 0 {
		return true
	}
	overrides, all := e.in.Overrides(class, symbols.Method, token.TextConstructor)
	return all && len(overrides) == 0
}

func (e effectSite) constructing() bool {
	_, member := e.seen.Scan.Around(e.node.Span().Start)
	return member != (codex.Member{}) && token.EqualFoldASCII(member.Name(), token.TextConstructor)
}

func (e effectSite) knownConstant(c ast.ConstFetch) bool {
	switch name := c.Name().Span().Text(e.seen.Src); {
	case token.EqualFoldASCII(name, token.TextTrue), token.EqualFoldASCII(name, token.TextFalse), token.EqualFoldASCII(name, token.TextNull):
		return true
	}
	resolved, ok := e.seen.Names.Lookup(c.Name().ID())
	if !ok {
		return false
	}
	known, ok := e.in.Constant(resolved.Name)
	if !ok && resolved.Fallback {
		known, ok = e.in.Constant(resolved.Global())
	}
	if !ok || !e.in.Builtin(known.File()) {
		return false
	}
	_, deprecated := builtins.DeprecatedSince(builtins.KindConstant, known.Name())
	return !deprecated
}

// nameIn gives what an expression names a function or a class with, where that is a name.
func nameIn(x ast.Expr) (name ast.Expr) {
	switch x.Kind() {
	case ast.KindCall:
		name = ast.Narrow[ast.Call](x).Callee()
	case ast.KindNew:
		name = ast.Narrow[ast.New](x).Class()
	case ast.KindInstanceOf:
		name = ast.Narrow[ast.InstanceOf](x).Class()
	default:
		class, _, static := ast.MemberAccess(x.Node())
		if !static {
			return ast.Expr{}
		}
		name = class
	}
	if name.Kind() != ast.KindConstFetch {
		return ast.Expr{}
	}
	return name
}

// loads notes what the files do, besides to declare, that PHP loads for the class that an
// expression names.
func (e effectSite) loads(name ast.Expr) {
	if e.node.Kind() == ast.KindCall || e.node.Kind() == ast.KindInstanceOf {
		return
	}
	if access, ok := ast.As[ast.ClassConstFetch](e.node); ok && token.EqualFoldASCII(access.Name().Span().Text(e.seen.Src), token.TextClass) {
		return
	}
	resolved, ok := e.seen.Names.Lookup(ast.Narrow[ast.ConstFetch](name).Name().ID())
	if !ok {
		return
	}
	k, ok := e.in.Class(resolved.Name)
	if !ok {
		return
	}
	if around, _ := e.seen.Scan.Around(e.node.Span().Start); around != (codex.ClassLike{}) && e.in.Extends(around.Name(), k.Name()) {
		return
	}
	load := func(c codex.ClassLike) {
		if path := c.File().Path(); path != e.code.path && !e.in.Builtin(c.File()) && !e.onlyDeclares(path) {
			e.effect(EffectInclude, analyzer.Use{Kind: analyzer.UseInclude, Name: path})
			e.run(ranCode{path: path, whole: true})
		}
	}
	load(k.Decl())
	for above := range k.Ancestors() {
		load(above)
	}
}

func (w *effectWalk) onlyDeclares(path string) bool {
	seen, ok := w.inspected(path)
	return ok && onlyDeclares(seen.Tree.Program().Stmts())
}

func onlyDeclares(stmts ast.Nodes[ast.Stmt]) bool {
	for _, stmt := range stmts.All() {
		switch stmt.Kind() {
		case ast.KindNamespace:
			if !onlyDeclares(ast.Narrow[ast.Namespace](stmt).Stmts()) {
				return false
			}
		case ast.KindDeclare, ast.KindUse, ast.KindNop, ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl:
		default:
			return false
		}
	}
	return true
}

func (e effectSite) quietConstant(c ast.ClassConstFetch) bool {
	if name, ok := ast.As[ast.IdentifierExpr](c.Name()); ok && token.EqualFoldASCII(e.seen.Src[name.Span().Start:name.Span().End], token.TextClass) {
		return c.Class().Kind() == ast.KindConstFetch
	}
	uses := e.seen.Uses(c.ID())
	for _, use := range uses {
		of, ok := use.Declared(e.in)
		if !ok || of.Member.Visibility() != symbols.Public && !e.inside(of.Class) || of.Member.Doc()&codex.Deprecated != 0 {
			return false
		}
	}
	return len(uses) > 0 && c.Class().Kind() == ast.KindConstFetch
}

func (e effectSite) instantiable(made ast.New) bool {
	resolved, ok := e.seen.Names.Lookup(ast.Narrow[ast.ConstFetch](made.Class()).Name().ID())
	if !ok {
		return false
	}
	k, ok := e.in.Class(resolved.Name)
	if !ok || k.Decl().Kind() != symbols.Class || k.Decl().Flags()&symbols.Abstract != 0 {
		return false
	}
	constructor, has := k.Method(token.TextConstructor)
	return !has || constructor.Visibility() == symbols.Public || e.inside(constructor.Declaring())
}

func (e effectSite) casts(c ast.Cast) bool {
	from := e.holds(c.Operand())
	switch c.Token() {
	case token.StringCast:
		return from.within(heldText)
	case token.BoolCast:
		return e.tested(c.Operand())
	case token.IntCast:
		return from.within(heldText | heldArray)
	case token.FloatCast:
		return from.within(heldOrdered | heldArray)
	case token.ArrayCast:
		return from.within(heldOrdered | heldArray)
	}
	return false
}

// quietCall tells whether a call itself goes well. What the callee does is looked at where its
// code is, and the code of PHP is known by what it was seen to do.
func (j *judge) quietCall(e effectSite, args ast.ArgList) bool {
	uses := e.seen.Uses(e.node.ID())
	quiet := !args.RestPlaceholder()
	for _, use := range uses {
		if use.Kind != analyzer.UseCall || use.Closure != 0 {
			quiet = false
			continue
		}
		of, ok := use.Declared(e.in)
		if !ok {
			quiet = false
			continue
		}
		quiet = j.quietCallee(e, use, of, args) && quiet
	}
	if len(uses) == 0 {
		return e.node.Kind() == ast.KindNew && args.Args().Len() == 0
	}
	for _, arg := range args.Args().All() {
		if arg.Unpack() || arg.Placeholder() || !arg.Name().IsNil() {
			return false
		}
	}
	return quiet
}

// counts are the functions that only throw for a mode which they are given beside what they count.
var counts = map[string]bool{callCount: true, callSizeof: true}

func (j *judge) quietCallee(e effectSite, use analyzer.Use, of analyzer.Declared, args ast.ArgList) bool {
	m := of.Member
	builtin := m.File().Path() == builtins.Path
	sees := false
	quiet := m.Doc()&codex.Deprecated == 0 && (use.Class == token.TextNone || m.Visibility() == symbols.Public || e.inside(of.Class))
	if builtin {
		thrown, ok := builtins.ThrownBy(use.Name)
		quiet = quiet && (ok && use.Class == token.TextNone && thrown.Quiet && (len(thrown.Classes) == 0 || counts[use.Name] && args.Args().Len() == 1) || e.effectless(use, of) && use.Class != token.TextNone)
		sees = !thrown.Silent || !thrown.RunsNone && len(thrown.Classes) == 0
	}
	if c, ok := ast.As[ast.StaticCall](e.node); ok && m.Flags()&symbols.Static == 0 && !token.EqualFoldASCII(c.Class().Span().Text(e.seen.Src), token.TextParent) {
		quiet = false
	}
	j.declared(m)
	at := 0
	given := args.Args()
	for p := range m.Params() {
		switch {
		case p.Flags()&symbols.Variadic != 0:
			for ; at < given.Len(); at++ {
				quiet = j.passes(e, p, given.At(at).Value(), sees) && quiet
			}
		case at < given.Len():
			quiet = j.passes(e, p, given.At(at).Value(), sees) && quiet
			at++
		default:
			quiet = quiet && p.Flags()&symbols.Optional != 0
		}
	}
	return quiet && (at == given.Len() || !builtin)
}

// declared notes what a callee is said to throw, also where its code does not.
func (j *judge) declared(m codex.Member) {
	for t := range m.Throws() {
		for atom := range t.Atoms() {
			if class := atom.Class(); class != token.TextNone {
				j.note(&j.Throws, class)
			}
		}
	}
}

// passes tells whether an argument goes to its parameter as it is. Sees tells that the callee goes into objects.
func (j *judge) passes(e effectSite, p codex.Param, value ast.Expr, sees bool) bool {
	if p.Flags()&symbols.ByRef != 0 {
		j.reach(value, accessUpdate)
		return false
	}
	return j.accepted(e, p.Native(), value) && (!sees || !e.mayHoldObject(e.seen.NativeTypeOf(value.ID())))
}

func (e effectSite) mayHoldObject(t types.Type) bool {
	if t.IsNil() {
		return true
	}
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindArray, types.KindList:
			if e.mayHoldObject(atom.Value()) {
				return true
			}
		case types.KindShape:
			for item := range atom.Elems() {
				if e.mayHoldObject(item.Value()) {
					return true
				}
			}
			if rest := atom.Value(); !rest.IsNil() && e.mayHoldObject(rest) {
				return true
			}
		default:
			if kind, ok := heldBy[atom.Kind()]; !ok || kind&heldObject != 0 {
				return true
			}
		}
	}
	return false
}
