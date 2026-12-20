package consteval

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
)

const (
	trueText         = "1"
	decimal          = 10
	anyBase          = 0
	minDirnameLevels = 1
	keyBuffer        = 64
	argStackSize     = 8
	doubleQuote      = string(rune(token.CharDoubleQuote))
)

var scopeWriters = map[string]bool{token.TextExtract: true, token.TextParseStr: true}

type Options struct {
	File      Value
	Functions Functions
	Constant  func(name names.Resolved) (Value, bool)
}

var symbolicFunctions = Functions{token.TextDirname: dirnameBuiltin}

func Symbolic() Options {
	return Options{File: Value{kind: ThisFile}, Functions: symbolicFunctions, Constant: symbolicConstant}
}

func symbolicConstant(r names.Resolved) (Value, bool) {
	if r.Effective() == token.TextDirectorySeparator {
		return StringValue(platformTexts[Unix].directorySeparator), true
	}
	return constantReference(r), true
}

func constantReference(r names.Resolved) Value {
	kind := PartConstant
	if r.Fallback {
		kind = PartConstantOrGlobal
	}
	return Value{kind: Composite, parts: &[]Part{{kind, r.Name}}}
}

type Evaluator struct {
	src      string
	names    *names.Table
	opts     Options
	vars     map[string]Value
	opaque   bool
	argStack []Value
}

func New(src string, table *names.Table, opts Options) Evaluator {
	return Evaluator{src: src, names: table, opts: opts, opaque: true}
}

func Returned(tree *ast.File, src string, table *names.Table) (Value, bool) {
	e := New(src, table, Symbolic())
	for s := range tree.Program().TopLevel() {
		if ret, ok := ast.As[ast.Return](s); ok {
			v := e.Eval(ret.Value())
			return v, v.Known()
		}
		e.Exec(s)
	}
	return Value{}, false
}

func (e *Evaluator) Exec(s ast.Stmt) {
	name, value, ok := e.assignment(s)
	if !ok {
		e.forgetWrites(s.Node())
		return
	}
	if v := e.Eval(value); v.Known() {
		e.set(name, v)
		return
	}
	e.forget(value.Node())
	e.drop(name)
}

func (e *Evaluator) assignment(s ast.Stmt) (string, ast.Expr, bool) {
	stmt, ok := ast.As[ast.ExprStmt](s)
	if !ok {
		return token.TextNone, ast.Expr{}, false
	}
	assign, ok := ast.As[ast.Assign](stmt.Expr())
	if !ok || assign.Op() != token.Equals || assign.ByRef() {
		return token.TextNone, ast.Expr{}, false
	}
	v, ok := ast.As[ast.Variable](assign.Target())
	if !ok {
		return token.TextNone, ast.Expr{}, false
	}
	return ast.VariableName(e.src, v), assign.Value(), true
}

func (e *Evaluator) set(name string, v Value) {
	if e.vars == nil {
		e.vars = map[string]Value{}
	}
	e.vars[name] = v
}

func (e *Evaluator) drop(name string) {
	if e.opaque {
		delete(e.vars, name)
		return
	}
	e.set(name, UnknownValue())
}

func (e *Evaluator) taint() {
	clear(e.vars)
	e.opaque = true
}

func (e *Evaluator) tracksNothing() bool { return e.opaque && len(e.vars) == 0 }

func (e *Evaluator) forget(n ast.Node) {
	if e.tracksNothing() {
		return
	}
	ast.Walk(n, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindVariable:
			e.drop(ast.VariableName(e.src, ast.Narrow[ast.Variable](n)))
		case ast.KindInclude, ast.KindEval, ast.KindVariableVariable:
			e.taint()
		case ast.KindCall:
			if e.writesScope(ast.Narrow[ast.Call](n)) {
				e.taint()
			}
		}
		return true
	})
}

func (e *Evaluator) variable(name string) Value {
	if v, ok := e.vars[name]; ok {
		return v
	}
	if e.opaque {
		return UnknownValue()
	}
	return Value{}
}

