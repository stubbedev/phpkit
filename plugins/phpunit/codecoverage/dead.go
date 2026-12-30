package codecoverage

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

func (f *file) findDead() {
	program := f.tree.Program()
	f.namespaced(program.Stmts())
	ast.Walk(program, func(n ast.Node) bool {
		f.dead(n)
		return true
	})
}

func (f *file) dead(n ast.Node) {
	switch n.Kind() {
	case ast.KindFunctionDecl:
		f.afterEnd(statementsOf(ast.Narrow[ast.FunctionDecl](n).Body()))
	case ast.KindMethod:
		f.afterEnd(statementsOf(ast.Narrow[ast.Method](n).Body()))
	case ast.KindClosure:
		f.afterEnd(statementsOf(ast.Narrow[ast.Closure](n).Body()))
	case ast.KindCatch:
		f.afterEnd(statementsOf(ast.Narrow[ast.Catch](n).Body()))
	case ast.KindTry:
		f.afterEnd(statementsOf(ast.Narrow[ast.Try](n).Body()))
		f.afterEnd(statementsOf(ast.Narrow[ast.Try](n).Finally()))
	case ast.KindNamespace:
		f.afterEnd(ast.Narrow[ast.Namespace](n).Stmts())
	case ast.KindCase:
		f.afterEnd(ast.Narrow[ast.Case](n).Stmts())
	case ast.KindDeclare:
		f.afterEndIn(ast.Narrow[ast.Declare](n).Body())
	case ast.KindDoWhile:
		f.afterEndIn(ast.Narrow[ast.DoWhile](n).Body())
	case ast.KindForeach:
		f.afterEndIn(ast.Narrow[ast.Foreach](n).Body())
	case ast.KindWhile:
		loop := ast.Narrow[ast.While](n)
		f.afterEndIn(loop.Body())
		f.never(loop.Cond(), loop.Body(), n.Span())
	case ast.KindFor:
		loop := ast.Narrow[ast.For](n)
		f.afterEndIn(loop.Body())
		if conditions := loop.Cond(); conditions.Len() > 0 {
			f.never(conditions.At(conditions.Len()-1), loop.Body(), n.Span())
		}
	case ast.KindElseIf:
		other := ast.Narrow[ast.ElseIf](n)
		f.afterEndIn(other.Body())
		f.never(other.Cond(), other.Body(), n.Span())
	case ast.KindIf:
		f.deadIf(ast.Narrow[ast.If](n))
	case ast.KindTernary:
		f.deadTernary(ast.Narrow[ast.Ternary](n))
	}
}

func statementsOf(block ast.Block) ast.Nodes[ast.Stmt] {
	if block.IsNil() {
		return ast.Nodes[ast.Stmt]{}
	}
	return block.Stmts()
}

func (f *file) afterEndIn(body ast.Stmt) {
	if block, is := ast.As[ast.Block](body); is {
		f.afterEnd(block.Stmts())
	}
}

// namespaced goes through the statements after each `namespace X;`, which are those of the namespace.
func (f *file) namespaced(program ast.Nodes[ast.Stmt]) {
	from := -1
	for i, st := range program.All() {
		if namespace, is := ast.As[ast.Namespace](st); is && !namespace.Braced() {
			f.afterEndFrom(program, from, i)
			from = i + 1
		}
	}
	f.afterEndFrom(program, from, program.Len())
}

func (f *file) afterEnd(list ast.Nodes[ast.Stmt]) { f.afterEndFrom(list, 0, list.Len()) }

// afterEndFrom marks what is after a statement that never goes on to the next one, up to a label.
func (f *file) afterEndFrom(list ast.Nodes[ast.Stmt], from, to int) {
	if from < 0 {
		return
	}
	ended, live := false, uint32(0)
	for i := from; i < to; i++ {
		st := list.At(i)
		switch {
		case !ended:
			if f.ends(st) {
				ended, live = true, f.endLine(st.Span())
			}
		case hasKind(st.Node(), ast.KindLabel):
			ended = false
		case st.Kind() != ast.KindNop:
			f.mark(max(f.startLine(st.Span()), live+1), f.endLine(st.Span()), isDead)
		}
	}
}

func (f *file) is(condition ast.Expr, constant string) bool {
	return condition.Kind() == ast.KindConstFetch && token.EqualFoldASCII(lexer.TrimLeadingSeparator(condition.Span().Text(f.src)), constant)
}

func (f *file) never(condition ast.Expr, body ast.Stmt, around ast.Span) {
	if !f.is(condition, token.TextFalse) || hasKind(body.Node(), ast.KindLabel) {
		return
	}
	first, last := f.startLine(around), f.endLine(around)
	each(body, func(st ast.Stmt) {
		if st.Kind() == ast.KindNop {
			return
		}
		for number := f.startLine(st.Span()); number <= f.endLine(st.Span()); number++ {
			if number != first && number != last {
				f.mark(number, number, isDead)
			}
		}
	})
}

func each(body ast.Stmt, visit func(ast.Stmt)) {
	block, is := ast.As[ast.Block](body)
	if !is {
		visit(body)
		return
	}
	for _, st := range block.Stmts().All() {
		visit(st)
	}
}

