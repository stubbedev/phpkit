package paths

import (
	"math/bits"
	"slices"
	"strconv"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	maxNodes     = 1 << 16
	maxVariables = 64
)

// builder draws the graph of a unit from its end to its start: each part of the code is given
// the node that comes after it, and gives the one that it begins with.
type builder struct {
	*Reader
	unit    uint32
	without []uint32
	graph   graph
	variables
	around []around
	// later is for the runs of a loop after the first, of which a path tells no outcomes.
	later bool
	err   error
}

// variables are those that only the code of the unit writes, and only where the graph has it.
type variables struct {
	names []string
	// read has the variable that a node reads, and written those that one sets.
	read    map[ast.NodeID]uint8
	written map[ast.NodeID]uint64
	placed  map[ast.NodeID]bool
	// loose are those that are written in ways that are not followed, given those that the unit
	// begins with, and gone those that it unsets. The others that an arrow function reads are of
	// the code around it, when outer is set.
	loose, given, gone uint64
	outer              bool
}

// around is what a break, a continue or a return leaves: a loop, a switch, or a try whose
// finally runs then.
type around struct {
	finally         ast.Block
	branch          uint32
	broken, resumed uint32
}

func (b *builder) build() error {
	b.graph = newGraph()
	at := b.Tree.Node(b.Branches.Units[b.unit].Node)
	b.follow(at)
	start := b.body(at)
	if b.err != nil {
		return b.err
	}
	b.graph.starts = append(b.graph.starts, start)
	for write, of := range b.written {
		if !b.placed[write] {
			b.loose |= of
		}
	}
	return nil
}

func (b *builder) follow(unit ast.Node) {
	b.variables = variables{outer: unit.Kind() == ast.KindArrowFunction, read: map[ast.NodeID]uint8{}, written: map[ast.NodeID]uint64{}, placed: map[ast.NodeID]bool{}}
	for _, read := range b.reads[unit.ID()] {
		at := slices.Index(b.names, read.Name)
		if at < 0 {
			if len(b.names) == maxVariables {
				continue
			}
			at = len(b.names)
			b.names = append(b.names, read.Name)
		}
		if read.Shared || read.Unnamed {
			b.loose |= 1 << at
		}
		b.read[read.Node] = uint8(at)
		for _, by := range read.By {
			b.written[by] |= 1 << at
		}
	}
	for write := range b.written {
		switch b.Tree.Node(write).Kind() {
		case ast.KindParam, ast.KindClosureUse:
			b.placed[write] = true
			b.given |= b.written[write]
		}
	}
}

// unset gives what an unset changes, and whether that is a variable itself.
func (b *builder) unset(x ast.Expr) (gone uint64, whole bool) {
	v, whole := ast.As[ast.Variable](x)
	if !whole {
		return b.mentioned(x.ID()), false
	}
	if at := slices.Index(b.names, ast.VariableName(b.Text, v)); at >= 0 {
		gone = 1 << at
	}
	return gone, true
}

func (b *builder) body(unit ast.Node) uint32 {
	switch unit.Kind() {
	case ast.KindProgram:
		return b.stmts(ast.Narrow[ast.Program](unit).Stmts(), returned)
	case ast.KindFunctionDecl:
		return b.stmts(ast.Narrow[ast.FunctionDecl](unit).Body().Stmts(), returned)
	case ast.KindMethod:
		return b.stmts(ast.Narrow[ast.Method](unit).Body().Stmts(), returned)
	case ast.KindClosure:
		return b.stmts(ast.Narrow[ast.Closure](unit).Body().Stmts(), returned)
	case ast.KindArrowFunction:
		return b.eval(ast.Narrow[ast.ArrowFunction](unit).Body(), returned)
	}
	body := ast.Narrow[ast.PropertyHook](unit).Body()
	if value, ok := ast.As[ast.Expr](body); ok {
		return b.eval(value, returned)
	}
	return b.stmt(ast.Narrow[ast.Stmt](body), returned)
}

func (b *builder) add(edges ...edge) uint32 {
	if len(b.graph.nodes) >= maxNodes {
		b.err = ErrTooLarge
		return dead
	}
	n := node{}
	for _, e := range edges {
		n.tested |= b.asked(e.fact)
	}
	return b.graph.add(n, edges...)
}

