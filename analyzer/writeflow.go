package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type flowKind uint8

const (
	flowSequence flowKind = iota
	flowChoice
	flowLoop
	flowRepeat
	flowSwitch
	flowDefault
	flowTry
	flowArrow
	flowRead
	flowReadAll
	flowWrite
	flowDiscard
	flowReturn
	flowBreak
	flowContinue
	flowThrow
	flowStop
	flowDoubt
	flowDoubtName
)

const rootFlow = 0

type flowNode struct {
	kind flowKind
	name uint32
	slot uint32
	last uint32
	prev uint32
}

const (
	slotDoubt uint32 = iota
	slotContainer
	slotUnknown
	firstOffsetSlot
)

const slotWhole = slotDoubt

type writtenName struct {
	name    string
	slots   uint32
	base    uint32
	writes  uint32
	read    bool
	escaped bool
}

func (n writtenName) ignored() bool { return strings.HasPrefix(n.name, ignoredPrefix) }

type nameOffset struct {
	name uint32
	key  types.Type
}

type variableWrite struct {
	name        uint32
	slot        uint32
	next        uint32
	at          ast.Span
	assigns     bool
	replaces    bool
	observed    bool
	overwritten bool
	doubtful    bool
}

type writeFlow struct {
	a       *Analyzer
	nodes   []flowNode
	names   []writtenName
	writes  []variableWrite
	index   map[string]uint32
	offsets map[nameOffset]uint32
	at      uint32
	opaque  bool
	sets    []uint64
	width   int
	markers uint32
	targets []loopTarget
}

func (w *writeFlow) reset(a *Analyzer) {
	if w.index == nil {
		w.index, w.offsets = map[string]uint32{}, map[nameOffset]uint32{}
	}
	clear(w.index)
	clear(w.offsets)
	w.a, w.at, w.opaque = a, rootFlow, false
	w.nodes, w.names, w.writes = append(w.nodes[:0], flowNode{kind: flowSequence}), w.names[:0], w.writes[:0]
	w.sets, w.targets = w.sets[:0], w.targets[:0]
}

func (w *writeFlow) src() string { return w.a.src.Text }

func (w *writeFlow) add(n flowNode) uint32 {
	id := uint32(len(w.nodes))
	n.prev = w.nodes[w.at].last
	w.nodes[w.at].last = id
	w.nodes = append(w.nodes, n)
	return id
}

func (w *writeFlow) in(kind flowKind, build func()) {
	outer := w.at
	w.at = w.add(flowNode{kind: kind})
	build()
	w.at = outer
}

func (w *writeFlow) optional(build func()) {
	w.in(flowChoice, func() {
		w.in(flowSequence, build)
		w.add(flowNode{kind: flowSequence})
	})
}

func (w *writeFlow) named(name string) (uint32, bool) {
	if name == token.TextThis || superglobals[name] {
		return 0, false
	}
	i, ok := w.index[name]
	if !ok {
		i = uint32(len(w.names))
		w.index[name] = i
		w.names = append(w.names, writtenName{name: name, slots: firstOffsetSlot})
	}
	return i, true
}

func (w *writeFlow) offset(name uint32, dim ast.Expr) uint32 {
	key, ok := w.a.literalOffset(dim)
	if !ok {
		return slotUnknown
	}
	at := nameOffset{name: name, key: key}
	slot, ok := w.offsets[at]
	if !ok {
		slot = w.names[name].slots
		w.names[name].slots++
		w.offsets[at] = slot
	}
	return slot
}

func (w *writeFlow) read(v ast.Variable, slot func(name uint32) uint32) {
	name, ok := w.named(ast.VariableName(w.src(), v))
	if !ok {
		return
	}
	w.names[name].read = true
	w.add(flowNode{kind: flowRead, name: name, slot: slot(name)})
}

func wholeSlot(uint32) uint32 { return slotWhole }

func containerSlot(uint32) uint32 { return slotContainer }

func (w *writeFlow) escape(e ast.Expr) {
	if v, ok := dimRoot(e); ok {
		if name, ok := w.named(ast.VariableName(w.src(), v)); ok {
			w.names[name].escaped = true
		}
	}
}

