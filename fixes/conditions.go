package fixes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleCondition = "Remove the condition"
	titleNever     = "Remove what never runs"
	openBrace      = "{"
	closeBrace     = "}"
)

// decision is a condition that is always the same. Sure tells that it may be left out without
// anybody looking at it.
type decision struct {
	*fixer
	chain []ast.Node
	holds bool
	sure  bool
}

func (f *fixer) condition() {
	if e, ok := around(f, f.issue.Span, func(e ast.Expr) bool { return e.Span() == f.issue.Span }); ok {
		holds := f.issue.Code == analyzer.RedundantCondition
		f.decided(e, holds, holds && !f.issue.RestsOnPHPDoc())
	}
}

func (f *fixer) isset() {
	check, ok := around(f, f.issue.Span, func(n ast.Isset) bool {
		for _, v := range n.Vars().All() {
			if v.Span() == f.issue.Span {
				return true
			}
		}
		return false
	})
	if !ok {
		return
	}
	vars := check.Vars()
	for i, v := range vars.All() {
		if v.Span() != f.issue.Span || !f.inert(check.Expr()) {
			continue
		}
		sure := f.only(v, isValue)
		if vars.Len() == 1 {
			f.decided(check.Expr(), true, sure)
			return
		}
		at := v.OuterSpan()
		if i+1 < vars.Len() {
			at.End = vars.At(i + 1).OuterSpan().Start
		} else {
			at.Start = vars.At(i - 1).OuterSpan().End
		}
		if !f.commented(at) {
			f.choose(sure, fmt.Sprintf(titleRemove, f.text(v.Span())), phpedit.Removal(at))
		}
	}
}

func (f *fixer) emptiness() {
	if check, ok := around(f, f.issue.Span, func(n ast.Empty) bool { return n.Operand().Span() == f.issue.Span }); ok {
		f.decided(check.Expr(), true, f.only(check.Operand(), func(t types.Type) bool { return types.Truthiness(t) == types.AlwaysFalsy }))
	}
}

// to gives the nodes from the program down to one.
func (f *fixer) to(n ast.Node) (chain []ast.Node) {
	ast.Covering(f.seen.Tree, n.Span(), func(c ast.Node) bool {
		chain = append(chain, c)
		return c.ID() != n.ID()
	})
	return chain
}

// decided leaves out a condition that is always the same, and with it the code that never runs.
func (f *fixer) decided(e ast.Expr, holds, sure bool) {
	d := decision{fixer: f, chain: f.to(e.Node()), holds: holds, sure: sure}
	if t, ok := ast.As[ast.Ternary](d.parent()); ok && holds && t.Then().IsNil() && t.Cond().ID() == e.ID() {
		d.becomes(t.Expr(), e, t.Else())
		return
	}
	if f.inert(e) {
		for d.step() {
		}
	}
}

func (d *decision) parent() ast.Node { return d.chain[max(0, len(d.chain)-2)] }

// step takes the condition out of what it stands in, and gives true where that is a condition that
// is always the same as well.
func (d *decision) step() bool {
	self, parent := d.chain[len(d.chain)-1].ID(), d.parent()
	if kind := parent.Kind(); !d.holds && (kind == ast.KindIf || kind == ast.KindElseIf || kind == ast.KindWhile) {
		d.sure = false
	}
	up := func(holds bool) bool {
		d.chain, d.holds = d.chain[:len(d.chain)-1], holds
		return true
	}
	switch parent.Kind() {
	case ast.KindUnary:
		if ast.Narrow[ast.Unary](parent).Op() == token.Bang {
			return up(!d.holds)
		}
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](parent)
		and := b.Op() == token.BooleanAnd || b.Op() == token.And
		if !and && b.Op() != token.BooleanOr && b.Op() != token.Or {
			return false
		}
		left := b.Left().ID() == self
		switch {
		case d.holds != and:
			return (left || d.inert(b.Left())) && (!left || !d.leaves(b.Right().Node())) && up(d.holds)
		case left:
			d.operand(b, b.Right())
		default:
			d.operand(b, b.Left())
		}
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](parent)
		switch {
		case t.Cond().ID() != self:
		case !d.holds:
			d.becomes(t.Expr(), t.Else(), t.Then())
		case !t.Then().IsNil():
			d.becomes(t.Expr(), t.Then(), t.Else())
		}
	case ast.KindIf:
		d.branch(ast.Narrow[ast.If](parent))
	case ast.KindElseIf:
		d.laterBranch(ast.Narrow[ast.ElseIf](parent))
	case ast.KindWhile:
		if w := ast.Narrow[ast.While](parent); !d.holds && !d.leaves(w.Body().Node()) {
			d.without(titleNever, len(d.chain)-2)
		}
	}
	return false
}