func (e *Evaluator) Eval(x ast.Expr) Value {
	if x.IsNil() {
		return UnknownValue()
	}
	switch x.Kind() {
	case ast.KindLiteral:
		return e.literal(ast.Narrow[ast.Literal](x))
	case ast.KindInterpolatedString:
		return e.interpolated(ast.Narrow[ast.InterpolatedString](x))
	case ast.KindMagicConst:
		return e.magic(ast.Narrow[ast.MagicConst](x))
	case ast.KindConstFetch:
		return e.constant(ast.Narrow[ast.ConstFetch](x))
	case ast.KindClassConstFetch:
		return e.classConstant(ast.Narrow[ast.ClassConstFetch](x))
	case ast.KindArray:
		return e.array(ast.Narrow[ast.Array](x))
	case ast.KindVariable:
		return e.variable(ast.VariableName(e.src, ast.Narrow[ast.Variable](x)))
	case ast.KindArrayDimFetch:
		return e.dim(ast.Narrow[ast.ArrayDimFetch](x))
	case ast.KindAssign:
		return e.assign(ast.Narrow[ast.Assign](x))
	case ast.KindBinary:
		return e.binary(ast.Narrow[ast.Binary](x))
	case ast.KindUnary:
		return e.unary(ast.Narrow[ast.Unary](x))
	case ast.KindCast:
		c := ast.Narrow[ast.Cast](x)
		if convert, ok := casts[c.Token()]; ok {
			return convert(e.Eval(c.Operand()))
		}
	case ast.KindTernary:
		return e.ternary(ast.Narrow[ast.Ternary](x))
	case ast.KindCall:
		return e.call(ast.Narrow[ast.Call](x))
	case ast.KindStaticCall:
		return e.staticCall(ast.Narrow[ast.StaticCall](x))
	case ast.KindMatch:
		return e.match(ast.Narrow[ast.Match](x))
	}
	return UnknownValue()
}

func (e *Evaluator) literal(lit ast.Literal) Value {
	switch lit.Token() {
	case token.ConstantString:
		if s, ok := ast.StringValue(lit.Expr(), e.src); ok {
			return StringValue(s)
		}
	case token.IntegerLiteral:
		digits := literalDigits(lit, e.src)
		if n, err := strconv.ParseInt(digits, anyBase, floatBits); err == nil {
			return IntValue(n)
		}
		if whole, ok := new(big.Int).SetString(digits, anyBase); ok {
			f, _ := new(big.Float).SetInt(whole).Float64()
			return FloatValue(f)
		}
	case token.FloatLiteral:
		if f, err := strconv.ParseFloat(literalDigits(lit, e.src), floatBits); err == nil {
			return FloatValue(f)
		}
	}
	return UnknownValue()
}

func literalDigits(lit ast.Literal, src string) string {
	return strings.ReplaceAll(lit.Span().Text(src), string(rune(token.CharUnderscore)), token.TextNone)
}

func (e *Evaluator) interpolated(s ast.InterpolatedString) Value {
	if s.Token() != token.DoubleQuote {
		return UnknownValue()
	}
	var b strings.Builder
	for _, part := range s.Parts().All() {
		if part.Kind() == ast.KindStringPart {
			text, ok := lexer.Unquote(doubleQuote + part.Span().Text(e.src) + doubleQuote)
			if !ok {
				return UnknownValue()
			}
			b.WriteString(text)
			continue
		}
		text, ok := e.Eval(part).StringCast()
		if !ok {
			return UnknownValue()
		}
		b.WriteString(text)
	}
	return StringValue(b.String())
}

func (e *Evaluator) magic(m ast.MagicConst) Value {
	switch m.Token() {
	case token.DirConst:
		if dir, ok := dirname(e.opts.File, minDirnameLevels); ok {
			return dir
		}
	case token.FileConst:
		return e.opts.File
	case token.NamespaceConst:
		return StringValue(e.names.Namespace(m.Span().Start))
	}
	return UnknownValue()
}

func resolvedName(table *names.Table, src string, n ast.Name) names.Resolved {
	if r, ok := table.Lookup(n.ID()); ok {
		return r
	}
	return names.Resolved{Name: lexer.TrimLeadingSeparator(n.Span().Text(src))}
}

