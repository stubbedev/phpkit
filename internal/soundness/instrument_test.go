package soundness

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	recordOpen     = "\\Phpkit\\Soundness\\seen(__FILE__, %d, ("
	recordClose    = "))"
	recordOverflow = "), true)"
)

type insertion struct {
	at   uint32
	text string
}

type instrumenter struct {
	src     string
	result  analyzer.Result
	skipped map[ast.NodeID]bool
	opened  []insertion
	closed  []insertion
}

func instrument(root ast.Node, src string, result analyzer.Result) string {
	in := &instrumenter{src: src, result: result, skipped: map[ast.NodeID]bool{}}
	in.visit(root)
	return in.rewritten()
}

func (in *instrumenter) rewritten() string {
	byPlace := func(x, y insertion) int { return cmp.Compare(x.at, y.at) }
	slices.SortStableFunc(in.opened, byPlace)
	slices.SortStableFunc(in.closed, byPlace)
	var out strings.Builder
	last := uint32(0)
	opened, closed := in.opened, in.closed
	for len(opened)+len(closed) > 0 {
		var next insertion
		if len(opened) == 0 || len(closed) > 0 && closed[0].at <= opened[0].at {
			next, closed = closed[0], closed[1:]
		} else {
			next, opened = opened[0], opened[1:]
		}
		out.WriteString(in.src[last:next.at])
		out.WriteString(next.text)
		last = next.at
	}
	out.WriteString(in.src[last:])
	return out.String()
}

func (in *instrumenter) place(e ast.Expr) {
	for !e.IsNil() {
		in.skip(e)
		switch e.Kind() {
		case ast.KindArrayDimFetch:
			e = ast.Narrow[ast.ArrayDimFetch](e).Array()
		case ast.KindPropertyFetch:
			e = ast.Narrow[ast.PropertyFetch](e).Object()
		case ast.KindMethodCall:
			e = ast.Narrow[ast.MethodCall](e).Object()
		case ast.KindArray:
			in.placeItems(ast.Narrow[ast.Array](e).Items())
			return
		case ast.KindList:
			in.placeItems(ast.Narrow[ast.List](e).Items())
			return
		default:
			return
		}
	}
}

func (in *instrumenter) placeItems(items ast.Nodes[ast.ArrayItem]) {
	for _, item := range items.All() {
		if !item.IsNil() {
			in.place(item.Value())
		}
	}
}

func (in *instrumenter) skip(e ast.Expr) {
	if !e.IsNil() {
		in.skipped[e.ID()] = true
	}
}

func (in *instrumenter) receiver(e ast.Expr) {
	if !e.IsNil() && strings.Contains(e.Span().Text(in.src), token.TextNullsafeObjectOperator) {
		in.place(e)
	}
}

// readLate leaves a variable that PHP reads after what follows it may have written to it: the call
// that records it would read it before.
func (in *instrumenter) readLate(first, following ast.Expr) {
	v, ok := ast.As[ast.Variable](first)
	if !ok || following.IsNil() {
		return
	}
	name := ast.VariableName(in.src, v)
	ast.Walk(following, func(n ast.Node) bool {
		if written, ok := ast.As[ast.Variable](writtenBy(n)); ok && ast.VariableName(in.src, written) == name || in.calledWith(n, name) {
			in.skip(first)
		}
		return !in.skipped[first.ID()]
	})
}

// calledWith tells whether a call may write to a variable by a reference: one that it is given, or
// one that something in the file takes.
func (in *instrumenter) calledWith(n ast.Node, name string) bool {
	switch n.Kind() {
	case ast.KindArg:
		given, ok := ast.As[ast.Variable](ast.Narrow[ast.Arg](n).Value())
		return ok && ast.VariableName(in.src, given) == name
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindNew:
		return strings.Contains(in.src, string(rune(token.CharAmpersand))+token.TextVariablePrefix+name)
	}
	return false
}

