package consteval

import (
	"maps"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

var scopeBreakers = map[ast.Kind]bool{
	ast.KindGlobal: true, ast.KindStatic: true, ast.KindInclude: true, ast.KindEval: true,
	ast.KindVariableVariable: true, ast.KindClosure: true,
}

func (e *Evaluator) Iterations(loop ast.Foreach) ([]Evaluator, bool) {
	value, ok := ast.As[ast.Variable](loop.Value())
	if !ok || loop.ByRef() || e.breaksScope(loop.Body().Node()) {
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
	valueName := ast.VariableName(e.src, value)
	var keyName string
	if hasKey {
		keyName = ast.VariableName(e.src, key)
	}
	out := make([]Evaluator, 0, len(subject.Items()))
	for _, item := range subject.Items() {
		it := *e
		it.vars = maps.Clone(e.vars)
		if it.vars == nil {
			it.vars = map[string]Value{}
		}
		it.vars[valueName] = item.Value
		if hasKey {
			it.vars[keyName] = item.Key
		}
		it.forgetWrites(loop.Body().Node())
		if _, kept := it.vars[valueName]; !kept {
			return nil, false
		}
		if _, kept := it.vars[keyName]; hasKey && !kept {
			return nil, false
		}
		out = append(out, it)
	}
	return out, true
}

func (e *Evaluator) EnterLoop(loop ast.Foreach) {
	e.forget(loop.Key().Node())
	e.forget(loop.Value().Node())
}

func (e *Evaluator) breaksScope(body ast.Node) bool {
	found := false
	ast.Walk(body, func(n ast.Node) bool {
		switch kind := n.Kind(); {
		case scopeBreakers[kind]:
			found = true
		case kind == ast.KindCall:
			found = e.writesScope(ast.Narrow[ast.Call](n))
		}
		return !found
	})
	return found
}

func (e *Evaluator) forgetWrites(body ast.Node) {
	if len(e.vars) == 0 {
		return
	}
	ast.Walk(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindAssign:
			a := ast.Narrow[ast.Assign](n)
			e.forget(a.Target().Node())
			if a.ByRef() {
				e.forget(a.Value().Node())
			}
		case ast.KindPostfix:
			e.forget(ast.Narrow[ast.Postfix](n).Operand().Node())
		case ast.KindUnary:
			if u := ast.Narrow[ast.Unary](n); u.Op() == token.Increment || u.Op() == token.Decrement {
				e.forget(u.Operand().Node())
			}
		case ast.KindNew:
			e.forgetArgs(ast.Narrow[ast.New](n).Args())
		case ast.KindMethodCall:
			e.forgetArgs(ast.Narrow[ast.MethodCall](n).Args())
		case ast.KindStaticCall:
			e.forgetArgs(ast.Narrow[ast.StaticCall](n).Args())
		case ast.KindForeach:
			f := ast.Narrow[ast.Foreach](n)
			e.forget(f.Key().Node())
			e.forget(f.Value().Node())
			if f.ByRef() {
				e.forget(f.Subject().Node())
			}
		case ast.KindUnset, ast.KindGlobal, ast.KindStatic, ast.KindInclude, ast.KindEval, ast.KindVariableVariable:
			e.forget(n)
		case ast.KindCall:
			c := ast.Narrow[ast.Call](n)
			switch {
			case e.writesScope(c):
				clear(e.vars)
			case !e.readsOnly(c):
				e.forgetArgs(c.Args())
			}
		}
		return len(e.vars) > 0
	})
}

var readOnlyCalls = map[string]bool{
	token.TextDefine: true, token.TextDefined: true, token.TextClassAlias: true, token.TextFunctionExists: true,
	token.TextClassExists: true, token.TextInterfaceExists: true, token.TextTraitExists: true, token.TextEnumExists: true,
}

func (e *Evaluator) readsOnly(c ast.Call) bool {
	var buf [keyBuffer]byte
	key, ok := e.callee(c, buf[:0])
	if !ok {
		return false
	}
	_, pure := functions[string(key)]
	return pure || readOnlyCalls[string(key)]
}

func (e *Evaluator) forgetArgs(args ast.ArgList) {
	for _, arg := range args.Args().All() {
		if v := arg.Value(); v.Kind() == ast.KindVariable || v.Kind() == ast.KindArrayDimFetch {
			e.forget(v.Node())
		}
	}
}
