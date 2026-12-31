package twig

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	classGlobals  = `Twig\Extension\GlobalsInterface`
	methodGlobals = "getGlobals"
)

// given is what the array that an extension gives has under a name.
type given struct {
	name string
	of   types.Type
	// sure tells that every array that the extension may give has it.
	sure bool
}

// globals reads the globals of a class that is an extension with some. One that not every array has is
// null where it lacks, as a variable that a template has not is.
func (r scanner) globals(decl symbols.ClassDecl, class ast.Node) {
	gives := false
	for _, name := range decl.Implements.All() {
		of, ok := r.f.Names.Lookup(name.ID())
		gives = gives || ok && strings.EqualFold(of.Name, classGlobals)
	}
	if !gives {
		return
	}
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok || !strings.EqualFold(m.Name().Span().Text(r.f.Src), methodGlobals) {
			continue
		}
		for _, one := range (surroundings{r, class, m.Member().Node()}).returned() {
			if !one.sure && !one.of.IsNil() {
				one.of = r.app.arena.Union(one.of, r.app.arena.Null())
			}
			r.app.addGlobal(one.name, one.of)
		}
	}
}

// returned gives what the arrays have that the function returns. Nothing is known of the types if one of
// the arrays is not.
func (r surroundings) returned() (all []given) {
	understood, arrays := true, 0
	ast.Walk(r.function, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl, ast.KindClassDecl:
			return false
		case ast.KindReturn:
			items, known := r.itemsOf(ast.Narrow[ast.Return](n).Value())
			understood = understood && known
			all = r.either(all, items, arrays == 0)
			arrays++
		}
		return true
	})
	if !understood {
		for i := range all {
			all[i].of = types.Type{}
		}
	}
	return all
}

// either gives what one of two arrays has. The first is none at all for the one that is read first.
func (r surroundings) either(all, more []given, first bool) []given {
	for i := range all {
		all[i].sure = all[i].sure && slices.ContainsFunc(more, func(g given) bool { return g.name == all[i].name && g.sure })
	}
	for _, one := range more {
		if at := slices.IndexFunc(all, func(g given) bool { return g.name == one.name }); at >= 0 {
			all[at].of = r.union(all[at].of, one.of)
		} else {
			one.sure = one.sure && first
			all = append(all, one)
		}
	}
	return all
}

func (r surroundings) union(x, y types.Type) types.Type {
	if x.IsNil() || y.IsNil() {
		return types.Type{}
	}
	return r.app.arena.Union(x, y)
}

// itemsOf gives what an array has that is written in code, or a variable that holds one and is given more
// items at most.
func (r surroundings) itemsOf(x ast.Expr) (items []given, known bool) {
	if x.IsNil() {
		return nil, false
	}
	if x.Kind() == ast.KindVariable {
		held, more, ok := r.heldBy(x)
		if !ok {
			return nil, false
		}
		if items, known = r.itemsOf(held); !known {
			return nil, false
		}
		for _, set := range more {
			name, literal := r.f.Literal(ast.Narrow[ast.ArrayDimFetch](set.Target()).Dim())
			if !literal {
				return items, false
			}
			of := r.valueOf(set.Value())
			if at := slices.IndexFunc(items, func(g given) bool { return g.name == name }); at >= 0 {
				items[at].of = r.union(items[at].of, of)
			} else {
				items = append(items, given{name: strings.Clone(name), of: of})
			}
		}
		return items, true
	}
	array, ok := ast.As[ast.Array](x)
	if !ok {
		return nil, false
	}
	known = true
	for _, item := range array.Items().All() {
		name, literal := r.f.Literal(item.Key())
		if !literal || item.Unpack() || item.ByRef() {
			known = false
			continue
		}
		of := r.valueOf(item.Value())
		if at := slices.IndexFunc(items, func(g given) bool { return g.name == name }); at >= 0 {
			items[at].of = of
		} else {
			items = append(items, given{name: strings.Clone(name), of: of, sure: true})
		}
	}
	return items, known
}

// heldBy gives the value that a variable of the function holds where it is read, with the assignments of
// items to it. It is known if the function sets it once, in none of its branches and before it is read,
// and nothing else can change it.
func (r surroundings) heldBy(x ast.Expr) (value ast.Expr, more []ast.Assign, known bool) {
	if r.function.IsNil() {
		return ast.Expr{}, nil, false
	}
	for _, stmt := range bodyOf(r.function).Stmts().All() {
		line, ok := ast.As[ast.ExprStmt](stmt)
		if !ok {
			continue
		}
		if set, ok := ast.As[ast.Assign](line.Expr()); ok && set.Op() == token.Equals && !set.ByRef() && r.same(set.Target(), x) && set.Span().End <= x.Span().Start {
			value = set.Value()
		}
	}
	if value.IsNil() {
		return ast.Expr{}, nil, false
	}
	places, harmless := 0, 0
	reads := func(e ast.Expr) {
		if !e.IsNil() && e.Span() != x.Span() && r.same(e, x) {
			harmless++
		}
	}
	sets := 0
	ast.Walk(r.function, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindVariable:
			if n.Span() != x.Span() && n.Span().Text(r.f.Src) == x.Span().Text(r.f.Src) {
				places++
			}
		case ast.KindAssign:
			set := ast.Narrow[ast.Assign](n)
			if set.Op() != token.Equals || set.ByRef() {
				return true
			}
			if r.same(set.Target(), x) {
				sets++
				harmless++
			}
			if item, ok := ast.As[ast.ArrayDimFetch](set.Target()); ok && !item.Dim().IsNil() && r.same(item.Array(), x) {
				more = append(more, set)
				harmless++
			}
		case ast.KindArrayItem:
			if item := ast.Narrow[ast.ArrayItem](n); !item.ByRef() {
				reads(item.Value())
			}
		case ast.KindReturn:
			reads(ast.Narrow[ast.Return](n).Value())
		case ast.KindMethodCall:
			reads(ast.Narrow[ast.MethodCall](n).Object())
		}
		return true
	})
	return value, more, sets == 1 && places == harmless
}

func bodyOf(function ast.Node) ast.Block {
	switch function.Kind() {
	case ast.KindMethod:
		return ast.Narrow[ast.Method](function).Body()
	case ast.KindFunctionDecl:
		return ast.Narrow[ast.FunctionDecl](function).Body()
	default:
		return ast.Narrow[ast.Closure](function).Body()
	}
}

// shapeOf gives the type of an array that is written in code, where every key is a text. It may have more:
// what a template is rendered with takes the place of a global, and not all that render it are known.
func (r surroundings) shapeOf(x ast.Expr) types.Type {
	arena := r.app.arena
	items, known := r.itemsOf(x)
	if !known || len(items) == 0 {
		return types.Type{}
	}
	shape := make([]types.Type, len(items))
	for i, one := range items {
		of := one.of
		if of.IsNil() {
			of = arena.Mixed(types.MixedAny)
		}
		shape[i] = arena.ShapeItem(arena.StringLit(one.name), of, !one.sure)
	}
	return arena.Shape(types.ShapeSpec{Items: shape, Unsealed: true})
}
