package refactor

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleCoalesce       = "Write ??"
	titleCoalesceAssign = "Write ??="
	titleShortTernary   = "Write ?:"
	titleNullsafe       = "Write ?->"

	coalesces       = " ?? "
	coalesceAssigns = " ??= "
	orElse          = " ?: "
)

// nullCoalescing has ?? and ??= in place of a check whether something is there.
func (w *work) nullCoalescing(n ast.Node) {
	switch n.Kind() {
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](n)
		of, set, ok := w.asksNull(t.Cond())
		if !ok || t.Then().IsNil() {
			return
		}
		value, other := t.Then(), t.Else()
		if !set {
			value, other = other, value
		}
		if !w.alike(of, value) || !w.bare(n.Span(), t.Cond().OuterSpan(), t.Then().OuterSpan(), t.Else().OuterSpan()) || !w.blank(t.Cond().OuterSpan()) {
			return
		}
		if edit, ok := w.replace(t.Expr(), ast.Expr{}, code{w.text(value.Span()) + coalesces + w.outerOf(other).in(bindsCoalesce), bindsCoalesce}); ok {
			w.offer(titleCoalesce, n.Span(), ast.Span{}, edit)
		}
	case ast.KindIf:
		i := ast.Narrow[ast.If](n)
		of, set, ok := w.asksNull(i.Cond())
		if !ok || set || !i.Else().IsNil() || i.ElseIfs().Len() > 0 {
			return
		}
		a, ok := assignment(only(i.Then()))
		if !ok || !w.alike(of, a.Target()) || !w.assignable(of) || !w.bare(n.Span(), a.Target().Span(), a.Value().OuterSpan()) {
			return
		}
		if edits, ok := w.unwrapped(n, only(i.Then())); ok {
			w.offer(titleCoalesceAssign, n.Span(), ast.Span{}, append(edits, ast.TextEdit{Span: ast.Span{Start: a.Target().Span().End, End: a.Value().OuterSpan().Start}, Text: coalesceAssigns})...)
		}
	case ast.KindAssign:
		a := ast.Narrow[ast.Assign](n)
		c, ok := ast.As[ast.Binary](a.Value())
		if !ok || a.Op() != token.Equals || a.ByRef() || c.Op() != token.Coalesce || !w.alike(a.Target(), c.Left()) || !w.settledPlace(c.Left()) || !w.assignable(c.Left()) {
			return
		}
		between := ast.Span{Start: a.Target().OuterSpan().End, End: c.Right().OuterSpan().Start}
		if w.blank(between) && !c.Parenthesized() {
			w.offer(titleCoalesceAssign, n.Span(), ast.Span{}, ast.TextEdit{Span: between, Text: coalesceAssigns})
		}
	}
}

// unwrapped leaves of a statement only one that is in it.
func (w *work) unwrapped(outer ast.Node, inner ast.Stmt) (ast.TextEdits, bool) {
	shifted, ok := w.shifted(inner.Span(), inner.Span().Start, outer.Span().Start)
	return append(ast.TextEdits{
		phpedit.Removal(ast.Span{Start: outer.Span().Start, End: inner.Span().Start}), phpedit.Removal(ast.Span{Start: inner.Span().End, End: outer.Span().End}),
	}, shifted...), ok
}

func (w *work) alike(x, y ast.Expr) bool { return w.text(x.Span()) == w.text(y.Span()) }