func (e *Evaluator) constant(fetch ast.ConstFetch) Value {
	r := resolvedName(e.names, e.src, fetch.Name())
	if v, ok := knownConstant(r.Effective()); ok {
		return v
	}
	if e.opts.Constant == nil {
		return UnknownValue()
	}
	if v, ok := e.opts.Constant(r); ok {
		return v
	}
	return UnknownValue()
}

func knownConstant(name string) (Value, bool) {
	switch {
	case strings.EqualFold(name, token.TextTrue):
		return BoolValue(true), true
	case strings.EqualFold(name, token.TextFalse):
		return BoolValue(false), true
	case strings.EqualFold(name, token.TextNull):
		return Value{}, true
	}
	return Value{}, false
}

func (e *Evaluator) classConstant(fetch ast.ClassConstFetch) Value {
	id, ok := ast.As[ast.IdentifierExpr](fetch.Name())
	if !ok || !strings.EqualFold(id.Span().Text(e.src), token.TextClass) {
		return UnknownValue()
	}
	if class, ok := className(e.names, fetch.Class()); ok {
		return StringValue(class)
	}
	return UnknownValue()
}

func className(table *names.Table, x ast.Expr) (string, bool) {
	class, ok := ast.As[ast.ConstFetch](x)
	if !ok {
		return token.TextNone, false
	}
	r, ok := table.Lookup(class.Name().ID())
	if !ok || token.IsClassFetchWord(r.Name) {
		return token.TextNone, false
	}
	return r.Name, true
}

func (e *Evaluator) array(a ast.Array) Value {
	if a.Unclosed() {
		return UnknownValue()
	}
	b := NewArrayBuilder(a.Items().Len())
	for _, item := range a.Items().All() {
		if item.IsNil() {
			continue
		}
		if item.ByRef() {
			return UnknownValue()
		}
		value := e.Eval(item.Value())
		switch {
		case item.Unpack():
			b.Merge(value)
		case item.Key().IsNil():
			b.Push(value)
		default:
			b.Set(e.Eval(item.Key()), value)
		}
	}
	return b.Value()
}

func (e *Evaluator) dim(fetch ast.ArrayDimFetch) Value {
	if fetch.Dim().IsNil() {
		return UnknownValue()
	}
	container := e.Eval(fetch.Array())
	switch container.kind {
	case Null:
		return Value{}
	case Array:
		key := arrayKey(e.Eval(fetch.Dim()))
		if key.kind != Int && key.kind != String {
			return UnknownValue()
		}
		if v, ok := container.item(key); ok {
			return v
		}
		if container.Complete() {
			return Value{}
		}
	}
	return UnknownValue()
}

func (e *Evaluator) assign(a ast.Assign) Value {
	name, ok := e.assigned(a.Target())
	if !ok {
		e.taint()
		return UnknownValue()
	}
	value := UnknownValue()
	if a.Op() == token.Equals && !a.ByRef() && a.Target().Kind() == ast.KindVariable {
		value = e.Eval(a.Value())
	}
	e.set(name, value)
	return value
}

func (e *Evaluator) assigned(target ast.Expr) (string, bool) {
	switch target.Kind() {
	case ast.KindVariable:
		return ast.VariableName(e.src, ast.Narrow[ast.Variable](target)), true
	case ast.KindArrayDimFetch:
		return e.assigned(ast.Narrow[ast.ArrayDimFetch](target).Array())
	}
	return token.TextNone, false
}

func (e *Evaluator) binary(b ast.Binary) Value {
	op := b.Op()
	if logic, ok := logicOps[op]; ok {
		return e.logic(logic, b)
	}
	switch op {
	case token.Coalesce:
		if left := e.Eval(b.Left()); left.kind != Null {
			return left
		}
		return e.Eval(b.Right())
	case token.Dot:
		return concat(e.Eval(b.Left()), e.Eval(b.Right()))
	}
	apply, ok := binaryOps[op]
	if !ok {
		return UnknownValue()
	}
	return apply(e.Eval(b.Left()), e.Eval(b.Right()))
}

func concat(left, right Value) Value {
	r, rightText := right.StringCast()
	if l, ok := left.StringCast(); ok && rightText {
		return StringValue(l + r)
	}
	if left.kind == Path && rightText {
		if v, ok := appendToPath(left.text, r); ok {
			return v
		}
	}
	if v, ok := composite(left, right); ok {
		return v
	}
	return UnknownValue()
}