// operand leaves only the other side of && or ||, where its truth is all that is asked for.
func (d *decision) operand(b ast.Binary, other ast.Expr) {
	d.chain = d.chain[:len(d.chain)-1]
	if d.only(other, isTruth) || d.asksTruth() {
		d.becomes(b.Expr(), other, ast.Expr{})
	}
}

// asksTruth tells whether the code around an expression only takes it for true or false.
func (d *decision) asksTruth() bool {
	self, parent := d.chain[len(d.chain)-1].ID(), d.parent()
	switch parent.Kind() {
	case ast.KindIf, ast.KindElseIf, ast.KindWhile, ast.KindDoWhile:
		return true
	case ast.KindUnary:
		return ast.Narrow[ast.Unary](parent).Op() == token.Bang
	case ast.KindBinary:
		switch ast.Narrow[ast.Binary](parent).Op() {
		case token.BooleanAnd, token.BooleanOr, token.And, token.Or, token.Xor:
			return true
		}
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](parent)
		return t.Cond().ID() == self && !t.Then().IsNil()
	}
	return false
}

// becomes leaves of an expression one that is in it, and drops another that never runs.
func (d *decision) becomes(whole, left, dropped ast.Expr) {
	outer, inner := whole.Span(), left.OuterSpan()
	if d.commented(ast.Span{Start: outer.Start, End: inner.Start}) || d.commented(ast.Span{Start: inner.End, End: outer.End}) {
		return
	}
	if !whole.Parenthesized() && !left.Parenthesized() && whole.Kind() == ast.KindTernary && bindsLess(left) {
		return
	}
	title := titleCondition
	if !dropped.IsNil() {
		if d.leaves(dropped.Node()) {
			return
		}
		title = titleNever
		d.sure = d.sure && d.inert(dropped)
	}
	d.choose(d.sure, title, d.unwrapped(outer, inner)...)
}

// bindsLess tells of the expressions that need parentheses where a ternary does not.
func bindsLess(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindAssign, ast.KindArrowFunction, ast.KindThrow, ast.KindYield, ast.KindYieldFrom, ast.KindInclude, ast.KindPrint, ast.KindTernary:
		return true
	case ast.KindBinary:
		switch ast.Narrow[ast.Binary](e.Node()).Op() {
		case token.And, token.Or, token.Xor:
			return true
		}
	}
	return false
}

func (d *decision) branch(n ast.If) {
	at, body := n.Span(), n.Then()
	if d.alternative(body) {
		return
	}
	if d.holds {
		for _, other := range n.ElseIfs().All() {
			if d.leaves(other.Node()) {
				return
			}
		}
		if !n.Else().IsNil() && d.leaves(n.Else().Node()) {
			return
		}
		d.sure = d.sure && n.ElseIfs().Len() == 0 && n.Else().IsNil()
		d.stands(at, body)
		return
	}
	if d.leaves(body.Node()) {
		return
	}
	switch {
	case n.ElseIfs().Len() > 0:
		next := n.ElseIfs().At(0).Span()
		first := ast.Span{Start: at.Start, End: next.Start + uint32(len(token.TextElseIf))}
		if first.End <= next.End && strings.EqualFold(d.text(ast.Span{Start: next.Start, End: first.End}), token.TextElseIf) && !d.commented(first) {
			d.choose(d.sure, titleNever, ast.TextEdit{Span: first, Text: token.TextIf})
		}
	case !n.Else().IsNil():
		d.stands(at, n.Else())
	default:
		d.without(titleNever, len(d.chain)-2)
	}
}

func (d *decision) laterBranch(n ast.ElseIf) {
	whole, ok := ast.As[ast.If](d.chain[len(d.chain)-3])
	if !ok || d.alternative(n.Body()) {
		return
	}
	later := false
	before := whole.Then().Span().End
	for _, other := range whole.ElseIfs().All() {
		switch {
		case other.ID() == n.ID():
			later = true
		case !later:
			before = other.Span().End
		case d.holds && d.leaves(other.Node()):
			return
		}
	}
	if !d.holds {
		if at := (ast.Span{Start: before, End: n.Span().End}); !d.commented(at) && !d.leaves(n.Body().Node()) {
			d.choose(d.sure, titleNever, phpedit.Removal(at))
		}
		return
	}
	head := ast.Span{Start: n.Span().Start, End: n.Body().Span().Start}
	tail := ast.Span{Start: n.Body().Span().End, End: whole.Span().End}
	if d.commented(head) || d.commented(tail) || !whole.Else().IsNil() && d.leaves(whole.Else().Node()) {
		return
	}
	edits := ast.TextEdits{{Span: head, Text: token.TextElse + phpedit.Space}}
	title := titleCondition
	if tail.Start < tail.End {
		title, d.sure, edits = titleNever, false, append(edits, phpedit.Removal(tail))
	}
	d.choose(d.sure, title, edits...)
}

