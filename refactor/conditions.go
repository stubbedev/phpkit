package refactor

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/token"
)

const (
	titleConditionAsValue  = "Use the condition itself"
	titleNegatedComparison = "Write the comparison without a negation"
	titleBooleanComparison = "Leave out the comparison with a bool"
	titleNestedIf          = "Join the conditions"
	titleGuardClause       = "Leave early"
	titleElseAfterExit     = "Leave out the else"

	both = " && "
	// guarded is how many statements a body has at least for which it is worth to leave early.
	guarded = 4
)

// conditionAsValue has a condition in place of true where it holds and false where not.
func (w *work) conditionAsValue(n ast.Node) {
	if t, ok := ast.As[ast.Ternary](n); ok {
		yes, first := w.truth(t.Then())
		no, second := w.truth(t.Else())
		if !first || !second || yes == no || !w.bare(t.Span(), t.Cond().OuterSpan(), t.Then().OuterSpan(), t.Else().OuterSpan()) {
			return
		}
		c, by := w.conditionOr(t.Cond(), yes)
		if edit, ok := w.replace(t.Expr(), by, c); ok {
			w.offer(titleConditionAsValue, t.Span(), ast.Span{}, edit)
		}
		return
	}
	i := ast.Narrow[ast.If](n)
	if i.ElseIfs().Len() > 0 {
		return
	}
	target, yes, ok := w.valueOf(i.Then())
	other := i.Else()
	if ok && other.IsNil() && target == token.TextNone {
		other = w.nextTo(i.Stmt())
	}
	if !ok || other.IsNil() {
		return
	}
	same, no, ok := w.valueOf(other)
	at := ast.Span{Start: i.Span().Start, End: other.Span().End}
	if !ok || same != target || yes == no || !w.bare(at, i.Cond().OuterSpan()) {
		return
	}
	c, _ := w.conditionOr(i.Cond(), yes)
	before := token.TextReturn + phpedit.Space
	if target != token.TextNone {
		before = target + assigned
	}
	w.offer(titleConditionAsValue, at, ast.Span{}, ast.TextEdit{Span: at, Text: before + c.in(bindsTernary) + statementEnds})
}

// conditionOr writes a condition as a bool, or its opposite. By is the condition if it stays as it
// is.
func (w *work) conditionOr(cond ast.Expr, holds bool) (c code, by ast.Expr) {
	if !holds {
		return w.negated(cond), by
	}
	return w.asBool(cond), cond
}

// valueOf reads a statement that only returns true or false, or assigns it to a variable.
func (w *work) valueOf(s ast.Stmt) (target string, value, ok bool) {
	s = only(s)
	if s.IsNil() {
		return token.TextNone, false, false
	}
	if r, is := ast.As[ast.Return](s); is {
		value, ok = w.truth(r.Value())
		return token.TextNone, value, ok
	}
	if a, is := assignment(s); is && a.Target().Kind() == ast.KindVariable {
		value, ok = w.truth(a.Value())
		return w.text(a.Target().Span()), value, ok
	}
	return token.TextNone, false, false
}

// assignment gives that which a statement is, without a reference and an operator.
func assignment(s ast.Stmt) (a ast.Assign, ok bool) {
	e, ok := ast.As[ast.ExprStmt](s)
	if !ok {
		return a, false
	}
	a, ok = ast.As[ast.Assign](e.Expr())
	return a, ok && a.Op() == token.Equals && !a.ByRef()
}

// only gives the statement that a block consists of, or the one that is no block.
func only(s ast.Stmt) ast.Stmt {
	if b, ok := ast.As[ast.Block](s); ok {
		if b.Stmts().Len() != 1 {
			return ast.Stmt{}
		}
		return b.Stmts().At(0)
	}
	return s
}

// around gives the statements that the last one of the chain is among, and which one it is.
func (w *work) among(s ast.Stmt) (list ast.Nodes[ast.Stmt], at int) {
	list = phpedit.Statements(w.chain[len(w.chain)-2])
	return list, search(list, s)
}

