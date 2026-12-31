package compiled

import (
	"slices"
	"strconv"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/consteval"
)

// minIntCases and minStringCases are how many cases a switch has when PHP makes a table of them,
// and minConditions how many conditions a match has.
const (
	minIntCases    = 5
	minStringCases = 2
	minConditions  = 2
)

func (c *compiler) stmts(all ast.Nodes[ast.Stmt]) {
	for _, st := range all.All() {
		c.stmt(st)
	}
}

func (c *compiler) block(b ast.Block) {
	c.line = c.lineAt(b.Span().Start)
	c.stmts(b.Stmts())
}

func (c *compiler) stmt(st ast.Stmt) {
	if st.IsNil() {
		return
	}
	switch st.Kind() {
	case ast.KindBlock:
		c.block(ast.Narrow[ast.Block](st))
	case ast.KindExprStmt:
		c.exprStmt(ast.Narrow[ast.ExprStmt](st).Expr())
	case ast.KindEcho:
		for _, x := range ast.Narrow[ast.Echo](st).Exprs().All() {
			c.expr(x)
			c.emit()
		}
	case ast.KindInlineHTML:
		c.line = c.lineAt(st.Span().Start)
		c.emit()
	case ast.KindReturn:
		c.returnStmt(ast.Narrow[ast.Return](st))
	case ast.KindBreak:
		c.leave(st, ast.Narrow[ast.Break](st).Levels(), func(a *around) { a.broken = true })
	case ast.KindContinue:
		c.leave(st, ast.Narrow[ast.Continue](st).Levels(), func(a *around) { a.continued = true })
	case ast.KindGoto:
		c.line = c.lineAt(ast.Narrow[ast.Goto](st).Label().Span().Start)
		c.emit()
		c.live = false
	case ast.KindLabel:
		c.live = true
	case ast.KindIf:
		c.ifStmt(ast.Narrow[ast.If](st))
	case ast.KindWhile:
		c.whileStmt(ast.Narrow[ast.While](st))
	case ast.KindDoWhile:
		c.doWhile(ast.Narrow[ast.DoWhile](st))
	case ast.KindFor:
		c.forStmt(ast.Narrow[ast.For](st))
	case ast.KindForeach:
		c.foreach(ast.Narrow[ast.Foreach](st))
	case ast.KindSwitch:
		c.switchStmt(ast.Narrow[ast.Switch](st))
	case ast.KindTry:
		c.try(ast.Narrow[ast.Try](st))
	case ast.KindGlobal:
		for _, x := range ast.Narrow[ast.Global](st).Vars().All() {
			c.global(x)
		}
	case ast.KindStatic:
		for _, v := range ast.Narrow[ast.Static](st).Vars().All() {
			c.staticVar(v)
		}
	case ast.KindUnset:
		for _, x := range ast.Narrow[ast.Unset](st).Vars().All() {
			if c.variable(x, unsets).kind == isLocal {
				c.emit()
			}
		}
	case ast.KindDeclare:
		c.stmt(ast.Narrow[ast.Declare](st).Body())
	case ast.KindNamespace:
		c.stmts(ast.Narrow[ast.Namespace](st).Stmts())
	case ast.KindFunctionDecl:
		c.functionDecl(ast.Narrow[ast.FunctionDecl](st))
	case ast.KindClassDecl:
		c.classDecl(ast.Narrow[ast.ClassDecl](st))
	case ast.KindTraitDecl:
		t := ast.Narrow[ast.TraitDecl](st)
		c.members(t.Node(), c.declared(t.Name().Span()), t.Members(), true)
	case ast.KindEnumDecl:
		e := ast.Narrow[ast.EnumDecl](st)
		c.members(e.Node(), c.declared(e.Name().Span()), e.Members(), false)
	case ast.KindInterfaceDecl:
		i := ast.Narrow[ast.InterfaceDecl](st)
		c.members(i.Node(), c.declared(i.Name().Span()), i.Members(), false)
	}
}

func (c *compiler) exprStmt(x ast.Expr) {
	c.expr(x)
	if x.Kind() == ast.KindThrow {
		c.live = false
	}
}