func (f *file) deadIf(st ast.If) {
	f.afterEndIn(st.Then())
	if otherwise := st.Else(); !otherwise.IsNil() {
		f.afterEndIn(otherwise)
	}
	if f.is(st.Cond(), token.TextFalse) {
		f.never(st.Cond(), st.Then(), st.Span())
		return
	}
	if !f.is(st.Cond(), token.TextTrue) {
		return
	}
	live := f.lastLine(st.Then(), f.endLine(st.Cond().Span()))
	for _, other := range st.ElseIfs().All() {
		end := f.branchEnd(other.Body())
		if hasKind(other.Body().Node(), ast.KindLabel) {
			live = max(live, end)
			continue
		}
		f.mark(max(f.startLine(other.Span()), live+1), end, isDead)
	}
	if otherwise := st.Else(); !otherwise.IsNil() && !hasKind(otherwise.Node(), ast.KindLabel) {
		keyword := f.spanOf(f.before(f.tokenAt(otherwise.Span().Start)))
		f.mark(max(f.startLine(keyword), live+1), f.branchEnd(otherwise), isDead)
	}
}

// lastLine is where the last statement of a body ends, which may be a comment.
func (f *file) lastLine(body ast.Stmt, empty uint32) uint32 {
	block, is := ast.As[ast.Block](body)
	if !is {
		return f.endLine(body.Span())
	}
	f.each(block.Stmts(), f.tokenAt(block.Span().Start)+1, true,
		func(st ast.Stmt) { empty = f.endLine(st.Span()) },
		func(at ast.Span) { empty = f.endLine(at) })
	return empty
}

// branchEnd is where php-parser has an else end: with a colon in place of braces, that is before
// the comment that is last in it.
func (f *file) branchEnd(body ast.Stmt) uint32 {
	end := f.endLine(body.Span())
	block, is := ast.As[ast.Block](body)
	if !is || f.tokens[f.tokenAt(block.Span().Start)].Kind != token.Colon {
		return end
	}
	f.each(block.Stmts(), f.tokenAt(block.Span().Start)+1, true,
		func(ast.Stmt) { end = f.endLine(body.Span()) },
		func(at ast.Span) { end = f.endLine(at) })
	return end
}

func (f *file) deadTernary(n ast.Ternary) {
	if f.startLine(n.Span()) == f.endLine(n.Span()) {
		return
	}
	then, otherwise := n.Then(), n.Else()
	live := f.endLine(n.Cond().Span())
	switch {
	case f.is(n.Cond(), token.TextTrue):
		if !then.IsNil() {
			live = f.endLine(then.Span())
		}
		f.mark(max(f.startLine(otherwise.Span()), live+1), f.endLine(otherwise.Span()), isDead)
	case f.is(n.Cond(), token.TextFalse) && !then.IsNil():
		f.mark(max(f.startLine(then.Span()), live+1), min(f.endLine(then.Span()), f.startLine(otherwise.Span())-1), isDead)
	}
}

func hasKind(n ast.Node, kinds ...ast.Kind) bool {
	found := false
	ast.Walk(n, func(inner ast.Node) bool {
		for _, kind := range kinds {
			found = found || inner.Kind() == kind
		}
		return !found
	})
	return found
}

// ends tells whether what is after a statement never runs, as far as php-code-coverage looks.
func (f *file) ends(st ast.Stmt) bool {
	switch st.Kind() {
	case ast.KindReturn, ast.KindBreak, ast.KindContinue, ast.KindGoto:
		return true
	case ast.KindExprStmt:
		return leaves(ast.Narrow[ast.ExprStmt](st).Expr())
	case ast.KindIf:
		return f.ifEnds(ast.Narrow[ast.If](st))
	case ast.KindWhile:
		loop := ast.Narrow[ast.While](st)
		return f.is(loop.Cond(), token.TextTrue) && neverLeft(loop.Body())
	case ast.KindDoWhile:
		loop := ast.Narrow[ast.DoWhile](st)
		return f.is(loop.Cond(), token.TextTrue) && neverLeft(loop.Body())
	case ast.KindFor:
		loop := ast.Narrow[ast.For](st)
		conditions := loop.Cond()
		return (conditions.Len() == 0 || f.is(conditions.At(conditions.Len()-1), token.TextTrue)) && neverLeft(loop.Body())
	case ast.KindSwitch:
		return f.switchEnds(ast.Narrow[ast.Switch](st))
	}
	return false
}

func neverLeft(body ast.Stmt) bool { return !hasKind(body.Node(), ast.KindBreak, ast.KindGoto) }

func leaves(value ast.Expr) bool {
	switch value.Kind() {
	case ast.KindThrow, ast.KindExit:
		return true
	case ast.KindMatch:
		for _, arm := range ast.Narrow[ast.Match](value).Arms().All() {
			if !leaves(arm.Body()) {
				return false
			}
		}
		return true
	}
	return false
}

func (f *file) switchEnds(st ast.Switch) bool {
	cases, fallback := st.Cases(), false
	for _, one := range cases.All() {
		if hasKind(one.Node(), ast.KindBreak, ast.KindContinue) {
			return false
		}
		fallback = fallback || one.Cond().IsNil()
	}
	return fallback && f.anyEnds(cases.At(cases.Len()-1).Stmts())
}

func (f *file) anyEnds(list ast.Nodes[ast.Stmt]) bool {
	for _, st := range list.All() {
		if f.ends(st) {
			return true
		}
	}
	return false
}

func (f *file) bodyEnds(body ast.Stmt) bool {
	if block, is := ast.As[ast.Block](body); is {
		return f.anyEnds(block.Stmts())
	}
	return f.ends(body)
}

func (f *file) ifEnds(st ast.If) bool {
	if !f.bodyEnds(st.Then()) || hasKind(st.Node(), ast.KindLabel) {
		return false
	}
	if f.is(st.Cond(), token.TextTrue) {
		return true
	}
	for _, other := range st.ElseIfs().All() {
		if !f.bodyEnds(other.Body()) {
			return false
		}
	}
	otherwise := st.Else()
	return !otherwise.IsNil() && f.bodyEnds(otherwise)
}
