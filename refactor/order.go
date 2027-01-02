package refactor

import (
	"context"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleReturnedVariable = "Return the value itself"
	titleSharedEnd        = "Move the same code behind the branches"
	titleSharedStart      = "Move the same code before the branches"
	titleHeldValue        = "Use the variable that has the value"
)

// returnedVariable returns a value without a variable that is assigned only for that.
func (w *work) returnedVariable(n ast.Node) {
	f, ok := functionOf(w.chain)
	if !ok || n.Kind() != ast.KindExprStmt || ast.ReturnsReference(f.node) {
		return
	}
	stmt := ast.Narrow[ast.ExprStmt](n).Stmt()
	a, ok := assignment(stmt)
	if !ok || a.Target().Kind() != ast.KindVariable {
		return
	}
	back, ok := ast.As[ast.Return](w.nextTo(stmt))
	if !ok || back.Value().IsNil() || !w.alike(back.Value(), a.Target()) || back.Value().Kind() != ast.KindVariable {
		return
	}
	value, read := a.Value(), back.Value().Node()
	at := ast.Span{Start: n.Span().Start, End: back.Span().End}
	if !w.bare(at, value.OuterSpan()) || w.beforeTag(at.Start) != at.Start || !w.onlyReads(f, w.text(a.Target().Span()), value, func(place ast.Node) bool { return place.ID() == read.ID() }) {
		return
	}
	w.offer(titleReturnedVariable, at, ast.Span{}, ast.TextEdit{Span: at, Text: token.TextReturn + phpedit.Space + w.text(value.OuterSpan()) + statementEnds})
}

// onlyReads tells whether the places that read what a variable gets from a value are all among
// some, and have it from nowhere else.
func (w *work) onlyReads(f function, name string, value ast.Expr, among func(ast.Node) bool) bool {
	places, unnamed := w.inside(f.node)
	if unnamed || name == nameThis {
		return false
	}
	for _, place := range places[name] {
		for _, r := range w.readsAt(place.ID()) {
			if r.Shared || r.Unnamed {
				return false
			}
			if slices.Contains(r.By, value.ID()) && (len(r.By) != 1 || !among(place)) {
				return false
			}
		}
	}
	return true
}

// branches gives the blocks of an if that has one for each way through it, with the conditions.
func (w *work) branches(i ast.If) (blocks []ast.Block, conds []ast.Node, ok bool) {
	conds = append(conds, i.Cond().Node())
	bodies := []ast.Stmt{i.Then()}
	for _, other := range i.ElseIfs().All() {
		conds, bodies = append(conds, other.Cond().Node()), append(bodies, other.Body())
	}
	for _, body := range append(bodies, i.Else()) {
		if body.IsNil() {
			return nil, nil, false
		}
		b, is := ast.As[ast.Block](body)
		if !is || !w.braced(b) || b.Stmts().Len() == 0 || w.declares(b) {
			return nil, nil, false
		}
		blocks = append(blocks, b)
	}
	return blocks, conds, true
}

// shared counts the statements that all blocks have the same of, from their start or their end.
func (w *work) shared(blocks []ast.Block, at func(b ast.Block, i int) ast.Stmt) int {
	most := blocks[0].Stmts().Len()
	for _, b := range blocks[1:] {
		most = min(most, b.Stmts().Len())
	}
	for i := range most {
		first := at(blocks[0], i)
		if first.Kind() == ast.KindStaticVar || slices.ContainsFunc(blocks[1:], func(b ast.Block) bool { return w.text(at(b, i).Span()) != w.text(first.Span()) }) {
			return i
		}
	}
	return most
}

// sharedCode moves the statements out of an if that each branch ends or starts with.
func (w *work) sharedCode(n ast.Node) {
	i := ast.Narrow[ast.If](n)
	blocks, conds, ok := w.branches(i)
	if !ok {
		return
	}
	if list, _ := w.among(i.Stmt()); list.Len() == 0 {
		return
	}
	if count := w.shared(blocks, func(b ast.Block, i int) ast.Stmt { return b.Stmts().At(b.Stmts().Len() - 1 - i) }); count > 0 {
		w.sharedEnd(i, blocks, count)
		return
	}
	w.sharedStart(i, blocks, conds, w.shared(blocks, func(b ast.Block, i int) ast.Stmt { return b.Stmts().At(i) }))
}