func (c *compiler) returnStmt(r ast.Return) {
	if value := r.Value(); !value.IsNil() {
		c.returns(value)
		return
	}
	c.line = c.lineAt(r.Span().End - 1)
	c.exit()
}

func (c *compiler) returns(value ast.Expr) {
	if c.unit.byRef && !c.unit.generator && c.isVariable(value) {
		c.variable(value, writes)
	} else {
		c.expr(value)
	}
	c.exit()
}

// exit leaves the unit, through the finally blocks around.
func (c *compiler) exit() {
	for _, a := range slices.Backward(c.unit.around) {
		c.finally(a.finally)
	}
	c.emit()
	c.live = false
}

func (c *compiler) finally(branch uint32) {
	if branch != None {
		c.jump(JumpFinally, branch, c.outcome(branch, branches.Finally), None)
	}
}

func (c *compiler) leave(st ast.Stmt, levels ast.Expr, mark func(*around)) {
	c.line = c.lineAt(st.Span().End - 1)
	depth := 1
	if !levels.IsNil() {
		c.line = c.lineAt(levels.Span().Start)
		depth, _ = strconv.Atoi(levels.Span().Text(c.Text))
	}
	for i := len(c.unit.around) - 1; i >= 0; i-- {
		a := &c.unit.around[i]
		if a.finally != None {
			c.finally(a.finally)
			continue
		}
		if depth--; depth == 0 {
			if c.live {
				mark(a)
			}
			break
		}
	}
	c.emit()
	c.live = false
}

func (c *compiler) enter(finally uint32) {
	c.unit.around = append(c.unit.around, around{finally: finally})
}

func (c *compiler) left() around {
	last := len(c.unit.around) - 1
	a := c.unit.around[last]
	c.unit.around = c.unit.around[:last]
	return a
}

func (c *compiler) ifStmt(n ast.If) {
	after := c.arm(n.Cond(), n.Then(), c.branchOf(n.ID(), branches.KindIf), n.ElseIfs().Len() == 0 && n.Else().IsNil())
	for i, other := range n.ElseIfs().All() {
		last := i == n.ElseIfs().Len()-1 && n.Else().IsNil()
		ended := c.arm(other.Cond(), other.Body(), c.branchOf(other.ID(), branches.KindElseIf), last)
		after = after || ended
	}
	c.stmt(n.Else())
	c.live = c.live || after
}

// arm compiles a condition and what it guards. It tells whether control gets past the if from
// there, and leaves the compiler where the condition does not hold.
func (c *compiler) arm(cond ast.Expr, body ast.Stmt, branch uint32, last bool) (ended bool) {
	c.expr(cond)
	c.decide(JumpTest, branch, branches.IfTrue, branches.IfFalse)
	live := c.live
	c.stmt(body)
	if !last {
		c.line = c.lineOf(cond)
		c.emit()
	}
	ended = c.live
	c.live = live
	return ended
}

func (c *compiler) whileStmt(n ast.While) {
	c.line = c.lineOf(n.Cond())
	c.emit()
	live := c.live
	c.enter(None)
	c.stmt(n.Body())
	a := c.left()
	again := c.live || a.continued
	c.live = live
	c.expr(n.Cond())
	c.repeats(again, c.branchOf(n.ID(), branches.KindWhile))
}

// repeats is the instruction at the end of a loop that runs its body again.
func (c *compiler) repeats(again bool, branch uint32) {
	kind := JumpTest
	if again {
		kind = JumpRepeat
	}
	c.decide(kind, branch, branches.LoopBack, branches.LoopExit)
}

func (c *compiler) doWhile(n ast.DoWhile) {
	live := c.live
	c.enter(None)
	c.stmt(n.Body())
	a := c.left()
	c.live = c.live || a.continued
	c.expr(n.Cond())
	c.repeats(live, c.branchOf(n.ID(), branches.KindDoWhile))
	c.live = c.live || a.broken
}

func (c *compiler) forStmt(n ast.For) {
	c.line = c.forLine(n)
	c.exprs(n.Init())
	c.emit()
	live := c.live
	c.enter(None)
	c.stmt(n.Body())
	a := c.left()
	c.live = c.live || a.continued
	again := c.live
	c.exprs(n.Loop())
	c.live = live
	c.exprs(n.Cond())
	c.repeats(again, c.branchOf(n.ID(), branches.KindFor))
}

