package consteval

import (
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
)

var functions = map[string]func([]Value) (Value, bool){token.TextDirname: dirnameCall}

var scopeWriters = map[string]bool{token.TextExtract: true, token.TextParseStr: true}

type Evaluator struct {
	src   string
	names *names.Table
	vars  map[string]Value
}

func New(src string, table *names.Table) Evaluator {
	return Evaluator{src: src, names: table}
}

func Returned(tree *ast.File, src string, table *names.Table) (Value, bool) {
	e := New(src, table)
	for s := range tree.Program().TopLevel() {
		if ret, ok := ast.As[ast.Return](s); ok {
			return e.Eval(ret.Value())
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
	if v, ok := e.Eval(value); ok {
		if e.vars == nil {
			e.vars = map[string]Value{}
		}
		e.vars[name] = v
		return
	}
	e.forget(value.Node())
	delete(e.vars, name)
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

func (e *Evaluator) forget(n ast.Node) {
	if len(e.vars) == 0 {
		return
	}
	ast.Walk(n, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindVariable:
			delete(e.vars, ast.VariableName(e.src, ast.Narrow[ast.Variable](n)))
		case ast.KindInclude, ast.KindEval, ast.KindVariableVariable:
			clear(e.vars)
		case ast.KindCall:
			if e.writesScope(ast.Narrow[ast.Call](n)) {
				clear(e.vars)
			}
		}
		return true
	})
}

func (e *Evaluator) Eval(x ast.Expr) (Value, bool) {
	if x.IsNil() {
		return Value{}, false
	}
	switch x.Kind() {
	case ast.KindLiteral:
		return e.literal(ast.Narrow[ast.Literal](x))
	case ast.KindMagicConst:
		return e.magic(ast.Narrow[ast.MagicConst](x))
	case ast.KindConstFetch:
		return e.constant(ast.Narrow[ast.ConstFetch](x))
	case ast.KindClassConstFetch:
		return e.className(ast.Narrow[ast.ClassConstFetch](x))
	case ast.KindBinary:
		return e.binary(ast.Narrow[ast.Binary](x))
	case ast.KindCall:
		return e.call(ast.Narrow[ast.Call](x))
	case ast.KindArray:
		return e.array(ast.Narrow[ast.Array](x))
	case ast.KindVariable:
		v, ok := e.vars[ast.VariableName(e.src, ast.Narrow[ast.Variable](x))]
		return v, ok
	}
	return Value{}, false
}

func (e *Evaluator) literal(lit ast.Literal) (Value, bool) {
	switch lit.Token() {
	case token.ConstantString:
		s, ok := ast.StringValue(lit.Expr(), e.src)
		return StringValue(s), ok
	case token.IntegerLiteral:
		n, err := strconv.ParseInt(literalDigits(lit, e.src), anyBase, 64)
		return intValue(n), err == nil
	}
	return Value{}, false
}

func (e *Evaluator) magic(m ast.MagicConst) (Value, bool) {
	switch m.Token() {
	case token.DirConst:
		return pathValue(token.TextCurrentDir), true
	case token.FileConst:
		return Value{kind: ThisFile}, true
	case token.NamespaceConst:
		return StringValue(e.names.Namespace(m.Span().Start)), true
	}
	return Value{}, false
}

func globalName(table *names.Table, src string, n ast.Name) string {
	if r, ok := table.Lookup(n.ID()); ok {
		return r.Effective()
	}
	return lexer.TrimLeadingSeparator(n.Span().Text(src))
}

func (e *Evaluator) constant(fetch ast.ConstFetch) (Value, bool) {
	name := globalName(e.names, e.src, fetch.Name())
	if v, ok := knownConstant(name); ok {
		return v, true
	}
	ref := Part{PartConstant, name}
	if r, ok := e.names.Lookup(fetch.Name().ID()); ok {
		ref.Text = r.Name
		if r.Fallback {
			ref.Kind = PartConstantOrGlobal
		}
	}
	return Value{kind: Composite, parts: []Part{ref}}, true
}

func knownConstant(name string) (Value, bool) {
	switch {
	case strings.EqualFold(name, token.TextTrue):
		return BoolValue(true), true
	case strings.EqualFold(name, token.TextFalse):
		return BoolValue(false), true
	case strings.EqualFold(name, token.TextNull):
		return Value{}, true
	case name == token.TextDirectorySeparator:
		return StringValue(token.TextPathSeparator), true
	}
	return Value{}, false
}

func (e *Evaluator) className(fetch ast.ClassConstFetch) (Value, bool) {
	class, ok := classNameOf(e.names, e.src, fetch)
	return StringValue(class), ok
}

func classNameOf(table *names.Table, src string, fetch ast.ClassConstFetch) (string, bool) {
	id, ok := ast.As[ast.IdentifierExpr](fetch.Name())
	if !ok || !strings.EqualFold(id.Span().Text(src), token.TextClass) {
		return token.TextNone, false
	}
	return className(table, fetch.Class())
}

func className(table *names.Table, x ast.Expr) (string, bool) {
	class, ok := ast.As[ast.ConstFetch](x)
	if !ok {
		return token.TextNone, false
	}
	r, ok := table.Lookup(class.Name().ID())
	if !ok || strings.EqualFold(r.Name, token.TextSelf) || strings.EqualFold(r.Name, token.TextStatic) || strings.EqualFold(r.Name, token.TextParent) {
		return token.TextNone, false
	}
	return r.Name, true
}

func (e *Evaluator) binary(b ast.Binary) (Value, bool) {
	if b.Op() != token.Dot {
		return Value{}, false
	}
	left, ok := e.Eval(b.Left())
	if !ok {
		return Value{}, false
	}
	right, ok := e.Eval(b.Right())
	if !ok {
		return Value{}, false
	}
	return concat(left, right)
}

func concat(left, right Value) (Value, bool) {
	r, rightText := right.concatText()
	if left.kind == Path && rightText {
		if v, ok := appendToPath(left.text, r); ok {
			return v, true
		}
	}
	if l, ok := left.concatText(); ok && rightText {
		return StringValue(l + r), true
	}
	return composite(left, right)
}

func (e *Evaluator) callee(c ast.Call, dst []byte) ([]byte, bool) {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		return dst, false
	}
	return token.AppendLowerASCII(dst, globalName(e.names, e.src, fetch.Name())), true
}