func (w *work) sharedEnd(i ast.If, blocks []ast.Block, count int) {
	var edits ast.TextEdits
	last, gap := len(blocks)-1, token.TextNewline
	rest := func(b ast.Block) int { return b.Stmts().Len() - count }
	for at, b := range blocks {
		list := b.Stmts()
		from := b.Span().Start + 1
		if rest(b) > 0 {
			from = list.At(rest(b) - 1).Span().End
		} else if at != 0 && at != last || last > 1 && at == 0 {
			return
		}
		moved := ast.Span{Start: from, End: list.At(list.Len() - 1).Span().End}
		if !w.bare(ast.Span{Start: from, End: b.Span().End}, ast.Span{Start: list.At(rest(b)).Span().Start, End: moved.End}) {
			return
		}
		if rest(b) > 0 {
			edits = append(edits, phpedit.Removal(moved))
			if strings.Count(w.text(ast.Span{Start: from, End: list.At(rest(b)).Span().Start}), token.TextNewline) > 1 {
				gap = token.TextNewline + token.TextNewline
			}
		}
	}
	list := blocks[0].Stmts()
	code, ok := w.moved(ast.Span{Start: list.At(rest(blocks[0])).Span().Start, End: list.At(list.Len() - 1).Span().End}, i.Span().Start)
	if !ok {
		return
	}
	text := gap + phpedit.Indentation(w.seen.Src, i.Span().Start) + code
	end := ast.Span{Start: i.Span().End, End: i.Span().End}
	switch first, other := rest(blocks[0]) == 0, rest(blocks[last]) == 0; {
	case first && other:
		if !w.doing(i.Cond().Node()).Nothing() {
			return
		}
		w.offer(titleSharedEnd, i.Span(), ast.Span{}, ast.TextEdit{Span: i.Span(), Text: code})
		return
	case first:
		between := ast.Span{Start: blocks[0].Span().Start, End: blocks[last].Span().Start}
		if !w.blank(ast.Span{Start: blocks[0].Span().End, End: between.End}) {
			return
		}
		edits = append(edits, ast.TextEdit{Span: i.Cond().OuterSpan(), Text: w.unless(i.Cond())}, phpedit.Removal(between))
	case other:
		end.Start = blocks[last-1].Span().End
		if !w.blank(ast.Span{Start: end.Start, End: blocks[last].Span().Start}) {
			return
		}
	}
	w.offer(titleSharedEnd, i.Span(), ast.Span{}, append(edits, ast.TextEdit{Span: end, Text: text})...)
}

func (w *work) sharedStart(i ast.If, blocks []ast.Block, conds []ast.Node, count int) {
	if count == 0 {
		return
	}
	var edits ast.TextEdits
	for _, b := range blocks {
		if b.Stmts().Len() == count {
			return
		}
		moved := ast.Span{Start: b.Stmts().At(0).Span().Start, End: b.Stmts().At(count - 1).Span().End}
		gone := ast.Span{Start: moved.Start, End: b.Stmts().At(count).Span().Start}
		if !w.bare(ast.Span{Start: b.Span().Start, End: gone.End}, moved) {
			return
		}
		edits = append(edits, phpedit.Removal(gone))
	}
	list := blocks[0].Stmts()
	var code []ast.Node
	for at := range count {
		code = append(code, list.At(at).Node())
	}
	text, ok := w.moved(ast.Span{Start: list.At(0).Span().Start, End: list.At(count - 1).Span().End}, i.Span().Start)
	if !ok || !w.doing(conds...).Swaps(w.doing(code...)) {
		return
	}
	before := phpedit.Insertion(i.Span().Start, text+token.TextNewline+phpedit.Indentation(w.seen.Src, i.Span().Start))
	w.offer(titleSharedStart, i.Span(), ast.Span{}, append(edits, before)...)
}