func (c *compiler) forLine(n ast.For) uint32 {
	for _, part := range [...]ast.Nodes[ast.Expr]{n.Init(), n.Cond(), n.Loop()} {
		if part.Len() > 0 {
			return c.lineOf(part.At(0))
		}
	}
	return c.stmtLine(n.Body())
}

func (c *compiler) stmtLine(st ast.Stmt) uint32 {
	if st.IsNil() {
		return c.line
	}
	return c.lineAt(st.Span().Start)
}

func (c *compiler) exprs(all ast.Nodes[ast.Expr]) {
	for _, x := range all.All() {
		c.expr(x)
	}
}

func (c *compiler) foreach(n ast.Foreach) {
	subject, value := n.Subject(), n.Value()
	branch := c.branchOf(n.ID(), branches.KindForeach)
	byRef := n.ByRef() || c.takesReferences(value)
	c.line = c.lineOf(subject)
	if byRef && c.isVariable(subject) {
		c.variable(subject, writes)
	} else {
		c.expr(subject)
	}
	c.decide(JumpIterable, branch, branches.LoopEnter, branches.LoopSkip)
	c.decide(JumpNext, branch, branches.LoopBack, branches.LoopExit)
	live := c.live
	c.enter(None)
	switch {
	case value.Kind() == ast.KindVariable && !c.isGlobal(value):
	case c.isList(value):
		c.listAssign(value)
	default:
		c.assigned(value, n.ByRef())
	}
	if key := n.Key(); !key.IsNil() {
		c.assigned(key, false)
	}
	c.stmt(n.Body())
	c.left()
	c.line = c.lineOf(subject)
	c.emit()
	c.live = live
}

func (c *compiler) global(x ast.Expr) {
	switch v, indirect := ast.As[ast.VariableVariable](x); {
	case indirect:
		c.expr(v.Name())
		c.emit()
	case c.isGlobal(x):
		c.line = c.lineOf(x)
		c.emit()
	}
}

func (c *compiler) staticVar(v ast.StaticVar) {
	c.line = c.lineAt(v.Var().Span().Start)
	value := v.Default()
	if value.IsNil() {
		c.emit()
		return
	}
	if _, folds := c.fold(value); folds {
		c.emit()
		return
	}
	c.emit()
	c.expr(value)
	c.emit()
}

func (c *compiler) switchStmt(n ast.Switch) {
	subject := c.expr(n.Subject())
	branch := c.branchOf(n.ID(), branches.KindSwitch)
	c.choose(branch)
	cases := n.Cases()
	from := len(c.folded)
	if c.tableOfCases(cases) {
		c.jump(JumpTable, branch, None, None)
	}
	mark := len(c.bodies)
	c.bodies = branches.AppendBodies(c.bodies, cases)
	bodies := c.bodies[mark:]
	kind, way := JumpCase, OnTrue
	if subject.kind == isConstant && subject.value.Kind() == consteval.Bool {
		kind = JumpTest
		if is, _ := subject.truth(); !is {
			way = OnFalse
		}
	}
	defaults := false
	arm, body := -1, None
	for i, one := range cases.All() {
		if one.Cond().IsNil() {
			defaults = true
			continue
		}
		if bodies[i] != body {
			arm, body = arm+1, bodies[i]
		}
		c.expr(one.Cond())
		c.emit()
		if branch != None {
			ways := [numWays]uint32{None, None}
			ways[way] = c.armed(branch, arm)
			c.jump(kind, branch, ways[OnTrue], ways[OnFalse])
		}
	}
	c.emit()
	if branch != None {
		c.jump(JumpDefault, branch, c.outcome(branch, branches.SwitchDefault), None)
	}
	c.bodies = c.bodies[:mark]
	c.folded = c.folded[:from]
	live := c.live
	c.enter(None)
	c.live = false
	for _, one := range cases.All() {
		c.live = c.live || live
		c.stmts(one.Stmts())
	}
	a := c.left()
	c.live = c.live || a.broken || a.continued || !defaults && live
}