func (w *writeFlow) head(h bodyHead) {
	for _, p := range h.params.All() {
		if p.ByRef() || p.Modifiers().Len() > 0 {
			w.escape(p.Var().Expr())
		}
	}
	for _, use := range h.uses.All() {
		if use.ByRef() {
			w.escape(use.Var().Expr())
		}
	}
}

func (w *writeFlow) block(b ast.Block) {
	if !b.IsNil() {
		w.stmts(b.Stmts())
	}
}

func (w *writeFlow) stmts(list ast.Nodes[ast.Stmt]) {
	for _, st := range list.All() {
		w.stmt(st)
		if !slices.Contains(w.a.flow.notes.ended.current(), st.ID()) {
			continue
		}
		if e, ok := ast.As[ast.ExprStmt](st); ok {
			if ends(e.Expr()) || e.Expr().Kind() == ast.KindNew {
				w.add(flowNode{kind: flowStop})
			} else {
				w.add(flowNode{kind: flowDoubt})
			}
		}
		return
	}
}

func (w *writeFlow) body(st ast.Stmt) {
	if b, ok := ast.As[ast.Block](st); ok {
		w.block(b)
		return
	}
	if !st.IsNil() {
		w.stmt(st)
	}
}

func (w *writeFlow) stmt(st ast.Stmt) {
	switch st.Kind() {
	case ast.KindGoto, ast.KindLabel, ast.KindBadStmt:
		w.opaque = true
	case ast.KindFunctionDecl:
	case ast.KindBlock:
		w.optional(func() { w.block(ast.Narrow[ast.Block](st)) })
	case ast.KindIf:
		w.ifStmt(ast.Narrow[ast.If](st))
	case ast.KindWhile:
		loop := ast.Narrow[ast.While](st)
		w.loop(flowLoop, func() { w.expr(loop.Cond()) }, func() { w.body(loop.Body()) }, func() {})
	case ast.KindDoWhile:
		loop := ast.Narrow[ast.DoWhile](st)
		w.loop(flowRepeat, func() {}, func() { w.body(loop.Body()) }, func() { w.expr(loop.Cond()) })
	case ast.KindFor:
		loop := ast.Narrow[ast.For](st)
		w.exprs(loop.Init())
		w.loop(flowLoop, func() { w.exprs(loop.Cond()) }, func() { w.body(loop.Body()) }, func() { w.exprs(loop.Loop()) })
	case ast.KindForeach:
		w.foreach(ast.Narrow[ast.Foreach](st))
	case ast.KindSwitch:
		w.switchStmt(ast.Narrow[ast.Switch](st))
	case ast.KindTry:
		w.try(ast.Narrow[ast.Try](st))
	case ast.KindReturn:
		w.returnStmt(ast.Narrow[ast.Return](st).Value())
	case ast.KindBreak:
		w.jump(flowBreak, ast.Narrow[ast.Break](st).Levels())
	case ast.KindContinue:
		w.jump(flowContinue, ast.Narrow[ast.Continue](st).Levels())
	case ast.KindGlobal:
		for _, v := range ast.Narrow[ast.Global](st).Vars().All() {
			w.escape(v)
			w.target(v, false)
		}
	case ast.KindStatic:
		for _, v := range ast.Narrow[ast.Static](st).Vars().All() {
			w.expr(v.Default())
			w.escape(v.Var().Expr())
		}
	case ast.KindUnset:
		for _, v := range ast.Narrow[ast.Unset](st).Vars().All() {
			w.unset(v)
		}
	default:
		w.node(st.Node())
	}
}

func (w *writeFlow) ifStmt(i ast.If) {
	w.expr(i.Cond())
	w.in(flowChoice, func() {
		w.in(flowSequence, func() { w.body(i.Then()) })
		w.in(flowSequence, func() { w.elseIf(i, 0) })
	})
}

func (w *writeFlow) elseIf(i ast.If, at int) {
	if at == i.ElseIfs().Len() {
		w.body(i.Else())
		return
	}
	branch := i.ElseIfs().At(at)
	w.expr(branch.Cond())
	w.in(flowChoice, func() {
		w.in(flowSequence, func() { w.body(branch.Body()) })
		w.in(flowSequence, func() { w.elseIf(i, at+1) })
	})
}