func search(list ast.Nodes[ast.Stmt], s ast.Stmt) int {
	from, to := 0, list.Len()
	for from < to {
		middle := (from + to) / 2
		switch cmp.Compare(list.At(middle).Span().Start, s.Span().Start) {
		case -1:
			from = middle + 1
		case 0:
			return middle
		default:
			to = middle
		}
	}
	return -1
}

func (w *work) nextTo(s ast.Stmt) ast.Stmt {
	if list, at := w.among(s); at >= 0 && at+1 < list.Len() {
		return list.At(at + 1)
	}
	return ast.Stmt{}
}

func (w *work) negatedComparison(n ast.Node) {
	not := ast.Narrow[ast.Unary](n)
	if not.Op() != token.Bang {
		return
	}
	operand := not.Operand()
	if !w.bare(n.Span(), operand.Span()) {
		return
	}
	c, ok := w.turned(operand)
	by := ast.Expr{}
	if again, is := ast.As[ast.Unary](operand); is && again.Op() == token.Bang && w.bare(operand.Span(), again.Operand().OuterSpan()) {
		c, by, ok = w.asBool(again.Operand()), again.Operand(), true
	}
	if !ok {
		return
	}
	if edit, ok := w.replace(not.Expr(), by, c); ok {
		w.offer(titleNegatedComparison, n.Span(), ast.Span{}, edit)
	}
}

func (w *work) booleanComparison(n ast.Node) {
	c := ast.Narrow[ast.Binary](n)
	if opposite[c.Op()] == token.TextNone || w.chain[len(w.chain)-2].Kind() == ast.KindExprStmt {
		return
	}
	of, value, ok := c.Left(), false, false
	if value, ok = w.truth(c.Right()); !ok {
		of = c.Right()
		value, ok = w.truth(c.Left())
	}
	if !ok || !w.isBool(of) || !w.bare(n.Span(), of.OuterSpan()) {
		return
	}
	by := ast.Expr{}
	is := w.negated(of)
	if value == (c.Op() == token.IsEqual || c.Op() == token.IsIdentical) {
		by, is = of, w.codeOf(of)
	}
	if edit, ok := w.replace(c.Expr(), by, is); ok {
		w.offer(titleBooleanComparison, n.Span(), ast.Span{}, edit)
	}
}

// nestedIf joins an if with the only one that is in it.
func (w *work) nestedIf(n ast.Node) {
	outer := ast.Narrow[ast.If](n)
	body, ok := ast.As[ast.Block](outer.Then())
	if !ok || !outer.Else().IsNil() || outer.ElseIfs().Len() > 0 || body.Stmts().Len() != 1 || !w.braced(body) {
		return
	}
	inner, ok := ast.As[ast.If](body.Stmts().At(0))
	if !ok || !inner.Else().IsNil() || inner.ElseIfs().Len() > 0 {
		return
	}
	x, y := outer.Cond(), inner.Cond()
	if !w.oneLine(n.Span().Start, w.text(ast.Span{Start: n.Span().Start, End: x.OuterSpan().End})+both+w.text(y.OuterSpan())) {
		return
	}
	between := ast.Span{Start: x.OuterSpan().End, End: y.OuterSpan().Start}
	end := ast.Span{Start: inner.Span().End, End: body.Span().End}
	if !w.bare(between) || !w.bare(end) {
		return
	}
	shifted, ok := w.shifted(ast.Span{Start: y.OuterSpan().End, End: inner.Span().End}, inner.Span().Start, n.Span().Start)
	if !ok {
		return
	}
	edits := ast.TextEdits{{Span: between, Text: both}, phpedit.Removal(end)}
	for _, of := range []ast.Expr{x, y} {
		if w.outerOf(of).binds < bindsAnd {
			edits = append(edits, phpedit.Insertion(of.Span().Start, token.TextLeftParen), phpedit.Insertion(of.Span().End, token.TextRightParen))
		}
	}
	w.offer(titleNestedIf, n.Span(), ast.Span{}, append(edits, shifted...)...)
}

