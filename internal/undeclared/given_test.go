package undeclared

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// place is a function that returns values, or a parameter or property that holds them.
type place struct {
	path  string
	start uint32
	name  string
}

// given are the values that the source itself puts in a place, whatever is declared or
// inferred for it.
type given map[place][]types.Type

func (g given) add(from given) {
	for at, values := range from {
		g[at] = append(g[at], values...)
	}
}

// enclosing is what stands around a node.
type enclosing struct {
	class, function ast.Node
	written         map[string]bool
	closure         bool
}

// placed walks a file with the places its code reads and writes.
type placed struct {
	inspected
	cb    *codex.Codebase
	given given
	read  func(n ast.Node, at place)
}

func (p *placed) walk(n ast.Node, in enclosing) {
	switch n.Kind() {
	case ast.KindClassDecl, ast.KindTraitDecl, ast.KindEnumDecl, ast.KindInterfaceDecl:
		in = enclosing{class: n}
	case ast.KindFunctionDecl, ast.KindMethod:
		in.function, in.closure, in.written = n, false, p.writtenIn(n)
	case ast.KindClosure, ast.KindArrowFunction:
		in.closure = true
	case ast.KindReturn:
		if !in.closure && !in.function.IsNil() {
			p.gives(p.function(in), ast.Narrow[ast.Return](n).Value())
		}
	case ast.KindPropertyItem:
		item := ast.Narrow[ast.PropertyItem](n)
		if at, ok := p.property(in, ast.VariableName(p.file.Src, item.Var())); ok {
			p.gives(at, item.Default())
		}
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](n)
		if at, ok := p.fetched(in, as.Target().Node()); ok && as.Op() == token.Equals {
			p.gives(at, as.Value())
		}
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		p.call(n)
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		if at, ok := p.fetched(in, n); ok && !in.written[n.Span().Text(p.file.Src)] {
			p.read(n, at)
		}
	case ast.KindVariable:
		if !in.closure && !in.function.IsNil() && !in.written[n.Span().Text(p.file.Src)] {
			at := p.function(in)
			at.name = ast.VariableName(p.file.Src, ast.Narrow[ast.Variable](n))
			p.read(n, at)
		}
	}
	ast.Children(n, func(child ast.Node) { p.walk(child, in) })
}

func (p *placed) function(in enclosing) place {
	return place{path: p.file.Scan.Path(), start: in.function.Span().Start}
}

func (p *placed) property(in enclosing, name string) (place, bool) {
	if in.class.IsNil() || in.class.Kind() != ast.KindClassDecl {
		return place{}, false
	}
	return place{path: p.file.Scan.Path(), start: in.class.Span().Start, name: name}, true
}

// fetched is the property of the class around the code that an expression names.
func (p *placed) fetched(in enclosing, n ast.Node) (place, bool) {
	receiver, name, _ := ast.MemberAccess(n)
	if receiver.IsNil() || n.Kind() != ast.KindPropertyFetch && n.Kind() != ast.KindStaticPropertyFetch {
		return place{}, false
	}
	switch strings.TrimPrefix(receiver.Span().Text(p.file.Src), token.TextVariablePrefix) {
	case token.TextThis, token.TextSelf, token.TextStatic:
		return p.property(in, strings.TrimPrefix(name.Span().Text(p.file.Src), token.TextVariablePrefix))
	}
	return place{}, false
}

// call notes what a call passes, and that it reads what the function returns.
func (p *placed) call(n ast.Node) {
	callees := p.inferred.Callees(n.ID())
	if len(callees) != 1 {
		return
	}
	m, ok := p.member(callees[0])
	if !ok {
		return
	}
	at := place{path: m.File().Path(), start: m.Span().Start}
	args := ast.ArgsOf(n)
	for i := range m.NumParams() {
		param := at
		param.name = m.Param(i).Name()
		if value, ok := args.Find(i, param.name, p.file.Src); ok {
			p.gives(param, value)
		}
	}
	p.read(n, at)
}

func (p *placed) member(callee analyzer.Callee) (codex.Member, bool) {
	if callee.Class == token.TextNone {
		return p.cb.Function(callee.Name)
	}
	class, ok := p.cb.Class(callee.Class)
	if !ok {
		return codex.Member{}, false
	}
	method, ok := class.Method(callee.Name)
	if !ok {
		return codex.Member{}, false
	}
	return method.Member(), true
}

// gives adds the values of an expression that says itself what it is, where the code
// comes by it.
func (p *placed) gives(at place, value ast.Expr) {
	if value.IsNil() {
		return
	}
	switch value.Kind() {
	case ast.KindTernary:
		branches := ast.Narrow[ast.Ternary](value)
		p.gives(at, branches.Then())
		p.gives(at, branches.Else())
	case ast.KindMatch:
		for _, arm := range ast.Narrow[ast.Match](value).Arms().All() {
			p.gives(at, arm.Body())
		}
	case ast.KindLiteral, ast.KindInterpolatedString, ast.KindArray, ast.KindNew, ast.KindCast, ast.KindClosure, ast.KindArrowFunction, ast.KindConstFetch:
		if t := p.declaredType(value.Node()); isKnown(t) && !p.inferred.TypeOf(value.ID()).IsNil() {
			p.given[at] = append(p.given[at], t)
		}
	}
}

// writtenIn gives the variables and properties that a function writes, as they are
// written there: what they hold afterwards says nothing of what they were given before.
func (p *placed) writtenIn(function ast.Node) map[string]bool {
	written := map[string]bool{}
	target := func(e ast.Expr) {
		if e.IsNil() {
			return
		}
		ast.Walk(e, func(n ast.Node) bool {
			switch n.Kind() {
			case ast.KindVariable, ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
				written[n.Span().Text(p.file.Src)] = true
			}
			return true
		})
	}
	ast.Walk(function, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindAssign:
			target(ast.Narrow[ast.Assign](n).Target())
		case ast.KindForeach:
			loop := ast.Narrow[ast.Foreach](n)
			target(loop.Key())
			target(loop.Value())
		case ast.KindPostfix:
			target(ast.Narrow[ast.Postfix](n).Operand())
		case ast.KindUnary:
			if step := ast.Narrow[ast.Unary](n); step.Op() == token.Increment || step.Op() == token.Decrement {
				target(step.Operand())
			}
		case ast.KindUnset:
			for _, e := range ast.Narrow[ast.Unset](n).Vars().All() {
				target(e)
			}
		}
		return true
	})
	return written
}