func (w *writeFlow) loop(kind flowKind, cond, body, update func()) {
	w.in(kind, func() {
		w.in(flowSequence, cond)
		w.in(flowSequence, body)
		w.in(flowSequence, update)
	})
}

func (w *writeFlow) foreach(f ast.Foreach) {
	w.expr(f.Subject())
	if f.ByRef() {
		w.escape(f.Subject())
	}
	w.loop(flowLoop, func() {}, func() {
		for _, target := range [...]ast.Expr{f.Key(), f.Value()} {
			if !target.IsNil() {
				w.target(target, false)
				w.write(target, false)
			}
		}
		if f.ByRef() {
			w.escape(f.Value())
		}
		w.body(f.Body())
	}, func() {})
}

func (w *writeFlow) switchStmt(sw ast.Switch) {
	w.in(flowSwitch, func() {
		w.in(flowSequence, func() { w.expr(sw.Subject()) })
		for _, c := range sw.Cases().All() {
			kind := flowSequence
			if c.Cond().IsNil() {
				kind = flowDefault
			}
			w.in(kind, func() { w.expr(c.Cond()) })
			w.in(flowSequence, func() { w.stmts(c.Stmts()) })
		}
	})
}

func (w *writeFlow) try(t ast.Try) {
	w.in(flowTry, func() {
		w.in(flowSequence, func() { w.block(t.Body()) })
		for _, c := range t.Catches().All() {
			w.in(flowSequence, func() {
				if !c.Var().IsNil() {
					w.write(c.Var().Expr(), false)
				}
				w.block(c.Body())
			})
		}
		w.in(flowSequence, func() { w.block(t.Finally()) })
	})
}

func (w *writeFlow) returnStmt(value ast.Expr) {
	w.expr(value)
	if w.a.fn.head.returnsRef && !value.IsNil() {
		w.escape(value)
	}
	w.add(flowNode{kind: flowReturn})
}

func (w *writeFlow) jump(kind flowKind, levels ast.Expr) {
	depth := uint32(1)
	if lit, ok := ast.As[ast.Literal](levels); ok {
		if t := codex.LiteralType(w.a.arena, lit, w.src()); isIntLit(t) && t.IntValue() > 0 {
			depth = uint32(t.IntValue())
		}
	}
	w.add(flowNode{kind: kind, slot: depth})
}

func (w *writeFlow) unset(target ast.Expr) {
	v, ok := dimRoot(target)
	if !ok {
		w.target(target, false)
		return
	}
	name, tracked := w.named(ast.VariableName(w.src(), v))
	if target.Kind() != ast.KindVariable {
		w.target(target, true)
		return
	}
	if tracked {
		w.add(flowNode{kind: flowRead, name: name, slot: slotWhole})
		w.add(flowNode{kind: flowDiscard, name: name})
	}
}

func (w *writeFlow) exprs(list ast.Nodes[ast.Expr]) {
	for _, e := range list.All() {
		w.expr(e)
	}
}

func (w *writeFlow) node(n ast.Node) {
	switch n.Kind() {
	case ast.KindClassDecl, ast.KindFunctionDecl:
		return
	case ast.KindArrayItem:
		if item := ast.Narrow[ast.ArrayItem](n); item.ByRef() {
			w.escape(item.Value())
		}
	}
	if e, ok := ast.As[ast.Expr](n); ok {
		w.expr(e)
		return
	}
	if !isDeclaration(n) {
		ast.Children(n, w.node)
	}
}