func (e *Evaluator) logic(op logicOp, b ast.Binary) Value {
	left, leftKnown := e.Eval(b.Left()).BoolCast()
	if leftKnown && op.decidedBy(left) {
		return BoolValue(left)
	}
	right, rightKnown := e.Eval(b.Right()).BoolCast()
	switch {
	case !rightKnown:
		return UnknownValue()
	case op.decidedBy(right):
		return BoolValue(right)
	case !leftKnown:
		return UnknownValue()
	case op == logicXor:
		return BoolValue(left != right)
	}
	return BoolValue(left)
}

func (e *Evaluator) unary(u ast.Unary) Value {
	operand := e.Eval(u.Operand())
	if u.Op() == token.At {
		return operand
	}
	if apply, ok := unaryOps[u.Op()]; ok {
		return apply(operand)
	}
	return UnknownValue()
}

func (e *Evaluator) ternary(t ast.Ternary) Value {
	cond := e.Eval(t.Cond())
	then := func() Value {
		if t.Then().IsNil() {
			return cond
		}
		return e.Eval(t.Then())
	}
	truth, known := cond.BoolCast()
	switch {
	case known && truth:
		return then()
	case known:
		return e.Eval(t.Else())
	}
	whenTrue, whenFalse := then(), e.Eval(t.Else())
	if same, sure := identical(whenTrue, whenFalse); sure && same {
		return whenTrue
	}
	return UnknownValue()
}

func (e *Evaluator) match(m ast.Match) Value {
	subject := e.Eval(m.Subject())
	fallback := ast.Expr{}
	for _, arm := range m.Arms().All() {
		if arm.Conds().Len() == 0 {
			fallback = arm.Body()
			continue
		}
		for _, cond := range arm.Conds().All() {
			same, known := identical(subject, e.Eval(cond))
			if !known {
				return UnknownValue()
			}
			if same {
				return e.Eval(arm.Body())
			}
		}
	}
	if fallback.IsNil() {
		return UnknownValue()
	}
	return e.Eval(fallback)
}

func (e *Evaluator) pushArgs(list ast.ArgList) bool {
	if e.argStack == nil {
		e.argStack = make([]Value, 0, argStackSize)
	}
	for _, arg := range list.Args().All() {
		if !arg.Name().IsNil() || arg.Unpack() || arg.Placeholder() {
			return false
		}
		value := e.Eval(arg.Value())
		e.argStack = append(e.argStack, value)
	}
	return !list.RestPlaceholder()
}

func (e *Evaluator) apply(fn Function, list ast.ArgList) Value {
	mark := len(e.argStack)
	result := UnknownValue()
	if e.pushArgs(list) && fn.accepts(len(e.argStack)-mark) {
		result = fn.Call(e.argStack[mark:])
	}
	clear(e.argStack[mark:])
	e.argStack = e.argStack[:mark]
	return result
}

func (e *Evaluator) callee(c ast.Call, dst []byte) ([]byte, bool) {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		return dst, false
	}
	return token.AppendLowerASCII(dst, resolvedName(e.names, e.src, fetch.Name()).Effective()), true
}

func (e *Evaluator) writesScope(c ast.Call) bool {
	var buf [keyBuffer]byte
	key, ok := e.callee(c, buf[:0])
	return ok && scopeWriters[string(key)]
}

func (e *Evaluator) call(c ast.Call) Value {
	var buf [keyBuffer]byte
	key, ok := e.callee(c, buf[:0])
	if !ok {
		return UnknownValue()
	}
	fn, ok := e.opts.Functions[string(key)]
	if !ok {
		return UnknownValue()
	}
	return e.apply(fn, c.Args())
}

func (e *Evaluator) staticCall(c ast.StaticCall) Value {
	class, ok := className(e.names, c.Class())
	if !ok {
		return UnknownValue()
	}
	var buf [keyBuffer]byte
	fn, ok := e.opts.Functions[string(appendMethodKey(buf[:0], class, c.Name().Span().Text(e.src)))]
	if !ok {
		return UnknownValue()
	}
	return e.apply(fn, c.Args())
}
