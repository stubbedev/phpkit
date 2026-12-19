package consteval

import (
	"maps"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

var writers = map[ast.Kind]bool{
	ast.KindAssign: true, ast.KindPostfix: true, ast.KindList: true, ast.KindUnset: true, ast.KindGlobal: true,
	ast.KindStatic: true, ast.KindForeach: true, ast.KindInclude: true, ast.KindEval: true,
	ast.KindVariableVariable: true, ast.KindClosure: true, ast.KindArrowFunction: true,
}

func (e *Evaluator) Iterations(loop ast.Foreach) ([]Evaluator, bool) {
	value, ok := ast.As[ast.Variable](loop.Value())
	if !ok || loop.ByRef() || e.writes(loop.Body().Node()) {
		return nil, false
	}
	key, hasKey := ast.As[ast.Variable](loop.Key())
	if !hasKey && !loop.Key().IsNil() {
		return nil, false
	}
	subject, ok := e.Eval(loop.Subject())
	if !ok || subject.Kind() != Array {
		return nil, false
	}
	out := make([]Evaluator, 0, len(subject.Items()))
	for _, item := range subject.Items() {
		it := *e
		it.vars = maps.Clone(e.vars)
		if it.vars == nil {
			it.vars = map[string]Value{}
		}
		it.vars[ast.VariableName(e.src, value)] = item.Value
		if hasKey {
			it.vars[ast.VariableName(e.src, key)] = item.Key
		}
		out = append(out, it)
	}
	return out, true
}

func (e *Evaluator) EnterLoop(loop ast.Foreach) {
	e.forget(loop.Key().Node())
	e.forget(loop.Value().Node())
}

func (e *Evaluator) writes(body ast.Node) bool {
	found := false
	ast.Walk(body, func(n ast.Node) bool {
		switch kind := n.Kind(); {
		case writers[kind]:
			found = true
		case kind == ast.KindUnary:
			op := ast.Narrow[ast.Unary](n).Op()
			found = found || op == token.Increment || op == token.Decrement
		case kind == ast.KindCall:
			found = found || e.writesScope(ast.Narrow[ast.Call](n))
		}
		return !found
	})
	return found
}
