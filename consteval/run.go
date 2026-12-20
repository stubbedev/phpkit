package consteval

import "github.com/stubbedev/phpkit/ast"

func (e *Evaluator) Run(tree *ast.File) (Value, bool) {
	clear(e.vars)
	e.opaque = false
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
			return e.Eval(ret.Value()), true
		case ast.KindExprStmt:
			if x := ast.Narrow[ast.ExprStmt](s).Expr(); x.Kind() == ast.KindAssign {
				e.Eval(x)
				continue
			}
			e.taint()
		case ast.KindUse, ast.KindDeclare, ast.KindNop, ast.KindNamespace, ast.KindInlineHTML,
			ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl:
		default:
			e.taint()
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
