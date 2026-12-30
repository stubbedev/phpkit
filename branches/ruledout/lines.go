package ruledout

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/types"
)

// Lines are lines of a file, counted from 1, that no run gets to.
type Lines struct {
	First, Last uint32
	// By is the statement that is not reached, or the one that never ends for the last line of a
	// function.
	By      ast.NodeID
	Grounds Grounds
}

// FindLines lists the lines of the units of a file that cannot run, in order: those of statements
// that control never gets to, and the last one of a function whose code never comes to its end, as
// when it is over with a call that never returns. A line that such code shares with other code is
// not among them, nor are those of a trait, of which others than the analysed classes may use the
// code.
func FindLines(found branches.Table, tree *ast.File, src string, result analyzer.Result) []Lines {
	f := finder{table: found, tree: tree, result: result}
	r := reacher{finder: &f, at: ast.NewLines(src)}
	for i, unit := range found.Units {
		if f.inTrait(i) {
			continue
		}
		var body ast.Node
		n := tree.Node(unit.Node)
		switch unit.Kind {
		case branches.UnitFile:
			r.statements(tree.Program().Stmts(), 0)
			continue
		case branches.UnitFunction:
			body = ast.Narrow[ast.FunctionDecl](n).Body().Node()
		case branches.UnitMethod:
			body = ast.Narrow[ast.Method](n).Body().Node()
		case branches.UnitClosure:
			body = ast.Narrow[ast.Closure](n).Body().Node()
		case branches.UnitHook:
			body = ast.Narrow[ast.PropertyHook](n).Body()
		case branches.UnitArrowFunction:
			continue
		}
		if block, is := ast.As[ast.Block](body); is {
			r.body(block, unit.Span)
		}
	}
	slices.SortFunc(r.found, func(x, y Lines) int { return cmp.Or(cmp.Compare(x.First, y.First), cmp.Compare(x.Last, y.Last)) })
	return r.found
}

type reacher struct {
	*finder
	at    ast.Lines
	found []Lines
}

func (r *reacher) line(offset uint32) uint32 {
	line, _ := r.at.Position(offset)
	return uint32(line) + 1
}

func (r *reacher) body(block ast.Block, unit ast.Span) {
	r.statements(block.Stmts(), r.line(block.Span().Start))
	by, natively, never := r.never(block.Stmt())
	last := r.line(unit.End - 1)
	if never && r.line(r.tree.Node(by).Span().End-1) < last {
		r.found = append(r.found, Lines{First: last, Last: last, By: by, Grounds: r.grounds(natively)})
	}
}

// statements looks at those of one block, which starts behind other code on a line.
func (r *reacher) statements(all ast.Nodes[ast.Stmt], after uint32) {
	for _, st := range all.All() {
		span := st.Span()
		first, last := r.line(span.Start), r.line(span.End-1)
		if declares(st.Kind()) {
			after = last
			if st.Kind() == ast.KindNamespace {
				r.statements(ast.Narrow[ast.Namespace](st).Stmts(), first)
			}
			continue
		}
		if reach := r.result.Reach(st.Node().ID()); reach != analyzer.Reached && branches.Runs(st) {
			if first = max(first, after+1); first <= last {
				r.found = append(r.found, Lines{First: first, Last: last, By: st.Node().ID(), Grounds: r.grounds(reach == analyzer.Unreached)})
			}
			continue
		}
		after = last
		r.inside(st.Node())
	}
}

// inside looks for the blocks in a statement that is reached.
func (r *reacher) inside(st ast.Node) {
	ast.WalkOwnCode(st, func(n ast.Node) bool {
		if n.ID() == st.ID() && n.Kind() != ast.KindBlock && n.Kind() != ast.KindCase {
			return true
		}
		switch n.Kind() {
		case ast.KindBlock:
			r.statements(ast.Narrow[ast.Block](n).Stmts(), r.line(n.Span().Start))
			return false
		case ast.KindCase:
			r.statements(ast.Narrow[ast.Case](n).Stmts(), r.line(n.Span().Start))
			return false
		}
		return true
	})
}

// never tells whether a statement is not over in any run, since it calls what never returns or is
// not reached itself, and gives the last such statement.
func (r *reacher) never(st ast.Stmt) (by ast.NodeID, natively, is bool) {
	if reach := r.result.Reach(st.Node().ID()); reach != analyzer.Reached && st.Kind() != ast.KindBlock {
		return st.Node().ID(), reach == analyzer.Unreached, true
	}
	switch st.Kind() {
	case ast.KindExprStmt:
		e := ast.Narrow[ast.ExprStmt](st).Expr().ID()
		if r.result.TypeOf(e).Kind() != types.KindNever {
			return 0, false, false
		}
		return st.Node().ID(), r.result.NativeTypeOf(e).Kind() == types.KindNever, true
	case ast.KindBlock:
		all := ast.Narrow[ast.Block](st).Stmts()
		if all.Len() == 0 {
			return 0, false, false
		}
		return r.never(all.At(all.Len() - 1))
	case ast.KindIf:
		return r.neverEither(ast.Narrow[ast.If](st))
	}
	return 0, false, false
}

func (r *reacher) neverEither(n ast.If) (by ast.NodeID, natively, is bool) {
	if n.Else().IsNil() {
		return 0, false, false
	}
	by, natively, is = r.leaves(n.Then())
	for _, one := range n.ElseIfs().All() {
		_, also, too := r.leaves(one.Body())
		natively, is = natively && also, is && too
	}
	_, also, too := r.leaves(n.Else())
	return by, natively && also, is && too
}

// leaves is never for a branch, which may leave the function as well.
func (r *reacher) leaves(st ast.Stmt) (by ast.NodeID, natively, is bool) {
	if block, ok := ast.As[ast.Block](st); ok && block.Stmts().Len() > 0 {
		return r.leaves(block.Stmts().At(block.Stmts().Len() - 1))
	}
	if st.Kind() == ast.KindReturn {
		return st.Node().ID(), true, true
	}
	return r.never(st)
}