// asked gives the variables that a fact is about.
func (b *builder) asked(f fact) uint64 {
	switch f.kind {
	case nothing, writes, sets, unsets, mayWrite:
		return 0
	}
	asked := b.mentioned(f.of)
	if f.kind >= equals {
		asked |= b.mentioned(f.with)
	}
	return asked
}

func (b *builder) mentioned(of ast.NodeID) uint64 { return b.in(b.Tree.Node(of)) }

// in gives the variables that code reads.
func (v *variables) in(code ast.Node) uint64 {
	var found uint64
	ast.WalkOwnCode(code, func(n ast.Node) bool {
		if at, ok := v.read[n.ID()]; ok {
			found |= 1 << at
		}
		return true
	})
	return found
}

// writtenIn gives the variables that code sets.
func (b *builder) writtenIn(code ast.Node) uint64 {
	var found uint64
	ast.WalkOwnCode(code, func(n ast.Node) bool {
		found |= b.written[n.ID()]
		if unset, ok := ast.As[ast.Unset](n); ok {
			for _, x := range unset.Vars().All() {
				gone, _ := b.unset(x)
				found |= gone
			}
		}
		return true
	})
	return found
}

// writesOnly tells that nothing in some code sets a variable, but for the code itself.
func (v *variables) writesOnly(code ast.Node) bool {
	only := true
	ast.WalkOwnCode(code, func(n ast.Node) bool {
		only = only && (n.ID() == code.ID() || v.written[n.ID()] == 0)
		return only
	})
	return only
}

// known leads to a node with something being so of an expression. Nothing is said of one that
// both reads and writes a variable, since it may be either value that it has read.
func (b *builder) known(kind factKind, of, with ast.Expr, to uint32) uint32 {
	f := fact{kind: kind, of: of.ID()}
	written := b.writtenIn(of.Node())
	if !with.IsNil() {
		f.with = with.ID()
		written |= b.writtenIn(with.Node())
	}
	if written&b.asked(f) != 0 {
		return to
	}
	return b.add(edge{fact: f, to: to})
}

func (b *builder) either(nodes ...uint32) uint32 {
	edges := make([]edge, len(nodes))
	for i, n := range nodes {
		edges[i] = edge{to: n}
	}
	return b.add(edges...)
}

// takes leads to a node by an outcome of a branch, unless there is none or it is ruled out.
func (b *builder) takes(branch uint32, kind branches.OutcomeKind, to uint32) uint32 {
	from, end := b.Branches.Range(int(branch))
	for i := from; i < end; i++ {
		if b.Branches.Outcomes[i].Kind == kind {
			return b.takesAt(uint32(i), to)
		}
	}
	return dead
}

func (b *builder) takesAt(outcome, to uint32) uint32 {
	if _, ruledOut := slices.BinarySearch(b.without, outcome); ruledOut {
		return dead
	}
	if b.later {
		return to
	}
	return b.add(edge{outcome: outcome + 1, to: to})
}

func (b *builder) branch(at ast.NodeID, kinds ...branches.Kind) uint32 {
	branch, _ := b.index.At(at, kinds...)
	return branch
}

func (b *builder) changes(kind factKind, variables uint64, to uint32) uint32 {
	if variables == 0 {
		return to
	}
	return b.add(edge{fact: fact{kind: kind, variables: variables}, to: to})
}

// sets is the place where a node has written variables.
func (b *builder) sets(at ast.Node, to uint32) uint32 {
	of := b.written[at.ID()]
	if of == 0 {
		return to
	}
	b.placed[at.ID()] = true
	if _, value := ast.As[ast.Expr](at); !value {
		return b.changes(sets, of, to)
	}
	return b.add(edge{fact: fact{kind: writes, variables: of, of: at.ID()}, to: to})
}

func (b *builder) stmts(list ast.Nodes[ast.Stmt], next uint32) uint32 {
	for i := list.Len() - 1; i >= 0; i-- {
		next = b.stmt(list.At(i), next)
	}
	return next
}