// alternative tells whether a body is written with a colon and not with braces.
func (d *decision) alternative(body ast.Stmt) bool {
	return body.Kind() == ast.KindBlock && !strings.HasPrefix(d.text(body.Span()), openBrace)
}

// stands puts the one branch that runs in the place of an if.
func (d *decision) stands(whole ast.Span, body ast.Stmt) {
	at := body.Span()
	title := titleNever
	if d.sure {
		title = titleCondition
	}
	if d.commented(ast.Span{Start: whole.Start, End: at.Start}) || d.commented(ast.Span{Start: at.End, End: whole.End}) {
		return
	}
	block, ok := ast.As[ast.Block](body)
	if !ok || phpedit.Statements(d.chain[len(d.chain)-3]).Len() == 0 {
		d.choose(d.sure, title, ast.TextEdit{Span: whole, Text: d.text(at)})
		return
	}
	for _, stmt := range block.Stmts().All() {
		if declares(stmt.Node()) {
			return
		}
	}
	inner := ast.Span{Start: at.Start + uint32(len(openBrace)), End: at.End - uint32(len(closeBrace))}
	text := d.text(inner)
	inner.Start += uint32(len(text) - len(strings.TrimLeft(text, phpedit.Spaces)))
	inner.End -= uint32(len(text) - len(strings.TrimRight(text, phpedit.Spaces)))
	if inner.Start >= inner.End {
		d.without(title, len(d.chain)-2)
		return
	}
	rest, _, _ := strings.Cut(d.seen.Src[whole.End:], token.TextNewline)
	if d.commented(inner) && strings.TrimSpace(rest) != token.TextNone {
		return
	}
	src := d.seen.Src
	d.choose(d.sure, title, ast.TextEdit{
		Span: whole,
		Text: phpedit.Dedented(src, d.seen.Tree.Version, inner, phpedit.Indentation(src, inner.Start), phpedit.Indentation(src, whole.Start)),
	})
}

// without leaves out the statement at a place of the chain.
func (d *decision) without(title string, at int) {
	stmt := d.chain[at]
	if at > 0 && d.removable(d.chain[at-1], stmt.Span()) {
		d.choose(d.sure, title, phpedit.Removal(phpedit.Statement(d.seen.Src, stmt.Span())))
		return
	}
	before, ok := ast.As[ast.If](d.chain[max(0, at-1)])
	if !ok || before.Else().ID() != stmt.ID() {
		return
	}
	from := before.Then().Span().End
	if n := before.ElseIfs().Len(); n > 0 {
		from = before.ElseIfs().At(n - 1).Span().End
	}
	if gone := (ast.Span{Start: from, End: stmt.Span().End}); !d.commented(gone) {
		d.choose(d.sure, title, phpedit.Removal(gone))
	}
}

// removable tells whether statements of a list can go with nothing said about them that would stay.
func (f *fixer) removable(list ast.Node, at ast.Span) bool {
	if phpedit.Statements(list).Len() == 0 || f.commented(at) || strings.Contains(f.text(at), token.TextCloseTag) {
		return false
	}
	var last lexer.Token
	for _, t := range lexer.Lex(f.seen.Src, f.seen.Tree.Version) {
		if t.Start >= at.Start {
			break
		}
		if t.Kind != token.Whitespace {
			last = t
		}
	}
	return last.Kind != token.DocComment
}

func (f *fixer) commented(at ast.Span) bool {
	if at.Start >= at.End {
		return false
	}
	return slices.ContainsFunc(lexer.Lex(f.seen.Src, f.seen.Tree.Version), func(t lexer.Token) bool {
		return (t.Kind == token.Comment || t.Kind == token.DocComment) && t.Start >= at.Start && t.Start < at.End
	})
}

// leaves tells whether code that never runs does something by being there: it declares a name, is
// a place to go to, or makes a generator of the function around it.
func (f *fixer) leaves(code ast.Node) (found bool) {
	ast.Walk(code, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindLabel, ast.KindYield, ast.KindYieldFrom, ast.KindInlineHTML, ast.KindHaltCompiler:
			found = true
		case ast.KindClosure, ast.KindArrowFunction:
			return false
		}
		found = found || declares(n)
		return !found
	})
	return found
}

func declares(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl, ast.KindConst, ast.KindUse, ast.KindNamespace:
		return true
	}
	return false
}