// braced tells whether a block has braces, and not a colon and a word.
func (w *work) braced(b ast.Block) bool {
	text := w.text(b.Span())
	return strings.HasPrefix(text, leftBrace) && strings.HasSuffix(text, rightBrace)
}

// shifted moves the lines of a place from the indentation of one place to that of another. It is
// false if they hold a text over several lines, whose white space counts.
func (w *work) shifted(at ast.Span, from, to uint32) (edits ast.TextEdits, ok bool) {
	was, is := phpedit.Indentation(w.seen.Src, from), phpedit.Indentation(w.seen.Src, to)
	for _, t := range w.tokensIn(at) {
		switch t.Kind {
		case token.ConstantString, token.EncapsedAndWhitespace, token.StartHeredoc, token.InlineHTML:
			if strings.Contains(t.Text(w.seen.Src), token.TextNewline) {
				return nil, false
			}
		}
	}
	more, ok := strings.CutPrefix(was, is)
	if !ok {
		return nil, false
	}
	for i := at.Start; more != token.TextNone; {
		next := strings.Index(w.seen.Src[i:at.End], token.TextNewline+was)
		if next < 0 {
			break
		}
		i += uint32(next + len(token.TextNewline) + len(was))
		edits = append(edits, phpedit.Removal(ast.Span{Start: i - uint32(len(more)), End: i}))
	}
	return edits, true
}

// guardClause leaves a function or a round of a loop early where all the rest of it is the body of
// an if.
func (w *work) guardClause(n ast.Node) {
	i := ast.Narrow[ast.If](n)
	body, ok := ast.As[ast.Block](i.Then())
	if !ok || !i.Else().IsNil() || i.ElseIfs().Len() > 0 || len(w.chain) < 3 || !w.braced(body) || numbered(body) < guarded || body.Stmts().Len() < 2 {
		return
	}
	list, at := w.among(i.Stmt())
	if at < 0 || at != list.Len()-1 || w.chain[len(w.chain)-2].Kind() != ast.KindBlock {
		return
	}
	leave, ok := w.leaving(w.chain[len(w.chain)-3])
	if c, is := ast.As[ast.Binary](i.Cond()); !ok || is && decides[c.Op()] || w.declares(body) {
		return
	}
	last := body.Stmts().At(body.Stmts().Len() - 1)
	shifted, ok := w.shifted(ast.Span{Start: body.Span().Start, End: body.Span().End - 1}, body.Stmts().At(0).Span().Start, n.Span().Start)
	if !ok || !w.ownLine(body) || !w.blank(ast.Span{Start: i.Cond().OuterSpan().End, End: body.Span().Start}) || !w.closable(last, body) {
		return
	}
	outer := phpedit.Indentation(w.seen.Src, n.Span().Start)
	edits := ast.TextEdits{
		{Span: i.Cond().OuterSpan(), Text: w.unless(i.Cond())},
		phpedit.Insertion(body.Span().Start+1, token.TextNewline+outer+phpedit.Step+leave+statementEnds+token.TextNewline+outer+rightBrace+token.TextNewline),
		w.closes(body),
	}
	w.offer(titleGuardClause, n.Span(), ast.Span{}, append(edits, shifted...)...)
}

// ownLine tells whether the first statement of a block is not on the line of the brace.
func (w *work) ownLine(body ast.Block) bool {
	return strings.Contains(w.text(ast.Span{Start: body.Span().Start, End: body.Stmts().At(0).Span().Start}), token.TextNewline)
}

// closes takes the brace away that a block ends with.
func (w *work) closes(body ast.Block) ast.TextEdit {
	end := body.Span().End - 1
	return phpedit.Removal(ast.Span{Start: uint32(len(strings.TrimRight(w.seen.Src[:end], phpedit.Spaces))), End: end + 1})
}

