package fixes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleUnreached  = "Remove the code that is not reached"
	titleStatement  = "Remove the statement"
	titleAssignment = "Remove the assignment to %s"
	titleCase       = "Remove the case"
	titleLabel      = "Remove the label of the case"
	nameFilter      = "array_filter"
)

// listed gives a statement with the list that it is in.
func (f *fixer) listed(takes func(ast.Stmt) bool) (list ast.Node, at int, ok bool) {
	ast.Covering(f.seen.Tree, f.issue.Span, func(n ast.Node) bool {
		for i, stmt := range phpedit.Statements(n).All() {
			if stmt.Span().Covers(f.issue.Span) && takes(stmt) {
				list, at, ok = n, i, true
			}
		}
		return true
	})
	return list, at, ok
}

func (f *fixer) unreachable() {
	list, at, ok := f.listed(func(s ast.Stmt) bool { return s.Span() == f.issue.Span })
	if !ok || at == 0 {
		return
	}
	stmts := phpedit.Statements(list)
	end := at
	for end < stmts.Len() && !f.leaves(stmts.At(end).Node()) {
		end++
	}
	if end == at {
		return
	}
	for i := end; i < stmts.Len() && stmts.At(i).Kind() != ast.KindLabel; i++ {
		if !declares(stmts.At(i).Node()) {
			return
		}
	}
	if gone := (ast.Span{Start: f.issue.Span.Start, End: stmts.At(end - 1).Span().End}); f.removable(list, gone) {
		f.choose(stops(stmts.At(at-1)), titleUnreached, phpedit.Removal(phpedit.Statement(f.seen.Src, gone)))
	}
}

// stops tells whether it is plain to see that control does not get behind a statement.
func stops(s ast.Stmt) bool {
	switch s.Kind() {
	case ast.KindBreak, ast.KindContinue, ast.KindGoto:
		return true
	}
	return phpedit.Ends(s.Node())
}

func (f *fixer) unused() {
	list, at, ok := f.listed(func(s ast.Stmt) bool {
		e, is := ast.As[ast.ExprStmt](s)
		return is && e.Expr().Span() == f.issue.Span
	})
	if !ok {
		return
	}
	stmt := phpedit.Statements(list).At(at)
	e := ast.Narrow[ast.ExprStmt](stmt.Node()).Expr()
	inert := f.inert(e)
	if !inert && f.issue.Code != analyzer.UnusedPureResult || !f.removable(list, stmt.Span()) {
		return
	}
	f.choose(inert && !compares(e), titleStatement, phpedit.Removal(phpedit.Statement(f.seen.Src, stmt.Span())))
}

// compares tells of an expression that may have been meant to be an assignment.
func compares(e ast.Expr) bool {
	b, ok := ast.As[ast.Binary](e)
	return ok && (b.Op() == token.IsEqual || b.Op() == token.IsIdentical)
}

// assignment leaves out an assignment that nobody reads, and keeps its value where that does something.
func (f *fixer) assignment() {
	assign, ok := around(f, f.issue.Span, func(a ast.Assign) bool {
		return a.Target().Span() == f.issue.Span && a.Target().Kind() == ast.KindVariable && a.Op() == token.Equals && !a.ByRef()
	})
	if !ok || !f.stillSet(assign) {
		return
	}
	value := assign.Value()
	if f.commented(ast.Span{Start: assign.Span().Start, End: value.OuterSpan().Start}) {
		return
	}
	title := fmt.Sprintf(titleAssignment, f.text(f.issue.Span))
	sure := !held(f.seen.NativeTypeOf(value.ID())) && !f.only(value, isNull)
	if f.issue.Code == analyzer.RedundantAssignment {
		sure = sure && f.seen.Enforced(value.ID())
	}
	edits := f.unwrapped(assign.Span(), value.OuterSpan())
	chain := f.to(assign.Node())
	switch parent := chain[len(chain)-2]; parent.Kind() {
	case ast.KindExprStmt:
		list, at := chain[len(chain)-3], parent.Span()
		switch inert := f.inert(value); {
		case inert || !f.runs(value):
			if f.removable(list, at) {
				f.choose(inert && sure, title, phpedit.Removal(phpedit.Statement(f.seen.Src, at)))
			}
		case !f.needed(value) && f.removable(list, ast.Span{Start: at.Start, End: value.Span().Start}):
			f.choose(sure, title, edits...)
		}
	case ast.KindAssign:
		if outer := ast.Narrow[ast.Assign](parent); outer.Value().ID() == assign.ID() && !outer.ByRef() {
			f.choose(sure, title, edits...)
		}
	case ast.KindReturn, ast.KindIf, ast.KindElseIf, ast.KindWhile:
		f.choose(false, title, edits...)
	}
}

func isNull(t types.Type) bool { return t.Kind() == types.KindNull }

// unnamed are the functions that read or write variables without naming them, or the values that
// parameters have by then.
var unnamed = [...]string{token.TextCompact, token.TextExtract, token.TextFuncGetArg, token.TextFuncGetArgs, token.TextGetDefinedVars}