func (b *builder) stmt(st ast.Stmt, next uint32) uint32 {
	if st.IsNil() {
		return next
	}
	switch st.Kind() {
	case ast.KindBlock:
		return b.stmts(ast.Narrow[ast.Block](st).Stmts(), next)
	case ast.KindNamespace:
		return b.stmts(ast.Narrow[ast.Namespace](st).Stmts(), next)
	case ast.KindDeclare:
		return b.stmt(ast.Narrow[ast.Declare](st).Body(), next)
	case ast.KindIf:
		return b.ifStmt(ast.Narrow[ast.If](st), next)
	case ast.KindWhile:
		n := ast.Narrow[ast.While](st)
		return b.loop(loop{branch: b.branch(st.ID(), branches.KindWhile), at: st.Node(), cond: n.Cond(), body: n.Body()}, next)
	case ast.KindFor:
		return b.forStmt(ast.Narrow[ast.For](st), next)
	case ast.KindDoWhile:
		return b.doWhile(ast.Narrow[ast.DoWhile](st), next)
	case ast.KindForeach:
		return b.foreach(ast.Narrow[ast.Foreach](st), next)
	case ast.KindSwitch:
		return b.switchStmt(ast.Narrow[ast.Switch](st), next)
	case ast.KindTry:
		return b.try(ast.Narrow[ast.Try](st), next)
	case ast.KindReturn:
		return b.eval(ast.Narrow[ast.Return](st).Value(), b.leaving(0, returned))
	case ast.KindBreak:
		return b.jump(ast.Narrow[ast.Break](st).Levels(), func(a around) uint32 { return a.broken })
	case ast.KindContinue:
		return b.jump(ast.Narrow[ast.Continue](st).Levels(), func(a around) uint32 { return a.resumed })
	case ast.KindGoto:
		b.err = ErrGoto
		return dead
	case ast.KindUnset:
		for _, x := range ast.Narrow[ast.Unset](st).Vars().All() {
			gone, whole := b.unset(x)
			if whole {
				b.gone |= gone
				next = b.changes(unsets, gone, next)
			} else {
				next = b.changes(mayWrite, gone, next)
			}
		}
		return b.parts(st.Node(), next)
	case ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl, ast.KindConst, ast.KindUse:
		return next
	}
	return b.parts(st.Node(), next)
}

// leaving runs the finally blocks between here and what is at a depth of those around.
func (b *builder) leaving(depth int, to uint32) uint32 {
	inner := b.around
	for i := depth; i < len(inner); i++ {
		if a := inner[i]; !a.finally.IsNil() {
			b.around = inner[:i]
			to = b.takes(a.branch, branches.Finally, b.stmts(a.finally.Stmts(), to))
		}
	}
	b.around = inner
	return to
}

func (b *builder) jump(levels ast.Expr, target func(around) uint32) uint32 {
	depth := 1
	if !levels.IsNil() {
		depth, _ = strconv.Atoi(levels.Span().Text(b.Text))
	}
	for i, a := range slices.Backward(b.around) {
		if !a.finally.IsNil() {
			continue
		}
		if depth--; depth == 0 {
			return b.leaving(i+1, target(a))
		}
	}
	return dead
}

func (b *builder) inside(a around, draw func() uint32) uint32 {
	b.around = append(b.around, a)
	start := draw()
	b.around = b.around[:len(b.around)-1]
	return start
}

func (b *builder) ifStmt(n ast.If, next uint32) uint32 {
	otherwise := b.stmt(n.Else(), next)
	others := n.ElseIfs()
	for i := others.Len() - 1; i >= 0; i-- {
		other := others.At(i)
		otherwise = b.decides(b.branch(other.ID(), branches.KindElseIf), other.Cond(), b.stmt(other.Body(), next), otherwise)
	}
	return b.decides(b.branch(n.ID(), branches.KindIf), n.Cond(), b.stmt(n.Then(), next), otherwise)
}

func (b *builder) decides(branch uint32, cond ast.Expr, then, otherwise uint32) uint32 {
	return b.test(cond, b.takes(branch, branches.IfTrue, then), b.takes(branch, branches.IfFalse, otherwise))
}

