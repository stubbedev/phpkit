package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// aliasedNames are the variables of a function that may change where the function does not
// name them, since a reference holds them too.
type aliasedNames struct {
	names []string
	// every tells that a reference may hold a variable the function does not name.
	every bool
	known bool
}

func (r *aliasedNames) add(name string) {
	if !slices.Contains(r.names, name) {
		r.names = append(r.names, name)
	}
}

func (a *Analyzer) aliased(name string) bool {
	if a.atFileLevel() {
		return true
	}
	if !a.fn.aliased.known {
		a.fn.aliased.known = true
		a.collectAliased()
	}
	return a.fn.aliased.every || slices.Contains(a.fn.aliased.names, name)
}

// aliasedByCallee notes the variables a callee keeps a reference to.
func (a *Analyzer) aliasedByCallee(d declared, args []argument) {
	if !d.ok || !a.infersUndeclared() {
		return
	}
	for i, arg := range args {
		if p, ok := memberParam(d.member, i, arg.name); ok && p.Flags()&symbols.ByRef != 0 && a.keptBy(d, p) != 0 {
			a.noteAliased(arg.value)
		}
	}
}

func (a *Analyzer) noteAliased(e ast.Expr) {
	switch e.Kind() {
	case ast.KindVariable:
		a.fn.aliased.add(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](e)))
	case ast.KindVariableVariable:
		a.fn.aliased.every = true
	}
}

func (a *Analyzer) aliasedParams(params ast.Nodes[ast.Param]) {
	for _, p := range params.All() {
		if p.ByRef() {
			a.noteAliased(p.Var().Expr())
		}
	}
}

func (a *Analyzer) aliasedUses(uses ast.Nodes[ast.ClosureUse]) {
	for _, use := range uses.All() {
		if use.ByRef() {
			a.noteAliased(use.Var().Expr())
		}
	}
}

func (a *Analyzer) collectAliased() {
	a.aliasedParams(a.fn.head.params)
	a.aliasedUses(a.fn.head.uses)
	codex.WalkOwnCode(a.functionRoot(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindFunctionDecl:
			return false
		case ast.KindClosure:
			a.aliasedUses(ast.Narrow[ast.Closure](n).Uses())
			return false
		case ast.KindArrowFunction:
			a.aliasedParams(ast.Narrow[ast.ArrowFunction](n).Params())
		case ast.KindCall:
			if a.callsNamed(ast.Narrow[ast.Call](n), token.TextExtract) {
				a.fn.aliased.every = true
			}
		case ast.KindInclude, ast.KindEval:
			a.fn.aliased.every = true
		case ast.KindAssign:
			if as := ast.Narrow[ast.Assign](n); as.ByRef() {
				a.noteAliased(as.Target())
				a.noteAliased(as.Value())
			}
		case ast.KindArrayItem:
			if item := ast.Narrow[ast.ArrayItem](n); item.ByRef() {
				a.noteAliased(item.Value())
			}
		case ast.KindForeach:
			if loop := ast.Narrow[ast.Foreach](n); loop.ByRef() {
				a.noteAliased(loop.Value())
			}
		case ast.KindGlobal:
			for _, v := range ast.Narrow[ast.Global](n).Vars().All() {
				a.noteAliased(v)
			}
		case ast.KindStatic:
			for _, v := range ast.Narrow[ast.Static](n).Vars().All() {
				a.noteAliased(v.Var().Expr())
			}
		}
		return true
	})
}
