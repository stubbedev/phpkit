package compiled

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/token"
)

// Lines are where compiled code has something without a name: from its first line to its last, and
// its rank among those of the same lines, as PHP keeps no columns. The zero value is nowhere.
type Lines struct{ First, Last, Rank uint32 }

func (l Lines) compare(other Lines) int {
	return cmp.Or(cmp.Compare(l.First, other.First), cmp.Compare(l.Last, other.Last), cmp.Compare(l.Rank, other.Rank))
}

// Called is what PHP knows a unit by as it runs it, in a trace or an extension.
type Called struct {
	// Class is that of a method or a hook with its namespace, and empty for an anonymous one, which
	// Made has.
	Class string
	Made  Lines
	// Name is that of a function with its namespace, of a method, or of the property of a hook
	// without its $. The code of a file and closures have none.
	Name string
	// Hook is the name of a hook.
	Hook string
	// At is where the unit is. Only closures and arrow functions are ranked: PHP compiles both to
	// the same.
	At Lines
	// Declared is the unit without its attributes.
	Declared ast.Span
}

// Called tells what each unit of the table that the code was read with is known by.
//
// Closures of the same lines are ranked by the function around them that PHP compiles by itself,
// the code of the file first, and then in the order in which they are compiled. Those in constant
// expressions come last, as PHP compiles them when they are first needed; it may need them in
// another order than that of the source, which is taken for it.
func (c Code) Called(source Source) []Called {
	n := namer{compiler: newCompiler(source, nil), called: make([]Called, len(source.Branches.Units)), made: map[ast.NodeID]Lines{}}
	n.anonymous()
	for i := range n.called {
		n.unitAt(i)
	}
	n.rank(c.order)
	return n.called
}

type namer struct {
	*compiler
	called []Called
	made   map[ast.NodeID]Lines
}

// anonymous finds the classes without a name, which are ranked in the order of the source.
func (n *namer) anonymous() {
	seen := map[Lines]uint32{}
	ast.Walk(n.Tree.Program(), func(node ast.Node) bool {
		if made, is := ast.As[ast.New](node); is && !made.Anonymous().IsNil() {
			class := made.Anonymous()
			at := Lines{First: n.lineAt(n.declared(class.Attrs(), class.Modifiers(), class.Span())), Last: n.lineAt(class.Span().End - 1)}
			rank := seen[at]
			seen[at]++
			at.Rank = rank
			n.made[class.Node().ID()] = at
		}
		return true
	})
}

// declared gives where a declaration goes on after its attributes and modifiers.
func (n *namer) declared(attrs ast.Nodes[ast.AttributeGroup], modifiers ast.Nodes[ast.Modifier], span ast.Span) uint32 {
	if modifiers.Len() > 0 {
		return n.next(modifiers.At(modifiers.Len() - 1).Span().End).Start
	}
	return n.begins(attrs, span)
}

func (n *namer) begins(attrs ast.Nodes[ast.AttributeGroup], span ast.Span) uint32 {
	if attrs.Len() == 0 {
		return span.Start
	}
	return n.next(attrs.At(attrs.Len() - 1).Span().End).Start
}

func (n *namer) unitAt(i int) {
	unit := n.Branches.Units[i]
	node := n.Tree.Node(unit.Node)
	span := node.Span()
	of := &n.called[i]
	of.Declared = span
	of.At = Lines{First: n.lineAt(span.Start), Last: n.lineAt(max(span.End, 1) - 1)}
	if unit.Class != 0 {
		of.Class, of.Made = n.classOf(n.Tree.Node(unit.Class))
	}
	switch unit.Kind {
	case branches.UnitFile:
		of.At = Lines{First: 1, Last: uint32(token.NumLines(n.Text))}
	case branches.UnitFunction:
		f := ast.Narrow[ast.FunctionDecl](node)
		of.Name = n.compiler.declared(f.Name().Span())
		of.Declared.Start = n.begins(f.Attrs(), span)
		of.At.First = n.lineAt(of.Declared.Start)
	case branches.UnitMethod:
		m := ast.Narrow[ast.Method](node)
		of.Name = m.Name().Span().Text(n.Text)
		of.Declared.Start = n.begins(m.Attrs(), span)
		of.At.First = n.methodLine(m)
	case branches.UnitHook:
		h := ast.Narrow[ast.PropertyHook](node)
		of.Name, of.Hook = n.property(unit), token.ToLowerASCII(h.Name().Span().Text(n.Text))
		of.Declared.Start = n.begins(h.Attrs(), span)
		of.At.First = n.lineAt(of.Declared.Start)
	case branches.UnitClosure:
		f := ast.Narrow[ast.Closure](node)
		of.Declared.Start = n.begins(f.Attrs(), span)
		of.At.First = n.closureLine(f.Attrs(), f.Static(), span)
	case branches.UnitArrowFunction:
		f := ast.Narrow[ast.ArrowFunction](node)
		of.Declared.Start = n.begins(f.Attrs(), span)
		of.At = Lines{First: n.closureLine(f.Attrs(), f.Static(), span), Last: n.lineAfter(span.End)}
	}
}

func (n *namer) classOf(class ast.Node) (string, Lines) {
	if at, is := n.made[class.ID()]; is {
		return token.TextNone, at
	}
	var name ast.Identifier
	switch class.Kind() {
	case ast.KindClassDecl:
		name = ast.Narrow[ast.ClassDecl](class).Name()
	case ast.KindInterfaceDecl:
		name = ast.Narrow[ast.InterfaceDecl](class).Name()
	case ast.KindTraitDecl:
		name = ast.Narrow[ast.TraitDecl](class).Name()
	case ast.KindEnumDecl:
		name = ast.Narrow[ast.EnumDecl](class).Name()
	default:
		return token.TextNone, Lines{}
	}
	return n.compiler.declared(name.Span()), Lines{}
}