// loop is one that tests before it runs. Of a foreach the test is whether there is an item.
type loop struct {
	at     ast.Node
	branch uint32
	cond   ast.Expr
	step   ast.Nodes[ast.Expr]
	body   ast.Stmt
}

func (b *builder) loop(l loop, next uint32) uint32 {
	return b.tests(l, b.takes(l.branch, branches.LoopBack, b.runs(l, next)), b.takes(l.branch, branches.LoopZero, next))
}

// runs draws a loop from its first run on.
func (b *builder) runs(l loop, next uint32) uint32 {
	exit := b.takes(l.branch, branches.LoopExit, next)
	again := b.takes(l.branch, branches.LoopAgain, b.rest(l, exit, next))
	return b.run(l, b.tests(l, again, exit), next)
}

func (b *builder) tests(l loop, more, over uint32) uint32 {
	switch {
	case l.at.Kind() == ast.KindForeach:
		return b.either(more, over)
	case l.cond.IsNil():
		return more
	}
	return b.test(l.cond, more, over)
}

func (b *builder) run(l loop, after, next uint32) uint32 {
	resumed := b.exprs(l.step, after)
	start := b.inside(around{broken: next, resumed: resumed}, func() uint32 { return b.stmt(l.body, resumed) })
	if each, ok := ast.As[ast.Foreach](l.at); ok {
		start = b.sets(l.at, b.eval(each.Key(), b.eval(each.Value(), start)))
	}
	return start
}

// rest are the runs of a loop after the first, of which only the last one matters: it finds in
// the variables that the loop writes whatever one before it left.
func (b *builder) rest(l loop, exit, next uint32) uint32 {
	later := b.later
	b.later = true
	if exit != dead {
		exit = next
	}
	start := b.changes(mayWrite, b.writtenIn(l.at), b.run(l, b.tests(l, dead, exit), next))
	b.later = later
	return start
}

func (b *builder) forStmt(n ast.For, next uint32) uint32 {
	l := loop{at: n.Node(), branch: b.branch(n.ID(), branches.KindFor), step: n.Loop(), body: n.Body()}
	if last := n.Cond().Len() - 1; last >= 0 {
		l.cond = n.Cond().At(last)
	}
	return b.exprs(n.Init(), b.loop(l, next))
}

func (b *builder) doWhile(n ast.DoWhile, next uint32) uint32 {
	l := loop{at: n.Node(), branch: b.branch(n.ID(), branches.KindDoWhile), cond: n.Cond(), body: n.Body()}
	return b.runs(l, next)
}

func (b *builder) foreach(n ast.Foreach, next uint32) uint32 {
	l := loop{at: n.Node(), branch: b.branch(n.ID(), branches.KindForeach), body: n.Body()}
	some := b.takes(l.branch, branches.LoopBack, b.runs(l, next))
	zero := b.takes(l.branch, branches.LoopZero, next)
	return b.eval(n.Subject(), b.either(b.known(hasItems, n.Subject(), ast.Expr{}, some), b.known(hasNone, n.Subject(), ast.Expr{}, zero)))
}

func (b *builder) switchStmt(n ast.Switch, next uint32) uint32 {
	branch, cases := b.branch(n.ID(), branches.KindSwitch), n.Cases()
	entries := make([]uint32, cases.Len())
	b.inside(around{broken: next, resumed: next}, func() uint32 {
		after := next
		for i := cases.Len() - 1; i >= 0; i-- {
			after = b.stmts(cases.At(i).Stmts(), after)
			entries[i] = after
		}
		return after
	})
	otherwise := next
	for i, one := range cases.All() {
		if one.Cond().IsNil() {
			otherwise = entries[i]
		}
	}
	untaken := b.takes(branch, branches.SwitchDefault, otherwise)
	steady := b.steady(n.Subject(), n.Node())
	for i := cases.Len() - 1; i >= 0; i-- {
		if cond := cases.At(i).Cond(); !cond.IsNil() {
			taken := b.takesAt(b.Branches.CaseAt(branch, cases.At(i).Span().Start), entries[i])
			untaken = b.compares(cond, n.Subject(), steady, [2]factKind{matches, mismatches}, taken, untaken)
		}
	}
	return b.eval(n.Subject(), untaken)
}

