package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

func (a *Analyzer) varTagNames(st ast.Stmt, s *scope) {
	if !a.reports(codes(UnknownVarTagVariable)) || st.Kind() == ast.KindConst {
		return
	}
	bound, only := a.boundByStatement(st)
	for t := range a.doc.TagsOf(phpdoc.TagVar) {
		name := t.VariableName(a.src.Text)
		if t.Type.IsNil() || name == token.TextNone || slices.Contains(bound, name) || !only && a.presenceOf(name, s) != absent {
			continue
		}
		a.report(named(UnknownVarTagVariable, st.Span(), name))
	}
}

func (a *Analyzer) boundByStatement(st ast.Stmt) (names []string, only bool) {
	switch st.Kind() {
	case ast.KindExprStmt:
		if as, ok := ast.As[ast.Assign](ast.Narrow[ast.ExprStmt](st).Expr()); ok {
			names = a.assignedNames(names, as.Target())
		}
		return names, false
	case ast.KindForeach:
		loop := ast.Narrow[ast.Foreach](st)
		names = a.variableNames(names, loop.Subject())
		names = a.variableNames(names, loop.Key())
		return a.assignedNames(names, loop.Value()), true
	case ast.KindStatic:
		for _, v := range ast.Narrow[ast.Static](st).Vars().All() {
			names = a.variableNames(names, v.Var().Expr())
		}
		return names, true
	case ast.KindGlobal:
		for _, v := range ast.Narrow[ast.Global](st).Vars().All() {
			names = a.variableNames(names, v)
		}
		return names, true
	}
	return nil, false
}

func (a *Analyzer) variableNames(names []string, e ast.Expr) []string {
	if v, ok := ast.As[ast.Variable](e); ok {
		return append(names, ast.VariableName(a.src.Text, v))
	}
	return names
}

func (a *Analyzer) assignedNames(names []string, target ast.Expr) []string {
	var items ast.Nodes[ast.ArrayItem]
	switch target.Kind() {
	case ast.KindArray:
		items = ast.Narrow[ast.Array](target).Items()
	case ast.KindList:
		items = ast.Narrow[ast.List](target).Items()
	default:
		return a.variableNames(names, target)
	}
	for _, item := range items.All() {
		names = a.assignedNames(names, item.Value())
	}
	return names
}