// tableOfCases tells whether PHP makes a table of the cases, for which it folds their conditions
// until one is of no use for that.
func (c *compiler) tableOfCases(cases ast.Nodes[ast.Case]) bool {
	common := consteval.Unknown
	for _, one := range cases.All() {
		if one.Cond().IsNil() {
			continue
		}
		value, ok := c.replaced(one.Cond())
		if !ok || !tabled(value) || common != consteval.Unknown && common != value.Kind() {
			return false
		}
		common = value.Kind()
		if text, isText := value.Text(); isText {
			if _, numeric := consteval.NumericString(text); numeric {
				return false
			}
		}
	}
	switch common {
	case consteval.Int:
		return cases.Len() >= minIntCases
	case consteval.String:
		return cases.Len() >= minStringCases
	}
	return false
}

func tabled(v consteval.Value) bool { return v.Kind() == consteval.Int || v.Kind() == consteval.String }

func (c *compiler) match(n ast.Match) operand {
	c.expr(n.Subject())
	branch := c.branchOf(n.ID(), branches.KindMatch)
	c.choose(branch)
	from := len(c.folded)
	conditions, defaults := 0, None
	for i, arm := range n.Arms().All() {
		conditions += arm.Conds().Len()
		if arm.Conds().Len() == 0 {
			defaults = uint32(i)
		}
	}
	table := c.tableOfArms(n.Arms()) && conditions >= minConditions
	if table {
		c.emit()
		c.jump(JumpTable, branch, None, None)
	} else {
		for i, arm := range n.Arms().All() {
			for _, cond := range arm.Conds().All() {
				c.expr(cond)
				c.emit()
				if branch != None {
					c.jump(JumpArm, branch, c.armed(branch, i), None)
				}
			}
		}
		c.emit()
		if branch != None && defaults != None {
			c.jump(JumpDefault, branch, c.armed(branch, int(defaults)), None)
		}
	}
	c.folded = c.folded[:from]
	if defaults == None {
		c.emit()
		if branch != None && !table {
			c.jump(JumpUnmatched, branch, c.outcome(branch, branches.MatchNoArm), None)
		}
	}
	for _, arm := range n.Arms().All() {
		c.expr(arm.Body())
		c.emit()
	}
	return operand{kind: isTemporary}
}

func (c *compiler) tableOfArms(arms ast.Nodes[ast.MatchArm]) bool {
	for _, arm := range arms.All() {
		for _, cond := range arm.Conds().All() {
			if value, ok := c.replaced(cond); !ok || !tabled(value) {
				return false
			}
		}
	}
	return true
}

func (c *compiler) try(n ast.Try) {
	live := c.live
	branch := None
	hasFinally := !n.Finally().IsNil()
	if hasFinally {
		branch = c.branchOf(n.ID(), branches.KindFinally)
		c.enter(branch)
	}
	c.block(n.Body())
	catches := n.Catches()
	if catches.Len() > 0 {
		c.emit()
	}
	after := c.live
	for i, one := range catches.All() {
		c.live = live
		c.catch(one)
		if i < catches.Len()-1 {
			c.emit()
		}
		after = after || c.live
	}
	c.live = after
	if !hasFinally {
		return
	}
	c.left()
	c.line = c.lineAt(n.Finally().Span().Start)
	c.finally(branch)
	c.emit()
	c.live = live
	c.thrown = append(c.thrown, branch)
	c.stmts(n.Finally().Stmts())
	c.arrive()
	c.live = after
}

// arrive is at an instruction, which is the first of the finally blocks that start here.
func (c *compiler) arrive() {
	if len(c.thrown) == 0 {
		return
	}
	thrown := c.thrown
	c.thrown = nil
	for _, branch := range thrown {
		if branch != None {
			c.jump(JumpThrown, branch, c.outcome(branch, branches.FinallyException), None)
		}
	}
	c.thrown = thrown[:0]
}

func (c *compiler) catch(n ast.Catch) {
	branch := c.branchOf(n.ID(), branches.KindCatch)
	types := n.Types()
	c.line = c.lineAt(types.At(0).Span().Start)
	for i := range types.Len() {
		c.emit()
		if branch != None {
			c.jump(JumpCatch, branch, c.armed(branch, i), None)
		}
	}
	c.block(n.Body())
}
