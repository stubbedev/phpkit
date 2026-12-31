package twig

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	methodAddGlobal = "addGlobal"
	paramOfValue    = "value"
	globalValueAt   = 1
)

// global is a variable that every template has. The type is none if it is not known.
type global struct {
	name string
	of   types.Type
}

// addGlobal adds a global, which may hold any of the values that it is given at several places.
func (app *App) addGlobal(name string, of types.Type) {
	app.taken = true
	at := slices.IndexFunc(app.globals, func(g global) bool { return g.name == name })
	if at < 0 {
		app.globals = append(app.globals, global{strings.Clone(name), of})
		return
	}
	if held := &app.globals[at]; held.of.IsNil() || of.IsNil() {
		held.of = types.Type{}
	} else {
		held.of = app.arena.Union(held.of, of)
	}
}

// globalAdded reads a call that adds a global to the environment that code is given. One that it makes
// itself is of templates of its own.
func (r scanner) globalAdded(call ast.MethodCall, class ast.Node) {
	if !r.f.Is(call.Name(), methodAddGlobal) {
		return
	}
	in := surroundings{r, class, functionAround(class, call.Span())}
	if made, _, held := in.heldBy(call.Object()); held && made.Kind() == ast.KindNew {
		return
	}
	if to := in.valueOf(call.Object()); to.IsNil() || to.Kind() != types.KindNamed || !strings.EqualFold(to.Class(), classEnvironment) {
		return
	}
	named, given := call.Args().Find(0, paramName, r.f.Src)
	if !given {
		return
	}
	name, known := r.f.Literal(named)
	value, given := call.Args().Find(globalValueAt, paramOfValue, r.f.Src)
	if known && given {
		r.app.addGlobal(name, in.valueOf(value))
	}
}

// functionAround gives the innermost function or method around a place, and none for an arrow function,
// which sees the variables around it.
func functionAround(root ast.Node, at ast.Span) (around ast.Node) {
	ast.Walk(root, func(n ast.Node) bool {
		if !n.Span().Covers(at) {
			return false
		}
		switch n.Kind() {
		case ast.KindMethod, ast.KindFunctionDecl, ast.KindClosure:
			around = n
		}
		return true
	})
	return around
}

// surroundings are the class and the function that an expression is in.
type surroundings struct {
	scanner
	class, function ast.Node
}

// valueOf gives the type of an expression as far as the code around it tells: of a value that is written
// there, a new object, and a parameter or a property with a type that nothing else is assigned to.
func (r surroundings) valueOf(x ast.Expr) types.Type {
	arena := r.app.arena
	if x.Kind() == ast.KindArray {
		return r.shapeOf(x)
	}
	if v, known := r.f.Eval(x); known {
		switch v.Kind() {
		case consteval.String:
			return arena.String(0)
		case consteval.Int:
			return arena.Int()
		case consteval.Float:
			return arena.Float()
		case consteval.Bool:
			return arena.Bool()
		}
		return types.Type{}
	}
	switch x.Kind() {
	case ast.KindNew:
		if name := r.f.ClassName(ast.Narrow[ast.New](x).Class()); name != token.TextNone && !token.IsClassFetchWord(name) {
			return arena.Named(strings.Clone(name), types.Exact)
		}
	case ast.KindVariable:
		if held, more, known := r.heldBy(x); known && len(more) == 0 {
			return r.valueOf(held)
		}
		if r.function.IsNil() || r.assigned(r.function, x) {
			return types.Type{}
		}
		for _, p := range paramsOf(r.function).All() {
			if r.same(p.Var().Expr(), x) {
				return r.ofParam(p)
			}
		}
	case ast.KindPropertyFetch:
		fetch := ast.Narrow[ast.PropertyFetch](x)
		if name := r.f.Identifier(fetch.Name()); r.f.IsThis(fetch.Object()) && name != token.TextNone && !r.assigned(r.class, x) {
			return r.ofProperty(name)
		}
	}
	return types.Type{}
}

func (r surroundings) same(x, y ast.Expr) bool {
	return x.Span().Text(r.f.Src) == y.Span().Text(r.f.Src)
}

// assigned tells whether code assigns anything but another variable to what an expression stands for.
func (r surroundings) assigned(in ast.Node, x ast.Expr) (found bool) {
	ast.Walk(in, func(n ast.Node) bool {
		if set, ok := ast.As[ast.Assign](n); ok && r.same(set.Target(), x) && (set.Value().Kind() != ast.KindVariable || x.Kind() == ast.KindVariable) {
			found = true
		}
		return !found
	})
	return found
}

func paramsOf(function ast.Node) ast.Nodes[ast.Param] {
	switch function.Kind() {
	case ast.KindMethod:
		return ast.Narrow[ast.Method](function).Params()
	case ast.KindFunctionDecl:
		return ast.Narrow[ast.FunctionDecl](function).Params()
	default:
		return ast.Narrow[ast.Closure](function).Params()
	}
}

func (r surroundings) ofParam(p ast.Param) types.Type {
	of := r.native(p.Type())
	if v, known := r.f.Eval(p.Default()); known && v.Kind() == consteval.Null && !of.IsNil() {
		return r.app.arena.Union(of, r.app.arena.Null())
	}
	return of
}

// ofProperty gives the type of a property that the class declares, or its constructor.
func (r surroundings) ofProperty(name string) (of types.Type) {
	is := func(v ast.Variable) bool { return ast.VariableName(r.f.Src, v) == name }
	ast.Walk(r.class, func(n ast.Node) bool {
		if property, ok := ast.As[ast.Property](n); ok {
			for _, item := range property.Items().All() {
				if is(item.Var()) {
					of = r.native(property.Type())
				}
			}
		}
		if p, ok := ast.As[ast.Param](n); ok && p.Modifiers().Len() > 0 && is(p.Var()) {
			of = r.ofParam(p)
		}
		return of.IsNil()
	})
	return of
}