func (w *writeFlow) expr(e ast.Expr) {
	if e.IsNil() {
		return
	}
	if operand, _, ok := stepped(e); ok {
		w.expr(operand)
		w.write(operand, false)
		return
	}
	switch e.Kind() {
	case ast.KindVariable:
		w.read(ast.Narrow[ast.Variable](e), wholeSlot)
	case ast.KindVariableVariable, ast.KindBadExpr:
		w.opaque = true
	case ast.KindArrayDimFetch:
		w.dim(ast.Narrow[ast.ArrayDimFetch](e))
	case ast.KindAssign:
		w.assign(ast.Narrow[ast.Assign](e))
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](e)
		w.expr(b.Left())
		if b.Op() == token.Coalesce || logical(b.Op()) {
			w.optional(func() { w.expr(b.Right()) })
		} else {
			w.expr(b.Right())
		}
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](e)
		w.expr(t.Cond())
		w.in(flowChoice, func() {
			w.in(flowSequence, func() { w.expr(t.Then()) })
			w.in(flowSequence, func() { w.expr(t.Else()) })
		})
	case ast.KindMatch:
		m := ast.Narrow[ast.Match](e)
		w.expr(m.Subject())
		w.match(m, 0, 0)
	case ast.KindCall:
		w.call(ast.Narrow[ast.Call](e))
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](e)
		w.expr(m.Object())
		w.optional(func() {
			w.expr(m.Name())
			w.node(m.Args().Node())
		})
	case ast.KindStaticPropertyFetch:
		f := ast.Narrow[ast.StaticPropertyFetch](e)
		w.expr(f.Class())
		if v, ok := ast.As[ast.VariableVariable](f.Name()); ok {
			w.expr(v.Name())
		}
	case ast.KindNew:
		n := ast.Narrow[ast.New](e)
		w.expr(n.Class())
		w.node(codex.ConstructorArgs(n).Node())
	case ast.KindClosure:
		for _, use := range ast.Narrow[ast.Closure](e).Uses().All() {
			if use.ByRef() {
				w.escape(use.Var().Expr())
			} else {
				w.read(use.Var(), wholeSlot)
			}
		}
	case ast.KindArrowFunction:
		w.arrow(ast.Narrow[ast.ArrowFunction](e))
	case ast.KindInclude, ast.KindEval:
		ast.Children(e.Node(), w.node)
		w.add(flowNode{kind: flowReadAll})
	case ast.KindExit:
		ast.Children(e.Node(), w.node)
		w.add(flowNode{kind: flowStop})
	case ast.KindThrow:
		ast.Children(e.Node(), w.node)
		w.add(flowNode{kind: flowThrow})
	default:
		ast.Children(e.Node(), w.node)
	}
}

func (w *writeFlow) dim(d ast.ArrayDimFetch) {
	v, ok := ast.As[ast.Variable](d.Array())
	if !ok {
		w.expr(d.Array())
		w.optional(func() { w.expr(d.Dim()) })
		return
	}
	w.read(v, containerSlot)
	w.expr(d.Dim())
	w.read(v, func(name uint32) uint32 { return w.readOffset(name, d.Dim()) })
}

func (w *writeFlow) readOffset(name uint32, dim ast.Expr) uint32 {
	if slot := w.offset(name, dim); slot != slotUnknown {
		return slot
	}
	return slotWhole
}

func (w *writeFlow) call(c ast.Call) {
	w.expr(c.Callee())
	w.node(c.Args().Node())
	switch {
	case w.a.callsNamed(c, token.TextExtract), w.a.callsNamed(c, functionGetDefinedVars):
		w.add(flowNode{kind: flowReadAll})
	case w.a.callsNamed(c, functionCompact):
		for _, arg := range c.Args().Args().All() {
			w.compacted(arg.Value())
		}
	}
}

func (w *writeFlow) compacted(e ast.Expr) {
	switch e.Kind() {
	case ast.KindLiteral:
		t := codex.LiteralType(w.a.arena, ast.Narrow[ast.Literal](e), w.src())
		if t.Kind() != types.KindStringLit {
			break
		}
		if name, ok := w.named(t.Literal()); ok {
			w.names[name].read = true
			w.add(flowNode{kind: flowRead, name: name, slot: slotWhole})
		}
		return
	case ast.KindArray:
		for _, item := range ast.Narrow[ast.Array](e).Items().All() {
			if item.IsNil() || item.Unpack() {
				w.opaque = true
				return
			}
			w.compacted(item.Value())
		}
		return
	}
	w.opaque = true
}