// unless writes the opposite of a condition where only its truth counts.
func (w *work) unless(cond ast.Expr) string {
	if not, ok := ast.As[ast.Unary](cond); ok && not.Op() == token.Bang {
		return w.codeOf(not.Operand()).text
	}
	return w.negated(cond).text
}

// closable tells whether a comment after the last statement of a block stays one without the brace.
func (w *work) closable(last ast.Stmt, body ast.Block) bool {
	return w.blank(ast.Span{Start: last.Span().End, End: body.Span().End}) || strings.HasPrefix(w.seen.Src[body.Span().End:], token.TextNewline)
}

// leaving gives the statement that goes on where the body of a function or a loop ends.
func (w *work) leaving(of ast.Node) (string, bool) {
	var result ast.Type
	switch of.Kind() {
	case ast.KindForeach, ast.KindFor, ast.KindWhile, ast.KindDoWhile:
		return token.TextContinue, true
	case ast.KindFunctionDecl:
		result = ast.Narrow[ast.FunctionDecl](of).ReturnType()
	case ast.KindMethod:
		result = ast.Narrow[ast.Method](of).ReturnType()
	case ast.KindClosure:
		result = ast.Narrow[ast.Closure](of).ReturnType()
	default:
		return token.TextNone, false
	}
	for r := range ast.Returns(ast.BodyOf(of)) {
		if !r.Value().IsNil() {
			return token.TextNone, false
		}
	}
	return token.TextReturn, !ast.ReturnsReference(of) && (result.IsNil() || strings.EqualFold(w.text(result.Span()), token.TextVoid))
}

// numbered counts the statements in some code.
func numbered(code ast.Block) (count int) {
	ast.Walk(code, func(n ast.Node) bool {
		if _, ok := ast.As[ast.Stmt](n); ok && n.Kind() != ast.KindBlock {
			count++
		}
		return count < guarded
	})
	return count
}

// declares tells of a block with a function or a class that PHP would declare before the code runs
// if it were not in there.
func (w *work) declares(body ast.Block) bool {
	for _, s := range body.Stmts().All() {
		switch s.Kind() {
		case ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl, ast.KindLabel:
			return true
		}
	}
	return false
}

// elseAfterExit takes the code of an else out of it where no branch before gets behind the if.
func (w *work) elseAfterExit(n ast.Node) {
	i := ast.Narrow[ast.If](n)
	body, ok := ast.As[ast.Block](i.Else())
	if !ok || body.Stmts().Len() == 0 || !w.braced(body) || w.declares(body) || !exits(i.Then()) {
		return
	}
	before := i.Then().Span().End
	for _, other := range i.ElseIfs().All() {
		if !exits(other.Body()) {
			return
		}
		before = other.Body().Span().End
	}
	if list, _ := w.among(i.Stmt()); list.Len() == 0 {
		return
	}
	first, last := body.Stmts().At(0), body.Stmts().At(body.Stmts().Len()-1)
	shifted, ok := w.shifted(ast.Span{Start: body.Span().Start, End: body.Span().End - 1}, first.Span().Start, n.Span().Start)
	opens := ast.Span{Start: before, End: body.Span().Start + 1}
	if !ok || !w.ownLine(body) || !w.blank(opens) || !w.closable(last, body) {
		return
	}
	w.offer(titleElseAfterExit, n.Span(), ast.Span{}, append(ast.TextEdits{{Span: opens, Text: token.TextNewline}, w.closes(body)}, shifted...)...)
}

// exits tells whether control never gets behind a statement to the next one.
func exits(s ast.Stmt) bool {
	if b, ok := ast.As[ast.Block](s); ok {
		return b.Stmts().Len() > 0 && exits(b.Stmts().At(b.Stmts().Len()-1))
	}
	return slices.Contains([]ast.Kind{ast.KindBreak, ast.KindContinue, ast.KindGoto}, s.Kind()) || phpedit.Ends(s.Node())
}