func writtenBy(n ast.Node) ast.Expr {
	switch n.Kind() {
	case ast.KindAssign:
		return ast.Narrow[ast.Assign](n).Target()
	case ast.KindPostfix:
		return ast.Narrow[ast.Postfix](n).Operand()
	case ast.KindUnary:
		if u := ast.Narrow[ast.Unary](n); u.Op() == token.Increment || u.Op() == token.Decrement {
			return u.Operand()
		}
	}
	return ast.Expr{}
}

func byReference(target ast.Expr) bool {
	found := false
	ast.Walk(target, func(n ast.Node) bool {
		if n.Kind() == ast.KindArrayItem {
			found = found || ast.Narrow[ast.ArrayItem](n).ByRef()
		}
		return !found
	})
	return found
}

func isPlace(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindVariable, ast.KindVariableVariable, ast.KindArrayDimFetch, ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return true
	}
	return false
}

func (in *instrumenter) visit(n ast.Node) {
	if isBlank(n.Span().Text(in.src)) {
		return
	}
	switch n.Kind() {
	case ast.KindAttributeGroup, ast.KindClassConst, ast.KindPropertyItem, ast.KindEnumCase, ast.KindConst, ast.KindDeclareDirective, ast.KindStaticVar,
		ast.KindGlobal, ast.KindClosureUse, ast.KindInlineHTML, ast.KindParam:
		return
	case ast.KindInterpolatedString:
		in.record(n, func() {})
		return
	}
	in.leavePlaces(n)
	in.leaveNames(n)
	in.record(n, func() { ast.Children(n, in.visit) })
}

func (in *instrumenter) leavePlaces(n ast.Node) {
	switch n.Kind() {
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](n)
		in.place(as.Target())
		if as.ByRef() || byReference(as.Target()) {
			in.place(as.Value())
		}
	case ast.KindArg:
		if arg := ast.Narrow[ast.Arg](n); !arg.Placeholder() && isPlace(arg.Value()) {
			in.place(arg.Value())
		}
	case ast.KindArrayItem:
		if item := ast.Narrow[ast.ArrayItem](n); item.ByRef() {
			in.place(item.Value())
		}
	case ast.KindForeach:
		f := ast.Narrow[ast.Foreach](n)
		in.place(f.Value())
		in.place(f.Key())
		if f.ByRef() || byReference(f.Value()) {
			in.place(f.Subject())
		}
	case ast.KindUnary:
		switch u := ast.Narrow[ast.Unary](n); u.Op() {
		case token.Increment, token.Decrement, token.Ampersand:
			in.place(u.Operand())
		}
	case ast.KindPostfix:
		in.place(ast.Narrow[ast.Postfix](n).Operand())
	case ast.KindIsset:
		for _, v := range ast.Narrow[ast.Isset](n).Vars().All() {
			in.place(v)
		}
	case ast.KindEmpty:
		in.place(ast.Narrow[ast.Empty](n).Operand())
	case ast.KindUnset:
		for _, v := range ast.Narrow[ast.Unset](n).Vars().All() {
			in.place(v)
		}
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](n)
		if b.Op() == token.Coalesce {
			in.place(b.Left())
		}
		in.readLate(b.Left(), b.Right())
	case ast.KindInstanceOf:
		i := ast.Narrow[ast.InstanceOf](n)
		in.readLate(i.Operand(), i.Class())
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](n)
		in.readLate(d.Array(), d.Dim())
	case ast.KindExprStmt:
		in.skip(ast.Narrow[ast.ExprStmt](n).Expr())
	case ast.KindFunctionDecl:
		if f := ast.Narrow[ast.FunctionDecl](n); f.ByRef() {
			in.leaveReturned(n)
		}
	case ast.KindMethod:
		if m := ast.Narrow[ast.Method](n); m.ByRef() {
			in.leaveReturned(n)
		}
	case ast.KindClosure:
		if c := ast.Narrow[ast.Closure](n); c.ByRef() {
			in.leaveReturned(n)
		}
	}
}

