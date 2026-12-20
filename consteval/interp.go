package consteval

import (
	"math/big"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
)

const doubleQuote = string(rune(token.CharDoubleQuote))

type Options struct {
	File      string
	Functions Functions
	Constant  func(name string) (Value, bool)
}

type Interpreter struct {
	src    string
	names  *names.Table
	opts   Options
	vars   map[string]Value
	opaque bool
}

func NewInterpreter(src string, table *names.Table, opts Options) *Interpreter {
	return &Interpreter{src: src, names: table, opts: opts, vars: map[string]Value{}}
}

func (in *Interpreter) Run(tree *ast.File) (Value, bool) {
	mayReturn := false
	for s := range tree.Program().TopLevel() {
		switch s.Kind() {
		case ast.KindReturn:
			ret := ast.Narrow[ast.Return](s)
			switch {
			case mayReturn:
				return UnknownValue(), true
			case ret.Value().IsNil():
				return Value{}, true
			}
			return in.Eval(ret.Value()), true
		case ast.KindExprStmt:
			if x := ast.Narrow[ast.ExprStmt](s).Expr(); x.Kind() == ast.KindAssign {
				in.Eval(x)
				continue
			}
			in.taint()
		case ast.KindUse, ast.KindDeclare, ast.KindNop, ast.KindNamespace, ast.KindInlineHTML,
			ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl:
		default:
			in.taint()
			mayReturn = mayReturn || containsReturn(s.Node())
		}
	}
	if mayReturn {
		return UnknownValue(), true
	}
	return Value{}, false
}

func containsReturn(n ast.Node) bool {
	found := false
	ast.Walk(n, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindReturn:
			found = true
		case ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl, ast.KindClassDecl:
			return false
		}
		return !found
	})
	return found
}

func (in *Interpreter) taint() {
	clear(in.vars)
	in.opaque = true
}

func (in *Interpreter) variable(name string) Value {
	if v, ok := in.vars[name]; ok {
		return v
	}
	if in.opaque {
		return UnknownValue()
	}
	return Value{}
}

func (in *Interpreter) Eval(x ast.Expr) Value {
	switch x.Kind() {
	case ast.KindLiteral:
		return in.literal(ast.Narrow[ast.Literal](x))
	case ast.KindInterpolatedString:
		return in.interpolated(ast.Narrow[ast.InterpolatedString](x))
	case ast.KindMagicConst:
		return in.magic(ast.Narrow[ast.MagicConst](x))
	case ast.KindConstFetch:
		return in.constant(ast.Narrow[ast.ConstFetch](x))
	case ast.KindClassConstFetch:
		return in.classConstant(ast.Narrow[ast.ClassConstFetch](x))
	case ast.KindArray:
		return in.array(ast.Narrow[ast.Array](x))
	case ast.KindVariable:
		return in.variable(ast.VariableName(in.src, ast.Narrow[ast.Variable](x)))
	case ast.KindArrayDimFetch:
		return in.dim(ast.Narrow[ast.ArrayDimFetch](x))
	case ast.KindAssign:
		return in.assign(ast.Narrow[ast.Assign](x))
	case ast.KindBinary:
		return in.binary(ast.Narrow[ast.Binary](x))
	case ast.KindUnary:
		return in.unary(ast.Narrow[ast.Unary](x))
	case ast.KindCast:
		c := ast.Narrow[ast.Cast](x)
		if convert, ok := casts[c.Token()]; ok {
			return convert(in.Eval(c.Operand()))
		}
	case ast.KindTernary:
		return in.ternary(ast.Narrow[ast.Ternary](x))
	case ast.KindCall:
		return in.call(ast.Narrow[ast.Call](x))
	case ast.KindStaticCall:
		return in.staticCall(ast.Narrow[ast.StaticCall](x))
	case ast.KindMatch:
		return in.match(ast.Narrow[ast.Match](x))
	}
	return UnknownValue()
}

