package consteval

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/names"
)

const taintStep = noOp

type Program struct {
	code    code
	steps   []int32
	result  int32
	returns bool
}

func Prepare(tree *ast.File, src string, table *names.Table) *Program {
	p := &Program{}
	c := compiler{src, table, &p.code}
	mayReturn := false
	for s := range tree.Program().TopLevel() {
		switch s.Kind() {
		case ast.KindReturn:
			ret := ast.Narrow[ast.Return](s)
			switch {
			case mayReturn:
				return p.returning(c.unknown())
			case ret.Value().IsNil():
				return p.returning(c.constant(Value{}))
			}
			return p.returning(c.compile(ret.Value()))
		case ast.KindExprStmt:
			if x := ast.Narrow[ast.ExprStmt](s).Expr(); x.Kind() == ast.KindAssign {
				p.steps = append(p.steps, c.compile(x))
				continue
			}
			p.steps = append(p.steps, taintStep)
		case ast.KindUse, ast.KindDeclare, ast.KindNop, ast.KindNamespace, ast.KindInlineHTML,
			ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl:
		default:
			p.steps = append(p.steps, taintStep)
			mayReturn = mayReturn || containsReturn(s.Node())
		}
	}
	if mayReturn {
		return p.returning(c.unknown())
	}
	return &Program{}
}

func (p *Program) returning(result int32) *Program {
	p.result, p.returns = result, true
	if p.code.ops[result].kind == opConst {
		p.steps = nil
	}
	p.code.layoutArrays()
	return p
}

func (p *Program) Run(opts Options) (Value, bool) {
	if !p.returns {
		return Value{}, false
	}
	m := machine{opts: opts}
	for _, step := range p.steps {
		if step == taintStep {
			m.taint()
			continue
		}
		m.eval(&p.code, step)
	}
	return m.eval(&p.code, p.result), true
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