// asksNull reads a condition that asks whether something is null, or there at all, and that it
// makes no difference to ask for once. Set tells that it holds when it is not null.
func (w *work) asksNull(cond ast.Expr) (of ast.Expr, set, ok bool) {
	if not, is := ast.As[ast.Unary](cond); is && not.Op() == token.Bang {
		of, set, ok = w.asksNull(not.Operand())
		return of, !set, ok
	}
	if isset, is := ast.As[ast.Isset](cond); is {
		if isset.Vars().Len() != 1 || !w.settledPlace(isset.Vars().At(0)) {
			return of, false, false
		}
		return isset.Vars().At(0), true, true
	}
	c, is := ast.As[ast.Binary](cond)
	if !is || c.Op() != token.IsIdentical && c.Op() != token.IsNotIdentical {
		return of, false, false
	}
	of, other := c.Left(), c.Right()
	if w.isWord(of, token.TextNull) {
		of, other = other, of
	}
	return of, c.Op() == token.IsNotIdentical, w.isWord(other, token.TextNull) && w.sureAt(of)
}

// sureAt tells of a variable that is set where it stands.
func (w *work) sureAt(e ast.Expr) bool {
	if e.Kind() != ast.KindVariable {
		return false
	}
	name := ast.VariableName(w.seen.Src, ast.Narrow[ast.Variable](e))
	return name == token.TextThis || slices.ContainsFunc(w.seen.VariablesAt(e.Span().Start), func(v analyzer.Variable) bool { return v.Name == name && !v.Possibly })
}

// settledPlace tells of a variable, or an item or a property in one, that no code runs for when it
// is asked for or read.
func (w *work) settledPlace(e ast.Expr) bool {
	for _, use := range w.seen.Uses(e.ID()) {
		if !use.Known() || use.Kind != analyzer.UseRead && use.Kind != analyzer.UseTest {
			return false
		}
	}
	switch e.Kind() {
	case ast.KindVariable:
		return true
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](e)
		return !d.Dim().IsNil() && inert(d.Dim(), false) && w.isOnly(d.Dim(), keys...) && !w.holdsObject(d.Array()) && w.settledPlace(d.Array())
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](e)
		return !p.Nullsafe() && p.Name().Kind() == ast.KindIdentifierExpr && len(w.seen.Uses(e.ID())) > 0 && w.settledPlace(p.Object())
	}
	return false
}

// keys are what an array takes as a key without a word.
var keys = []types.Kind{types.KindInt, types.KindIntLit, types.KindString, types.KindStringLit}

// holdsObject tells whether what an item is taken of may be an object, which has code for that.
func (w *work) holdsObject(e ast.Expr) bool {
	t, ok := w.enforced(e)
	if !ok {
		return true
	}
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindArray, types.KindList, types.KindShape, types.KindNull, types.KindString, types.KindStringLit, types.KindInt, types.KindIntLit, types.KindBool, types.KindTrue, types.KindFalse:
		default:
			return true
		}
	}
	return false
}

// assignable tells whether it makes no difference to leave a place as it is instead of writing
// into it what it has. A readonly property refuses the second.
func (w *work) assignable(e ast.Expr) bool {
	for _, use := range w.seen.Uses(e.ID()) {
		of, ok := use.Declared(w.in)
		if !ok || of.Member.Flags()&symbols.Readonly != 0 {
			return false
		}
	}
	return e.Kind() != ast.KindArrayDimFetch || w.assignable(ast.Narrow[ast.ArrayDimFetch](e).Array())
}

// shortTernary leaves out the middle of a ternary that is its condition.
func (w *work) shortTernary(n ast.Node) {
	t := ast.Narrow[ast.Ternary](n)
	if t.Then().IsNil() || !w.alike(t.Cond(), t.Then()) || !w.sureAt(t.Cond()) && !w.typedProperty(t.Cond()) {
		return
	}
	between := ast.Span{Start: t.Cond().OuterSpan().End, End: t.Else().OuterSpan().Start}
	if w.bare(between, t.Then().OuterSpan()) {
		w.offer(titleShortTernary, n.Span(), ast.Span{}, ast.TextEdit{Span: between, Text: orElse})
	}
}