func (in *Interpreter) literal(lit ast.Literal) Value {
	switch lit.Token() {
	case token.ConstantString:
		if s, ok := ast.StringValue(lit.Expr(), in.src); ok {
			return StringValue(s)
		}
	case token.IntegerLiteral:
		digits := literalDigits(lit, in.src)
		if n, err := strconv.ParseInt(digits, anyBase, floatBits); err == nil {
			return intValue(n)
		}
		if whole, ok := new(big.Int).SetString(digits, anyBase); ok {
			f, _ := new(big.Float).SetInt(whole).Float64()
			return floatValue(f)
		}
	case token.FloatLiteral:
		if f, err := strconv.ParseFloat(literalDigits(lit, in.src), floatBits); err == nil {
			return floatValue(f)
		}
	}
	return UnknownValue()
}

func literalDigits(lit ast.Literal, src string) string {
	return strings.ReplaceAll(lit.Span().Text(src), string(rune(token.CharUnderscore)), token.TextNone)
}

func (in *Interpreter) interpolated(s ast.InterpolatedString) Value {
	if s.Token() != token.DoubleQuote {
		return UnknownValue()
	}
	var b strings.Builder
	for _, part := range s.Parts().All() {
		if part.Kind() == ast.KindStringPart {
			text, ok := lexer.Unquote(doubleQuote + part.Span().Text(in.src) + doubleQuote)
			if !ok {
				return UnknownValue()
			}
			b.WriteString(text)
			continue
		}
		text, ok := in.Eval(part).StringCast()
		if !ok {
			return UnknownValue()
		}
		b.WriteString(text)
	}
	return StringValue(b.String())
}

func (in *Interpreter) magic(m ast.MagicConst) Value {
	switch m.Token() {
	case token.DirConst:
		return StringValue(filepath.Dir(in.opts.File))
	case token.FileConst:
		return StringValue(in.opts.File)
	case token.NamespaceConst:
		return StringValue(in.names.Namespace(m.Span().Start))
	}
	return UnknownValue()
}

func (in *Interpreter) constant(fetch ast.ConstFetch) Value {
	name := globalName(in.names, in.src, fetch.Name())
	if v, ok := knownConstant(name); ok {
		return v
	}
	if in.opts.Constant == nil {
		return UnknownValue()
	}
	if v, ok := in.opts.Constant(name); ok {
		return v
	}
	return UnknownValue()
}

func (in *Interpreter) classConstant(fetch ast.ClassConstFetch) Value {
	if class, ok := classNameOf(in.names, in.src, fetch); ok {
		return StringValue(class)
	}
	return UnknownValue()
}

func (in *Interpreter) array(a ast.Array) Value {
	b := newArrayBuilder(a.Items().Len())
	for _, item := range a.Items().All() {
		if item.IsNil() {
			continue
		}
		if item.ByRef() {
			return UnknownValue()
		}
		value := in.Eval(item.Value())
		switch {
		case item.Unpack() && value.kind == Array:
			b.merge(value)
		case item.Unpack():
			b.partial = true
		case item.Key().IsNil():
			b.push(value)
		default:
			b.setEvaluated(in.Eval(item.Key()), value)
		}
	}
	return b.value()
}