// steady tells that none of the conditions of a match or a switch writes what the subject is of.
func (b *builder) steady(subject ast.Expr, of ast.Node) bool {
	read := b.mentioned(subject.ID())
	if read == 0 {
		return true
	}
	var written uint64
	visit := func(cond ast.Expr) { written |= b.writtenIn(cond.Node()) }
	if m, ok := ast.As[ast.Match](of); ok {
		for _, arm := range m.Arms().All() {
			for _, cond := range arm.Conds().All() {
				visit(cond)
			}
		}
	} else {
		for _, one := range ast.Narrow[ast.Switch](of).Cases().All() {
			if !one.Cond().IsNil() {
				visit(one.Cond())
			}
		}
	}
	return read&written == 0
}

func (b *builder) compares(cond, subject ast.Expr, steady bool, by [2]factKind, taken, untaken uint32) uint32 {
	if !steady {
		return b.eval(cond, b.either(taken, untaken))
	}
	return b.eval(cond, b.either(b.known(by[0], subject, cond, taken), b.known(by[1], subject, cond, untaken)))
}

func (b *builder) match(n ast.Match, next uint32) uint32 {
	branch, arms := b.branch(n.ID(), branches.KindMatch), n.Arms()
	first, _ := b.Branches.Range(int(branch))
	untaken := b.takes(branch, branches.MatchNoArm, left)
	taken := make([]uint32, arms.Len())
	for i, arm := range arms.All() {
		taken[i] = b.takesAt(uint32(first+i), b.eval(arm.Body(), next))
		if arm.Conds().Len() == 0 {
			untaken = taken[i]
		}
	}
	steady := b.steady(n.Subject(), n.Node())
	for i := arms.Len() - 1; i >= 0; i-- {
		conds := arms.At(i).Conds()
		for j := conds.Len() - 1; j >= 0; j-- {
			untaken = b.compares(conds.At(j), n.Subject(), steady, [2]factKind{equals, differs}, taken[i], untaken)
		}
	}
	return b.eval(n.Subject(), untaken)
}

func (b *builder) try(n ast.Try, next uint32) uint32 {
	after := next
	draw := func() uint32 {
		for _, c := range n.Catches().All() {
			body := b.sets(c.Node(), b.stmts(c.Body().Stmts(), after))
			branch := b.branch(c.ID(), branches.KindCatch)
			from, to := b.Branches.Range(int(branch))
			for i := from; i < to; i++ {
				b.start(b.takesAt(uint32(i), body))
			}
		}
		return b.stmts(n.Body().Stmts(), after)
	}
	finally := n.Finally()
	if finally.IsNil() {
		return draw()
	}
	branch := b.branch(n.ID(), branches.KindFinally)
	after = b.takes(branch, branches.Finally, b.stmts(finally.Stmts(), next))
	b.start(b.takes(branch, branches.FinallyException, b.stmts(finally.Stmts(), left)))
	return b.inside(around{finally: finally, branch: branch}, draw)
}

// start notes where a path may begin besides the start of the unit.
func (b *builder) start(at uint32) {
	if !b.later && at != dead {
		b.graph.starts = append(b.graph.starts, at)
	}
}

func (b *builder) exprs(list ast.Nodes[ast.Expr], next uint32) uint32 {
	for i := list.Len() - 1; i >= 0; i-- {
		next = b.eval(list.At(i), next)
	}
	return next
}

// parts draws what is directly in a node, in the order of the source.
func (b *builder) parts(of ast.Node, next uint32) uint32 {
	var inner [8]ast.Node
	nodes := inner[:0]
	ast.Children(of, func(n ast.Node) { nodes = append(nodes, n) })
	for _, n := range slices.Backward(nodes) {
		next = b.part(n, next)
	}
	return next
}

func (b *builder) part(n ast.Node, next uint32) uint32 {
	if x, ok := ast.As[ast.Expr](n); ok {
		return b.eval(x, next)
	}
	switch n.Kind() {
	case ast.KindClassDecl, ast.KindAttributeGroup:
		return next
	}
	return b.parts(n, b.sets(n, next))
}

