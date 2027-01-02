package fixes

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const asksType = "is_"

var wordConstants = [...]string{token.TextNull, token.TextTrue, token.TextFalse}

// inert tells whether an expression does nothing but give its value: nobody notices when it is
// left out.
func (f *fixer) inert(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindLiteral, ast.KindMagicConst, ast.KindClosure, ast.KindArrowFunction:
		return true
	case ast.KindVariable:
		return f.isSet(f.text(e.Span()))
	case ast.KindConstFetch:
		if slices.ContainsFunc(wordConstants[:], func(word string) bool { return token.EqualFoldASCII(word, f.text(e.Span())) }) {
			return true
		}
		r, ok := f.seen.Names.Lookup(ast.Narrow[ast.ConstFetch](e.Node()).Name().ID())
		return ok && r.Symbol == names.Constant && knownConstant(f.in, r)
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](e.Node())
		return f.inert(u.Operand()) && (u.Op() == token.Bang || u.Op() == token.Minus && f.only(u.Operand(), isNumber))
	case ast.KindBinary:
		return f.inertOperation(ast.Narrow[ast.Binary](e.Node()))
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](e.Node())
		return f.inert(t.Cond()) && (t.Then().IsNil() || f.inert(t.Then())) && f.inert(t.Else())
	case ast.KindArray:
		for _, item := range ast.Narrow[ast.Array](e.Node()).Items().All() {
			if item.ByRef() || item.Unpack() || !f.inert(item.Value()) || !item.Key().IsNil() && (!f.inert(item.Key()) || !f.only(item.Key(), isKey)) {
				return false
			}
		}
		return true
	case ast.KindInstanceOf:
		i := ast.Narrow[ast.InstanceOf](e.Node())
		return i.Class().Kind() == ast.KindConstFetch && f.inert(i.Operand())
	case ast.KindIsset:
		for _, v := range ast.Narrow[ast.Isset](e.Node()).Vars().All() {
			if !f.inertPlace(v) {
				return false
			}
		}
		return true
	case ast.KindEmpty:
		operand := ast.Narrow[ast.Empty](e.Node()).Operand()
		return f.inertPlace(operand) || f.inert(operand)
	case ast.KindCall:
		return f.inertCall(ast.Narrow[ast.Call](e.Node()))
	}
	return false
}

func (f *fixer) isSet(name string) bool {
	return name == token.TextVariablePrefix+token.TextThis || slices.ContainsFunc(f.seen.VariablesAt(f.issue.Span.Start), func(v analyzer.Variable) bool {
		return token.TextVariablePrefix+v.Name == name && !v.Possibly
	})
}

func (f *fixer) inertOperation(b ast.Binary) bool {
	if b.Op() == token.Coalesce {
		return f.inertPlace(b.Left()) && f.inert(b.Right())
	}
	both := func(is func(types.Type) bool) bool { return f.only(b.Left(), is) && f.only(b.Right(), is) }
	if !f.inert(b.Left()) || !f.inert(b.Right()) {
		return false
	}
	switch b.Op() {
	case token.BooleanAnd, token.BooleanOr, token.And, token.Or, token.Xor, token.IsIdentical, token.IsNotIdentical:
		return true
	case token.Plus, token.Minus, token.Asterisk:
		return both(isNumber)
	case token.Dot:
		return both(isText)
	case token.IsEqual, token.IsNotEqual, token.LessThan, token.GreaterThan, token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.Spaceship:
		return both(func(t types.Type) bool { return isNumber(t) || isText(t) })
	}
	return false
}

// inertPlace tells whether asking if a variable or an item of it is set runs no code.
func (f *fixer) inertPlace(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindVariable:
		return true
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](e.Node())
		return !d.Dim().IsNil() && f.inertPlace(d.Array()) && f.only(d.Array(), isArray) && f.inert(d.Dim()) && f.only(d.Dim(), isKey)
	}
	return false
}

// inertCall tells of a call that asks for the type of a value.
func (f *fixer) inertCall(c ast.Call) bool {
	fn, ok := f.called(c)
	if !ok || !strings.HasPrefix(fn.Name(), asksType) || !builtins.Effectless(fn.Name()) {
		return false
	}
	for p := range fn.Params() {
		if !p.Native().IsNil() && p.Native().Kind() != types.KindMixed {
			return false
		}
	}
	for _, arg := range c.Args().Args().All() {
		if arg.Unpack() || arg.Placeholder() || !arg.Name().IsNil() || !f.inert(arg.Value()) {
			return false
		}
	}
	return c.Args().Args().Len() == fn.NumParams()
}