func (in *Interpreter) dim(fetch ast.ArrayDimFetch) Value {
	if fetch.Dim().IsNil() {
		return UnknownValue()
	}
	container := in.Eval(fetch.Array())
	switch container.kind {
	case Null:
		return Value{}
	case Array:
		key := arrayKey(in.Eval(fetch.Dim()))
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

func (in *Interpreter) assign(a ast.Assign) Value {
	name, ok := in.assigned(a.Target())
	if !ok {
		in.taint()
		return UnknownValue()
	}
	value := UnknownValue()
	if a.Op() == token.Equals && !a.ByRef() && a.Target().Kind() == ast.KindVariable {
		value = in.Eval(a.Value())
	}
	in.vars[name] = value
	return value
}

func (in *Interpreter) assigned(target ast.Expr) (string, bool) {
	switch target.Kind() {
	case ast.KindVariable:
		return ast.VariableName(in.src, ast.Narrow[ast.Variable](target)), true
	case ast.KindArrayDimFetch:
		return in.assigned(ast.Narrow[ast.ArrayDimFetch](target).Array())
	}
	return token.TextNone, false
}

func (in *Interpreter) binary(b ast.Binary) Value {
	op := b.Op()
	if logic, ok := logicOps[op]; ok {
		return in.logic(logic, b)
	}
	switch op {
	case token.Coalesce:
		if left := in.Eval(b.Left()); left.kind != Null {
			return left
		}
		return in.Eval(b.Right())
	case token.Dot:
		left, leftOK := in.Eval(b.Left()).StringCast()
		right, rightOK := in.Eval(b.Right()).StringCast()
		if !leftOK || !rightOK {
			return UnknownValue()
		}
		return StringValue(left + right)
	}
	apply, ok := binaryOps[op]
	if !ok {
		return UnknownValue()
	}
	return apply(in.Eval(b.Left()), in.Eval(b.Right()))
}

func (in *Interpreter) logic(op logicOp, b ast.Binary) Value {
	left, leftKnown := in.Eval(b.Left()).BoolCast()
	if leftKnown && op.decidedBy(left) {
		return BoolValue(left)
	}
	right, rightKnown := in.Eval(b.Right()).BoolCast()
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

func (in *Interpreter) unary(u ast.Unary) Value {
	operand := in.Eval(u.Operand())
	if u.Op() == token.At {
		return operand
	}
	if apply, ok := unaryOps[u.Op()]; ok {
		return apply(operand)
	}
	return UnknownValue()
}

func (in *Interpreter) ternary(t ast.Ternary) Value {
	cond := in.Eval(t.Cond())
	then := func() Value {
		if t.Then().IsNil() {
			return cond
		}
		return in.Eval(t.Then())
	}
	truth, known := cond.BoolCast()
	switch {
	case known && truth:
		return then()
	case known:
		return in.Eval(t.Else())
	}
	whenTrue, whenFalse := then(), in.Eval(t.Else())
	if same, sure := identical(whenTrue, whenFalse); sure && same {
		return whenTrue
	}
	return UnknownValue()
}

func (in *Interpreter) match(m ast.Match) Value {
	subject := in.Eval(m.Subject())
	fallback := ast.Expr{}
	for _, arm := range m.Arms().All() {
		if arm.Conds().Len() == 0 {
			fallback = arm.Body()
			continue
		}
		for _, cond := range arm.Conds().All() {
			same, known := identical(subject, in.Eval(cond))
			if !known {
				return UnknownValue()
			}
			if same {
				return in.Eval(arm.Body())
			}
		}
	}
	if fallback.IsNil() {
		return UnknownValue()
	}
	return in.Eval(fallback)
}

func (in *Interpreter) args(list ast.ArgList) ([]Value, bool) {
	args := list.Args()
	values := make([]Value, 0, args.Len())
	for _, arg := range args.All() {
		if !arg.Name().IsNil() || arg.Unpack() || arg.Placeholder() {
			return nil, false
		}
		values = append(values, in.Eval(arg.Value()))
	}
	return values, !list.RestPlaceholder()
}

func (in *Interpreter) invoke(key string, list ast.ArgList) Value {
	fn, ok := in.opts.Functions[key]
	if !ok {
		return UnknownValue()
	}
	args, ok := in.args(list)
	if !ok || !fn.accepts(len(args)) {
		return UnknownValue()
	}
	return fn.Call(args)
}

func (in *Interpreter) call(c ast.Call) Value {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		return UnknownValue()
	}
	return in.invoke(FunctionKey(globalName(in.names, in.src, fetch.Name())), c.Args())
}

func (in *Interpreter) staticCall(c ast.StaticCall) Value {
	class, ok := className(in.names, c.Class())
	if !ok {
		return UnknownValue()
	}
	return in.invoke(MethodKey(class, c.Name().Span().Text(in.src)), c.Args())
}