// eval draws an expression whose value is not tested.
func (b *builder) eval(x ast.Expr, next uint32) uint32 {
	if x.IsNil() {
		return next
	}
	if native := b.Result.NativeTypeOf(x.ID()); !native.IsNil() && native.Kind() == types.KindNever {
		next = left
	}
	next = b.sets(x.Node(), next)
	return b.chain(x, next, next)
}

// chain draws an expression, of which a ?-> on null leaves out the rest.
func (b *builder) chain(x ast.Expr, next, null uint32) uint32 {
	switch x.Kind() {
	case ast.KindVariable, ast.KindLiteral, ast.KindConstFetch, ast.KindClosure, ast.KindArrowFunction:
		return next
	case ast.KindThrow:
		return b.eval(ast.Narrow[ast.Throw](x).Operand(), left)
	case ast.KindExit:
		return b.parts(x.Node(), left)
	case ast.KindTernary:
		return b.ternary(ast.Narrow[ast.Ternary](x), next)
	case ast.KindMatch:
		return b.match(ast.Narrow[ast.Match](x), next)
	case ast.KindBinary:
		return b.binary(ast.Narrow[ast.Binary](x), next)
	case ast.KindIsset:
		return b.isset(ast.Narrow[ast.Isset](x), next, next)
	case ast.KindAssign:
		return b.assign(ast.Narrow[ast.Assign](x), next)
	case ast.KindPropertyFetch:
		n := ast.Narrow[ast.PropertyFetch](x)
		rest := b.eval(n.Name(), next)
		return b.on(n.Object(), n.Nullsafe(), b.nullsafe(x, n.Nullsafe(), branches.KindNullsafeProperty), rest, null)
	case ast.KindMethodCall:
		n := ast.Narrow[ast.MethodCall](x)
		rest := b.eval(n.Name(), b.args(n.Args(), next))
		return b.on(n.Object(), n.Nullsafe(), b.nullsafe(x, n.Nullsafe(), branches.KindNullsafeMethodCall), rest, null)
	case ast.KindArrayDimFetch:
		n := ast.Narrow[ast.ArrayDimFetch](x)
		return b.on(n.Array(), false, 0, b.eval(n.Dim(), next), null)
	case ast.KindCall:
		n := ast.Narrow[ast.Call](x)
		return b.eval(n.Callee(), b.args(n.Args(), next))
	case ast.KindStaticCall:
		n := ast.Narrow[ast.StaticCall](x)
		return b.eval(n.Class(), b.eval(n.Name(), b.args(n.Args(), next)))
	case ast.KindNew:
		n := ast.Narrow[ast.New](x)
		return b.eval(n.Class(), b.args(n.Args(), next))
	}
	return b.parts(x.Node(), next)
}

func (b *builder) nullsafe(x ast.Expr, is bool, kind branches.Kind) uint32 {
	if !is {
		return 0
	}
	return b.branch(x.ID(), kind)
}

// on draws the object of a fetch or a call, and then the rest of it.
func (b *builder) on(object ast.Expr, nullsafe bool, branch, rest, null uint32) uint32 {
	if nullsafe {
		rest = b.either(
			b.known(isSet, object, ast.Expr{}, b.takes(branch, branches.NullsafeValue, rest)),
			b.known(isUnset, object, ast.Expr{}, b.takes(branch, branches.NullsafeNull, null)),
		)
	}
	return b.chain(object, b.sets(object.Node(), rest), null)
}

// args draws the arguments of a call, which writes to those that it takes by reference.
func (b *builder) args(list ast.ArgList, next uint32) uint32 {
	args := list.Args()
	for _, arg := range args.All() {
		next = b.sets(arg.Node(), next)
	}
	for i := args.Len() - 1; i >= 0; i-- {
		next = b.eval(args.At(i).Value(), next)
	}
	return next
}

func (b *builder) assign(n ast.Assign, next uint32) uint32 {
	target := n.Target()
	switch {
	case n.Op() == token.CoalesceEqual:
		branch := b.branch(n.ID(), branches.KindCoalesceAssign)
		assigned := b.eval(n.Value(), b.sets(target.Node(), next))
		return b.present(target, b.takes(branch, branches.CoalesceValue, next), b.takes(branch, branches.CoalesceFallback, assigned))
	case target.Kind() == ast.KindList || target.Kind() == ast.KindArray:
		return b.eval(n.Value(), b.eval(target, next))
	}
	return b.chain(target, b.eval(n.Value(), b.sets(target.Node(), next)), dead)
}

