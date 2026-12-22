package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const msgMixedAssignment = "%s takes a value that is declared as mixed"

func (a *Analyzer) mixedAssigned(target, source ast.Expr, value types.Type, s *scope) {
	if a.quiet > 0 || !a.enabled.has(MixedAssignment) || !isUnknown(value) || len(a.declared) != a.declaredFrom {
		return
	}
	root, ok := dimRoot(target)
	if !ok {
		return
	}
	name := ast.VariableName(a.src.Text, root)
	if strings.IndexByte(name, token.CharUnderscore) == 0 || !a.declaredMixed(source, s) || !a.insideKnownClass() || a.decidesBranch(name) {
		return
	}
	a.breach(MixedAssignment, target.Span(), msgMixedAssignment, target.Span().Text(a.src.Text))
}

func (a *Analyzer) declaredMixed(e ast.Expr, s *scope) bool {
	switch e.Kind() {
	case ast.KindVariable:
		return a.keepsArgument(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](e)))
	case ast.KindArrayDimFetch:
		return a.declaredMixed(ast.Narrow[ast.ArrayDimFetch](e).Array(), s)
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](e)
		return b.Op() == token.Coalesce && a.declaredMixed(b.Left(), s)
	case ast.KindCall:
		callee := ast.Narrow[ast.Call](e).Callee()
		return callee.Kind() == ast.KindVariable && a.declaredMixed(callee, s)
	case ast.KindMethodCall:
		object := ast.Narrow[ast.MethodCall](e).Object()
		return a.declaredMixed(object, s) && isUnknown(a.quietly(object, s).typ)
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return a.fetchesMixed(e, s)
	}
	return false
}

func (a *Analyzer) fetchesMixed(e ast.Expr, s *scope) bool {
	defer a.unrecorded()()
	p, ok := a.fetchedProperty(e, s)
	return ok && isUnknown(p.look.Member().Type())
}

func (a *Analyzer) decidesBranch(name string) bool {
	names, decides := []string{name}, false
	ast.Walk(a.fn.body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindIf:
			decides = decides || a.mentions(ast.Narrow[ast.If](n).Cond(), names)
		case ast.KindElseIf:
			decides = decides || a.mentions(ast.Narrow[ast.ElseIf](n).Cond(), names)
		}
		return !decides
	})
	return decides
}

func (a *Analyzer) returnsMixed(value ast.Expr, t types.Type, s *scope) {
	if a.inClosure() && a.enabled.has(MissingClosureReturnType) && isUnknown(t) && a.declaredMixed(value, s) {
		a.flow.mixedReturns++
	}
}