// property gives the name of the one that a hook is of, which may be a promoted parameter.
func (n *namer) property(hook branches.Unit) (name string) {
	ast.Covering(n.Tree, hook.Span, func(node ast.Node) bool {
		switch node.Kind() {
		case ast.KindProperty:
			name = ast.VariableName(n.Text, ast.Narrow[ast.Property](node).Items().At(0).Var())
		case ast.KindParam:
			name = ast.VariableName(n.Text, ast.Narrow[ast.Param](node).Var())
		}
		return node.ID() != hook.Node
	})
	return name
}

// ranked is what the rank of a closure is told by.
type ranked struct {
	unit uint32
	root uint32
	// turn is when it is compiled, and late tells that this is not with its file.
	turn int
	late bool
}

func (n *namer) rank(order []uint32) {
	turns := make([]int, len(n.called))
	for i, unit := range slices.Backward(order) {
		turns[unit] = i + 1
	}
	roots := n.roots()
	var all []ranked
	for i, unit := range n.Branches.Units {
		if unit.Kind == branches.UnitClosure || unit.Kind == branches.UnitArrowFunction {
			one := ranked{unit: uint32(i), root: roots[i], turn: turns[i], late: turns[i] == 0}
			if one.late {
				one.turn = i
			}
			all = append(all, one)
		}
	}
	slices.SortFunc(all, func(x, y ranked) int {
		return cmp.Or(n.called[x.unit].At.compare(n.called[y.unit].At), lateness(x, y), n.compareRoots(x, y), cmp.Compare(x.turn, y.turn))
	})
	for i := 1; i < len(all); i++ {
		before, at := n.called[all[i-1].unit].At, &n.called[all[i].unit].At
		if before.First == at.First && before.Last == at.Last {
			at.Rank = before.Rank + 1
		}
	}
}

func lateness(x, y ranked) int {
	switch {
	case x.late == y.late:
		return 0
	case y.late:
		return -1
	}
	return 1
}

func (n *namer) compareRoots(x, y ranked) int {
	if x.late || x.root == y.root {
		return 0
	}
	a, b := n.called[x.root], n.called[y.root]
	return cmp.Or(
		cmp.Compare(n.Branches.Units[x.root].Kind, n.Branches.Units[y.root].Kind),
		a.Made.compare(b.Made), strings.Compare(a.Class, b.Class), strings.Compare(a.Name, b.Name), strings.Compare(a.Hook, b.Hook),
		cmp.Compare(x.root, y.root))
}

// roots gives for each unit the one around it that PHP compiles by itself: a method, a hook, a
// function that the file declares without a condition, or the file.
func (n *namer) roots() []uint32 {
	unconditional := map[ast.NodeID]struct{}{}
	var visit func(ast.Nodes[ast.Stmt])
	visit = func(all ast.Nodes[ast.Stmt]) {
		for _, st := range all.All() {
			switch st.Kind() {
			case ast.KindNamespace:
				visit(ast.Narrow[ast.Namespace](st).Stmts())
			case ast.KindBlock:
				visit(ast.Narrow[ast.Block](st).Stmts())
			case ast.KindFunctionDecl:
				unconditional[st.Node().ID()] = struct{}{}
			}
		}
	}
	visit(n.Tree.Program().Stmts())
	roots := make([]uint32, len(n.called))
	for i, unit := range n.Branches.Units {
		switch unit.Kind {
		case branches.UnitMethod, branches.UnitHook, branches.UnitFile:
			roots[i] = uint32(i)
			continue
		case branches.UnitFunction:
			if _, is := unconditional[unit.Node]; is {
				roots[i] = uint32(i)
				continue
			}
		case branches.UnitClosure, branches.UnitArrowFunction:
		}
		roots[i] = roots[unit.Parent]
	}
	return roots
}

// Shape is what a loop is in compiled code.
type Shape uint8

const (
	// ShapeForeach is of a foreach, ShapeBefore of a loop that is tested before it runs, and
	// ShapeAfter of one that is tested after it ran.
	ShapeForeach Shape = iota
	ShapeBefore
	ShapeAfter
)

func shapeOf(kind branches.Kind) Shape {
	switch kind {
	case branches.KindForeach:
		return ShapeForeach
	case branches.KindDoWhile:
		return ShapeAfter
	}
	return ShapeBefore
}

// Loop is a loop as an extension has it.
type Loop struct {
	// At is the place of the instruction that lets it run again in those of its unit.
	At, Line uint32
	Shape    Shape
}

// LocateLoops leads the loops that an extension lists for one unit back to the branches of the
// table, as Locate does with outcomes. It takes all loops of the unit. The line of one that is
// tested after it ran is that on which its body starts, so those are told apart by their order alone.
func (c Code) LocateLoops(dst []uint32, found branches.Table, unit uint32, seen []Loop) []uint32 {
	for _, s := range seen {
		beside := func(line uint32) bool { return line == s.Line || s.Shape == ShapeAfter }
		before, alike := 0, 0
		for _, other := range seen {
			if beside(other.Line) && other.Shape == s.Shape {
				alike++
				if other.At < s.At {
					before++
				}
			}
		}
		var known []uint32
		for _, j := range c.Jumps {
			if j.Unit == unit && beside(j.Line) && (j.Kind == JumpNext || j.Kind == JumpRepeat) && shapeOf(found.Branches[j.Branch].Kind) == s.Shape {
				known = append(known, j.Branch)
			}
		}
		at := None
		if len(known) == alike {
			at = known[before]
		} else if known = slices.Compact(known); len(known) == 1 {
			at = known[0]
		}
		dst = append(dst, at)
	}
	return dst
}