func (w *writeFlow) match(m ast.Match, arm, cond int) {
	for arm < m.Arms().Len() && cond == m.Arms().At(arm).Conds().Len() {
		arm, cond = arm+1, 0
	}
	if arm == m.Arms().Len() {
		for _, fallback := range m.Arms().All() {
			if fallback.Conds().Len() == 0 {
				w.expr(fallback.Body())
				return
			}
		}
		w.add(flowNode{kind: flowThrow})
		return
	}
	current := m.Arms().At(arm)
	w.expr(current.Conds().At(cond))
	w.in(flowChoice, func() {
		w.in(flowSequence, func() { w.expr(current.Body()) })
		w.in(flowSequence, func() { w.match(m, arm, cond+1) })
	})
}

func (w *writeFlow) arrow(f ast.ArrowFunction) {
	w.in(flowArrow, func() {
		w.in(flowSequence, func() { w.expr(f.Body()) })
		for _, p := range f.Params().All() {
			if p.ByRef() {
				w.read(p.Var(), wholeSlot)
			} else if name, ok := w.named(ast.VariableName(w.src(), p.Var())); ok {
				w.add(flowNode{kind: flowDiscard, name: name})
			}
		}
	})
}

func (w *writeFlow) assign(as ast.Assign) {
	target := as.Target()
	compound := as.Op() != token.Equals
	w.target(target, compound)
	value := func() {
		w.expr(as.Value())
		w.write(target, true)
	}
	if as.Op() == token.CoalesceEqual {
		w.optional(value)
	} else {
		value()
	}
	if as.ByRef() {
		w.escape(target)
		w.escape(as.Value())
	}
}

func (w *writeFlow) target(e ast.Expr, read bool) {
	switch e.Kind() {
	case ast.KindVariable:
		if read {
			w.read(ast.Narrow[ast.Variable](e), wholeSlot)
		}
	case ast.KindArray, ast.KindList:
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](e)
		v, ok := ast.As[ast.Variable](d.Array())
		switch {
		case !ok:
			w.target(d.Array(), true)
		case read:
			w.read(v, func(name uint32) uint32 { return w.readOffset(name, d.Dim()) })
		default:
			w.read(v, containerSlot)
		}
		w.expr(d.Dim())
	default:
		w.expr(e)
	}
}

func (w *writeFlow) write(target ast.Expr, assigns bool) {
	switch target.Kind() {
	case ast.KindArray:
		w.items(ast.Narrow[ast.Array](target).Items())
		return
	case ast.KindList:
		w.items(ast.Narrow[ast.List](target).Items())
		return
	case ast.KindVariable, ast.KindArrayDimFetch:
	default:
		return
	}
	v, ok := dimRoot(target)
	if !ok {
		return
	}
	name, ok := w.named(ast.VariableName(w.src(), v))
	if !ok {
		return
	}
	slot, replaces := slotWhole, true
	if target.Kind() == ast.KindArrayDimFetch {
		if !slices.Contains(w.a.flow.notes.arrays.current(), target.ID()) {
			w.add(flowNode{kind: flowDoubtName, name: name})
			return
		}
		first := ast.Narrow[ast.ArrayDimFetch](target)
		for first.Array().Kind() == ast.KindArrayDimFetch {
			first, replaces = ast.Narrow[ast.ArrayDimFetch](first.Array()), false
		}
		slot = w.offset(name, first.Dim())
		if slot == slotUnknown && !first.Dim().IsNil() {
			assigns = false
			w.add(flowNode{kind: flowDoubtName, name: name})
		}
		replaces = replaces && slot != slotUnknown
	}
	id := uint32(len(w.writes))
	w.writes = append(w.writes, variableWrite{name: name, slot: slot, next: w.names[name].writes, at: target.Span(), assigns: assigns, replaces: replaces})
	w.names[name].writes = id + 1
	w.add(flowNode{kind: flowWrite, name: name, slot: id})
}

func (w *writeFlow) items(items ast.Nodes[ast.ArrayItem]) {
	for _, item := range items.All() {
		if item.IsNil() || item.Value().IsNil() {
			continue
		}
		w.expr(item.Key())
		w.target(item.Value(), false)
		w.write(item.Value(), true)
		if item.ByRef() {
			w.escape(item.Value())
		}
	}
}
