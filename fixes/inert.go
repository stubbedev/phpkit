package fixes

import (
	"context"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// inert tells whether an expression does nothing but give its value: nobody notices when it is
// left out.
func (f *fixer) inert(e ast.Expr) bool {
	does, err := f.s.EffectsOf(context.Background(), f.path, f.seen, e.Node())
	return err == nil && does.Nothing()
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