func (e *Evaluator) writesScope(c ast.Call) bool {
	var buf [keyBuffer]byte
	key, ok := e.callee(c, buf[:0])
	return ok && scopeWriters[string(key)]
}

func (e *Evaluator) call(c ast.Call) (Value, bool) {
	var buf [keyBuffer]byte
	key, ok := e.callee(c, buf[:0])
	if !ok {
		return Value{}, false
	}
	fn, ok := functions[string(key)]
	if !ok {
		return Value{}, false
	}
	args := c.Args().Args()
	values := make([]Value, 0, args.Len())
	for _, arg := range args.All() {
		if !arg.Name().IsNil() || arg.Unpack() || arg.Placeholder() {
			return Value{}, false
		}
		v, ok := e.Eval(arg.Value())
		if !ok {
			return Value{}, false
		}
		values = append(values, v)
	}
	return fn(values)
}

func (e *Evaluator) array(a ast.Array) (Value, bool) {
	if a.Unclosed() {
		return Value{}, false
	}
	b := newArrayBuilder(a.Items().Len())
	for _, item := range a.Items().All() {
		if item.IsNil() || item.ByRef() || item.Unpack() {
			return Value{}, false
		}
		value, ok := e.Eval(item.Value())
		if !ok {
			return Value{}, false
		}
		if item.Key().IsNil() {
			b.push(value)
			continue
		}
		key, ok := e.Eval(item.Key())
		if key = arrayKey(key); !ok || key.kind != Int && key.kind != String {
			return Value{}, false
		}
		b.set(key, value)
	}
	return b.value(), true
}