// moved writes whole statements with the indentation of another place, or is false where the white
// space in them counts.
func (w *work) moved(span ast.Span, place uint32) (string, bool) {
	is := phpedit.Indentation(w.seen.Src, place)
	was := phpedit.Indentation(w.seen.Src, span.Start)
	text := phpedit.Dedented(w.seen.Src, w.seen.Tree.Version, span, was, is)
	return text, was == is || text != w.text(span) || !strings.Contains(text, token.TextNewline)
}

// steady tells whether an expression does nothing and gives the same each time as long as what it
// goes by does not change: it makes no object.
func (w *work) steady(e ast.Expr) (session.Doing, bool) {
	makes := false
	ast.Walk(e, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindNew, ast.KindClone, ast.KindClosure, ast.KindArrowFunction, ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
			of, ok := ast.As[ast.Expr](n)
			makes = makes || !ok || !w.isOnly(of, scalars...)
		}
		return !makes
	})
	if makes {
		return session.Doing{}, false
	}
	if nothing, _ := w.asked().Nothing(context.Background(), e.Node()); !nothing {
		return session.Doing{}, false
	}
	return w.doing(e.Node()), true
}

var scalars = []types.Kind{types.KindNull, types.KindBool, types.KindTrue, types.KindFalse, types.KindInt, types.KindIntLit, types.KindFloat, types.KindFloatLit, types.KindString, types.KindStringLit}

// heldValue has a variable in place of an expression that it got its value from, as long as
// nothing changes either of them.
func (w *work) heldValue(n ast.Node) {
	f, inFunction := functionOf(w.chain)
	if !inFunction {
		return
	}
	stmt := ast.Narrow[ast.ExprStmt](n).Stmt()
	a, ok := assignment(stmt)
	if !ok || a.Target().Kind() != ast.KindVariable || !w.calls(a.Value()) {
		return
	}
	name := w.text(a.Target().Span())
	places, unnamed := w.inside(f.node)
	list, at := w.among(stmt)
	if at < 0 || unnamed || slices.ContainsFunc(places[name], func(p ast.Node) bool {
		return slices.ContainsFunc(w.readsAt(p.ID()), func(r analyzer.VariableRead) bool { return r.Shared })
	}) {
		return
	}
	if len(w.same(ast.Span{Start: n.Span().End, End: list.At(list.Len() - 1).Span().End}, a.Value())) == 0 {
		return
	}
	value, same := w.steady(a.Value())
	var again []ast.Node
	for at++; same && at < list.Len(); at++ {
		s := list.At(at)
		if !value.Swaps(w.doing(s.Node())) || slices.ContainsFunc(places[name], func(p ast.Node) bool { return s.Span().Covers(p.Span()) && w.writesTo(p) }) {
			break
		}
		again = append(again, w.same(s.Span(), a.Value())...)
	}
	if len(again) == 0 {
		return
	}
	var edits ast.TextEdits
	for _, e := range again {
		edits = append(edits, ast.TextEdit{Span: e.Span(), Text: name})
	}
	w.offer(titleHeldValue, ast.Span{Start: n.Span().Start, End: again[len(again)-1].Span().End}, ast.Span{}, edits...)
}

// calls tells whether an expression calls something.
func (w *work) calls(e ast.Expr) (found bool) {
	ast.Walk(e, func(n ast.Node) bool {
		found = found || n.Kind() == ast.KindCall || n.Kind() == ast.KindMethodCall || n.Kind() == ast.KindStaticCall
		return !found
	})
	return found
}

// same gives the expressions in a place that have the same text as another one, and that are not in
// a function of their own.
func (w *work) same(within ast.Span, e ast.Expr) (found []ast.Node) {
	text := w.text(e.Span())
	if !strings.Contains(w.text(within), text) {
		return nil
	}
	ast.Walk(w.chain[len(w.chain)-2], func(n ast.Node) bool {
		switch {
		case n.Kind() == ast.KindClosure, n.Kind() == ast.KindArrowFunction, n.Span().End <= within.Start, n.Span().Start >= within.End:
			return false
		case n.Kind() == e.Kind() && within.Covers(n.Span()) && w.text(n.Span()) == text:
			found = append(found, n)
			return false
		}
		return true
	})
	return found
}