// stillSet tells whether a variable that code names elsewhere, even where the analyzer does not see
// it run, is set there without an assignment.
func (f *fixer) stillSet(assign ast.Assign) bool {
	var code ast.Node
	ast.Covering(f.seen.Tree, f.issue.Span, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindProgram, ast.KindFunctionDecl, ast.KindMethod, ast.KindClosure, ast.KindPropertyHook:
			code = n
		}
		return true
	})
	name := f.text(f.issue.Span)
	before, read, hidden := false, false, false
	targets := map[ast.NodeID]bool{assign.Target().ID(): true}
	ast.Walk(code, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindVariableVariable, ast.KindInclude, ast.KindEval:
			hidden = true
		case ast.KindCall:
			called := token.ToLowerASCII(strings.TrimPrefix(ast.FunctionName(f.seen.Src, ast.Narrow[ast.Call](n)), token.TextNamespaceSeparator))
			hidden = hidden || slices.Contains(unnamed[:], called)
		case ast.KindParam:
			before = before || f.text(ast.Narrow[ast.Param](n).Var().Span()) == name
			return false
		case ast.KindAssign:
			if a := ast.Narrow[ast.Assign](n); a.Op() == token.Equals && !a.ByRef() && f.text(a.Target().Span()) == name {
				targets[a.Target().ID()] = true
				before = before || a.Span().End < assign.Span().Start
			}
		case ast.KindVariable:
			read = read || !targets[n.ID()] && f.text(n.Span()) == name
		}
		return !hidden
	})
	return !hidden && (before || !read)
}

func (f *fixer) switchCase() {
	in, ok := around(f, f.issue.Span, func(s ast.Switch) bool {
		for _, c := range s.Cases().All() {
			if c.Span() == f.issue.Span {
				return true
			}
		}
		return false
	})
	if !ok || in.Cases().Len() == 1 {
		return
	}
	cases := in.Cases()
	at := 0
	for cases.At(at).Span() != f.issue.Span {
		at++
	}
	gone := cases.At(at)
	if gone.Cond().IsNil() || !f.inert(gone.Cond()) {
		return
	}
	if at > 0 && !ends(cases.At(at-1)) || gone.Stmts().Len() == 0 {
		f.caseLabel(gone, f.repeated(cases, at))
		return
	}
	if f.leaves(gone.Node()) || f.commented(gone.Span()) || strings.Contains(f.text(gone.Span()), token.TextCloseTag) {
		return
	}
	f.choose(false, titleCase, phpedit.Removal(phpedit.Statement(f.seen.Src, gone.Span())))
}

func ends(c ast.Case) bool { return c.Stmts().Len() > 0 && stops(c.Stmts().At(c.Stmts().Len()-1)) }

// repeated tells whether a case stands for the same code as an equal one before it.
func (f *fixer) repeated(cases ast.Nodes[ast.Case], at int) bool {
	for i := at - 1; i >= 0 && cases.At(i).Stmts().Len() == 0; i-- {
		if c := cases.At(i).Cond(); !c.IsNil() && f.text(c.Span()) == f.text(cases.At(at).Cond().Span()) {
			return true
		}
	}
	return false
}

// caseLabel leaves out only what a case is for, where the code after it is reached from others.
func (f *fixer) caseLabel(c ast.Case, sure bool) {
	from := c.Cond().OuterSpan().End
	at := ast.Span{Start: c.Span().Start, End: from + uint32(strings.IndexAny(f.seen.Src[from:], caseEnds)) + 1}
	if at.End <= from || f.commented(at) {
		return
	}
	f.choose(sure, titleLabel, phpedit.Removal(phpedit.Lines(f.seen.Src, at)))
}

const caseEnds = ":;"

// sameResult leaves of a call that gives back what it is given only that.
func (f *fixer) sameResult() {
	call, ok := around(f, f.issue.Span, func(c ast.Call) bool { return c.Span() == f.issue.Span })
	if !ok || call.Args().Args().Len() != 1 {
		return
	}
	given := call.Args().Args().At(0)
	value := given.Value()
	if !phpedit.Alone(value) || !given.Name().IsNil() {
		return
	}
	inner := value.OuterSpan()
	if f.commented(ast.Span{Start: call.Span().Start, End: inner.Start}) || f.commented(ast.Span{Start: inner.End, End: call.Span().End}) {
		return
	}
	name := f.text(call.Callee().Span())
	if strings.EqualFold(strings.TrimPrefix(name, token.TextNamespaceSeparator), nameFilter) && !keepsAll(f.seen.TypeOf(value.ID())) {
		return
	}
	f.choose(keepsAll(f.seen.NativeTypeOf(value.ID())), fmt.Sprintf(titleRemove, name), f.unwrapped(call.Span(), inner)...)
}

// keepsAll tells whether no item of an array is empty.
func keepsAll(t types.Type) bool {
	if t.IsNil() {
		return false
	}
	for atom := range t.Atoms() {
		switch {
		case types.IsEmptyShape(atom):
		case atom.Kind() != types.KindArray && atom.Kind() != types.KindList, types.Truthiness(atom.Value()) != types.AlwaysTruthy:
			return false
		}
	}
	return true
}