// only tells whether PHP itself says that an expression has values of some types only.
func (f *fixer) only(e ast.Expr, is func(types.Type) bool) bool {
	t := f.seen.NativeTypeOf(e.ID())
	if t.IsNil() {
		return false
	}
	for atom := range t.Atoms() {
		if !is(atom) {
			return false
		}
	}
	return true
}

func isNumber(t types.Type) bool {
	switch t.Kind() {
	case types.KindInt, types.KindIntLit, types.KindFloat, types.KindFloatLit:
		return true
	}
	return false
}

func isText(t types.Type) bool {
	switch t.Kind() {
	case types.KindString, types.KindStringLit, types.KindClassString, types.KindClassStringLit:
		return true
	}
	return isKey(t)
}

func isKey(t types.Type) bool {
	switch t.Kind() {
	case types.KindInt, types.KindIntLit, types.KindString, types.KindStringLit, types.KindArrayKey:
		return true
	}
	return false
}

// isValue tells of the types that are neither null nor may be.
func isValue(t types.Type) bool {
	return isNumber(t) || isText(t) || isTruth(t) || isArray(t) || t.Kind() == types.KindNamed || t.Kind() == types.KindObject
}

func isArray(t types.Type) bool {
	switch t.Kind() {
	case types.KindArray, types.KindList, types.KindShape:
		return true
	}
	return false
}

func isTruth(t types.Type) bool {
	switch t.Kind() {
	case types.KindBool, types.KindTrue, types.KindFalse:
		return true
	}
	return false
}

// held tells whether an expression may give an object, which does something when it is let go of.
func held(t types.Type) bool {
	if t.IsNil() {
		return true
	}
	for atom := range t.Atoms() {
		switch {
		case isNumber(atom), isText(atom), isTruth(atom), isNull(atom):
		case types.IsEmptyShape(atom), (atom.Kind() == types.KindArray || atom.Kind() == types.KindList) && !held(atom.Value()):
		default:
			return true
		}
	}
	return false
}

// needed tells of a call whose result PHP warns about when it is not used.
func (f *fixer) needed(e ast.Expr) bool {
	for _, use := range f.seen.Uses(e.ID()) {
		if of, ok := use.Declared(f.in); ok && of.Member.Doc()&codex.NoDiscard != 0 {
			return true
		}
	}
	call, ok := ast.As[ast.Call](e)
	if !ok {
		return false
	}
	callee := f.seen.TypeOf(call.Callee().ID())
	return !callee.IsNil() && slices.ContainsFunc(slices.Collect(callee.Atoms()), types.Type.NoDiscard)
}

// runs tells whether an expression calls something or writes, apart from what PHP does by itself
// for it, such as reading a property.
func (f *fixer) runs(e ast.Expr) (found bool) {
	ast.Walk(e, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction:
			return false
		case ast.KindCall:
			found = found || !f.onlyGives(ast.Narrow[ast.Call](n))
		case ast.KindNew, ast.KindMethodCall, ast.KindStaticCall, ast.KindAssign, ast.KindPostfix, ast.KindInclude, ast.KindEval, ast.KindExit,
			ast.KindPrint, ast.KindClone, ast.KindThrow, ast.KindYield, ast.KindYieldFrom:
			found = true
		case ast.KindUnary:
			op := ast.Narrow[ast.Unary](n).Op()
			found = found || op == token.Increment || op == token.Decrement || op == token.At
		}
		return !found
	})
	return found
}

// onlyGives tells of a call of a function of PHP that does nothing but give its result.
func (f *fixer) onlyGives(c ast.Call) bool {
	fn, ok := f.called(c)
	return ok && builtins.Effectless(fn.Name())
}

// called gives the function of PHP that a call names.
func (f *fixer) called(c ast.Call) (fn codex.Member, ok bool) {
	name, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		return fn, false
	}
	r, ok := f.seen.Names.Lookup(name.Name().ID())
	if !ok {
		return fn, false
	}
	if fn, ok = f.in.Function(r.Name); !ok {
		fn, ok = f.in.Function(r.Effective())
	}
	return fn, ok && f.in.Builtin(fn.File())
}