func (b *builder) ternary(n ast.Ternary, next uint32) uint32 {
	if n.Then().IsNil() {
		branch := b.branch(n.ID(), branches.KindShortTernary)
		return b.test(n.Cond(), b.takes(branch, branches.TernaryValue, next), b.takes(branch, branches.TernaryFallback, b.eval(n.Else(), next)))
	}
	return b.decides(b.branch(n.ID(), branches.KindTernary), n.Cond(), b.eval(n.Then(), next), b.eval(n.Else(), next))
}

func (b *builder) binary(n ast.Binary, next uint32) uint32 {
	switch n.Op().Connective() {
	case token.BooleanAnd, token.BooleanOr:
		return b.connects(n, next, next, func(right ast.Expr) uint32 { return b.eval(right, next) })
	}
	if n.Op() != token.Coalesce {
		return b.parts(n.Node(), next)
	}
	branch := b.branch(n.ID(), branches.KindCoalesce)
	return b.present(n.Left(), b.takes(branch, branches.CoalesceValue, next), b.takes(branch, branches.CoalesceFallback, b.eval(n.Right(), next)))
}

// connects draws && and ||, given where to go when it holds and when it does not, and how the right
// side goes on.
func (b *builder) connects(n ast.Binary, yes, no uint32, right func(ast.Expr) uint32) uint32 {
	branch := b.branch(n.ID(), branches.KindAnd, branches.KindOr, branches.KindLogicalAnd, branches.KindLogicalOr)
	evaluated := b.takes(branch, branches.Evaluate, right(n.Right()))
	if n.Op().Connective() == token.BooleanAnd {
		return b.test(n.Left(), evaluated, b.takes(branch, branches.ShortCircuit, no))
	}
	return b.test(n.Left(), b.takes(branch, branches.ShortCircuit, yes), evaluated)
}

// present draws an expression that is asked whether it is there and not null.
func (b *builder) present(x ast.Expr, yes, no uint32) uint32 {
	decided := b.either(b.known(isSet, x, ast.Expr{}, yes), b.known(isUnset, x, ast.Expr{}, no))
	return b.chain(x, b.sets(x.Node(), decided), no)
}

// isset draws the variables of an isset as PHP asks for them, like a && b && c: where one is absent,
// each && that is left goes on without its right side.
func (b *builder) isset(n ast.Isset, yes, no uint32) uint32 {
	vars := n.Vars()
	next := b.present(vars.At(vars.Len()-1), yes, no)
	for i := vars.Len() - 2; i >= 0; i-- {
		branch := b.branch(vars.At(i).ID(), branches.KindIsset)
		no = b.takes(branch, branches.ShortCircuit, no)
		next = b.present(vars.At(i), b.takes(branch, branches.Evaluate, next), no)
	}
	return next
}

// test draws a condition, given where to go when it holds and when it does not.
func (b *builder) test(x ast.Expr, yes, no uint32) uint32 {
	if b.written[x.ID()] == 0 {
		switch x.Kind() {
		case ast.KindUnary:
			if n := ast.Narrow[ast.Unary](x); n.Op() == token.Bang {
				return b.test(n.Operand(), no, yes)
			}
		case ast.KindBinary:
			n := ast.Narrow[ast.Binary](x)
			switch n.Op().Connective() {
			case token.BooleanAnd, token.BooleanOr:
				return b.connects(n, yes, no, func(right ast.Expr) uint32 { return b.test(right, yes, no) })
			}
		case ast.KindIsset:
			return b.isset(ast.Narrow[ast.Isset](x), yes, no)
		}
	}
	return b.eval(x, b.either(b.known(holds, x, ast.Expr{}, yes), b.known(holdsNot, x, ast.Expr{}, no)))
}

func each(variables uint64, visit func(int)) {
	for ; variables != 0; variables &= variables - 1 {
		visit(bits.TrailingZeros64(variables))
	}
}