func (in *instrumenter) leaveReturned(body ast.Node) {
	ast.Walk(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindReturn:
			in.place(ast.Narrow[ast.Return](n).Value())
		case ast.KindYield:
			in.place(ast.Narrow[ast.Yield](n).Value())
		}
		return true
	})
}

func (in *instrumenter) leaveNames(n ast.Node) {
	switch n.Kind() {
	case ast.KindCatch:
		in.skip(ast.Narrow[ast.Catch](n).Var().Expr())
	case ast.KindCall:
		if callee := ast.Narrow[ast.Call](n).Callee(); !isPlace(callee) {
			in.skip(callee)
		}
	case ast.KindNew:
		in.skip(ast.Narrow[ast.New](n).Class())
	case ast.KindInstanceOf:
		in.skip(ast.Narrow[ast.InstanceOf](n).Class())
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](n)
		in.receiver(m.Object())
		in.skip(m.Name())
	case ast.KindVariableVariable:
		in.skip(ast.Narrow[ast.VariableVariable](n).Name())
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](n)
		in.receiver(p.Object())
		if codex.IsThis(p.Object(), in.src) {
			in.skip(p.Object())
		}
		in.skip(p.Name())
	case ast.KindArrayDimFetch:
		in.receiver(ast.Narrow[ast.ArrayDimFetch](n).Array())
	case ast.KindStaticCall:
		c := ast.Narrow[ast.StaticCall](n)
		in.skip(c.Class())
		in.skip(c.Name())
	case ast.KindStaticPropertyFetch:
		p := ast.Narrow[ast.StaticPropertyFetch](n)
		in.skip(p.Class())
		in.skip(p.Name())
	case ast.KindClassConstFetch:
		c := ast.Narrow[ast.ClassConstFetch](n)
		in.skip(c.Class())
		in.skip(c.Name())
	}
}

func (in *instrumenter) record(n ast.Node, inner func()) {
	if !recordable(n.Kind()) || in.skipped[n.ID()] || in.result.TypeOf(n.ID()).IsNil() {
		inner()
		return
	}
	in.opened = append(in.opened, insertion{n.Span().Start, fmt.Sprintf(recordOpen, n.ID())})
	inner()
	end := recordClose
	if in.mayOverflow(n) {
		end = recordOverflow
	}
	in.closed = append(in.closed, insertion{n.Span().End, end})
}

func (in *instrumenter) mayOverflow(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindBinary:
		switch ast.Narrow[ast.Binary](n).Op() {
		case token.Plus, token.Minus, token.Asterisk, token.Pow:
		default:
			return false
		}
	case ast.KindUnary, ast.KindAssign:
	default:
		return false
	}
	for atom := range in.result.TypeOf(n.ID()).Atoms() {
		switch atom.Kind() {
		case types.KindFloat, types.KindFloatLit, types.KindMixed:
			return false
		}
	}
	return true
}

func recordable(k ast.Kind) bool {
	switch k {
	case ast.KindVariable, ast.KindArray, ast.KindBinary, ast.KindUnary, ast.KindPostfix, ast.KindAssign, ast.KindTernary, ast.KindCast, ast.KindInstanceOf,
		ast.KindIsset, ast.KindEmpty, ast.KindClone, ast.KindYield, ast.KindYieldFrom, ast.KindCall, ast.KindNew, ast.KindMethodCall, ast.KindStaticCall,
		ast.KindPropertyFetch, ast.KindStaticPropertyFetch, ast.KindClassConstFetch, ast.KindArrayDimFetch, ast.KindConstFetch, ast.KindMatch,
		ast.KindInterpolatedString, ast.KindMagicConst, ast.KindPrint, ast.KindClosure, ast.KindArrowFunction:
		return true
	}
	return false
}