// typedProperty tells of one with a type, which a second time gives what it gave the first time:
// where it is not set PHP throws at once.
func (w *work) typedProperty(e ast.Expr) bool {
	p, ok := ast.As[ast.PropertyFetch](e)
	if !ok || p.Object().Kind() != ast.KindVariable || !w.sureAt(p.Object()) || !w.settledPlace(e) {
		return false
	}
	for _, use := range w.seen.Uses(e.ID()) {
		if of, ok := use.Declared(w.in); !ok || of.Member.Native().IsNil() {
			return false
		}
	}
	return true
}

// nullsafe has ?-> in place of a check of what comes before it.
func (w *work) nullsafe(n ast.Node) {
	if w.seen.Tree.Version < token.PHP80 {
		return
	}
	if f, ok := functionOf(w.chain); ok && ast.ReturnsReference(f.node) {
		return
	}
	if t, ok := ast.As[ast.Ternary](n); ok {
		of, set, ok := w.asksNull(t.Cond())
		if !ok || t.Then().IsNil() {
			return
		}
		value, other := t.Then(), t.Else()
		if !set {
			value, other = other, value
		}
		access, ok := w.accessOf(of, value)
		if !ok || !w.isWord(other, token.TextNull) || !w.bare(n.Span(), t.Cond().OuterSpan(), t.Then().OuterSpan(), t.Else().OuterSpan()) {
			return
		}
		if edit, ok := w.replace(t.Expr(), value, code{w.safely(access, value.Span()), bindsAlone}); ok {
			w.offer(titleNullsafe, n.Span(), ast.Span{}, edit)
		}
		return
	}
	i := ast.Narrow[ast.If](n)
	of, set, ok := w.asksNull(i.Cond())
	if !ok || !set || !i.Else().IsNil() || i.ElseIfs().Len() > 0 {
		return
	}
	stmt, ok := ast.As[ast.ExprStmt](only(i.Then()))
	if !ok || stmt.Expr().Kind() != ast.KindMethodCall {
		return
	}
	if access, ok := w.accessOf(of, stmt.Expr()); ok && w.bare(n.Span(), stmt.Expr().Span()) {
		if edits, ok := w.unwrapped(n, stmt.Stmt()); ok {
			w.offer(titleNullsafe, n.Span(), ast.Span{}, append(edits, ast.TextEdit{Span: access, Text: w.safely(access, access)})...)
		}
	}
}

// accessOf gives where an expression first goes from a variable that is set to a member of it, when
// all the rest is done with what that gives and the variable is in no other place of it.
func (w *work) accessOf(of, e ast.Expr) (arrow ast.Span, ok bool) {
	if !w.sureAt(of) || len(w.variables(e.Node())[w.text(of.Span())]) != 1 {
		return arrow, false
	}
	for !e.Parenthesized() {
		var object ast.Expr
		switch e.Kind() {
		case ast.KindMethodCall:
			c := ast.Narrow[ast.MethodCall](e)
			object, arrow = c.Object(), ast.Span{Start: c.Object().OuterSpan().End, End: c.Name().Span().Start}
		case ast.KindPropertyFetch:
			p := ast.Narrow[ast.PropertyFetch](e)
			object, arrow = p.Object(), ast.Span{Start: p.Object().OuterSpan().End, End: p.Name().Span().Start}
		case ast.KindArrayDimFetch:
			e = ast.Narrow[ast.ArrayDimFetch](e).Array()
			continue
		default:
			return arrow, false
		}
		if object.Kind() == ast.KindVariable {
			return arrow, w.alike(of, object) && strings.Contains(w.text(arrow), token.TextObjectOperator) && !strings.Contains(w.text(arrow), token.TextNullsafeObjectOperator)
		}
		e = object
	}
	return arrow, false
}

func (w *work) safely(access, at ast.Span) string {
	return w.text(ast.Span{Start: at.Start, End: access.Start}) + strings.Replace(w.text(access), token.TextObjectOperator, token.TextNullsafeObjectOperator, 1) + w.text(ast.Span{Start: access.End, End: at.End})
}
