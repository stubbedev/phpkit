package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	widenAfter = 2
	maxPasses  = 6
)

type exit struct {
	scope    *scope
	next     *scope
	loop     bool
	unrolled bool
	final    bool
	broken   bool
	escaped  bool
	key      valued
	value    valued
	counters ast.Nodes[ast.Expr]
}

func (a *Analyzer) loop(st ast.Stmt, s *scope) {
	e := exit{loop: true}
	var iterates bool
	entry := a.isolated(s)
	defer a.release(entry)
	switch st.Kind() {
	case ast.KindFor:
		e.counters = ast.Narrow[ast.For](st).Init()
		a.exprs(e.counters, s)
	case ast.KindForeach:
		f := ast.Narrow[ast.Foreach](st)
		t := a.expr(f.Subject(), s)
		subject := a.after(f.Subject(), t)
		a.iterated(t, f.Subject().Span())
		a.iterationThrows(f, t)
		if a.allOf(t, emptyShape) {
			a.unentered(f, subject, s)
			return
		}
		if keys, ok := a.unrolledKeys(f, t); ok {
			a.unroll(f, subject, keys, s)
			if a.allOf(t, nonEmptyArray) {
				a.isolateForeach(entry, s)
			}
			return
		}
		e.key, e.value = a.iterateValue(subject)
		iterates = a.allOf(t, nonEmptyArray)
	}
	a.exits = append(a.exits, e)
	head := a.clone(s)
	a.quiet++
	back, out := a.pass(st, head)
	a.quiet--
	var written iteration
	iterates = iterates || out.exited && st.Kind() != ast.KindDoWhile
	a.release(out)
	next := a.rejoin(s, back)
	a.release(head)
	head = next
	deferred := a.deferredUnrolls
	for round := 1; ; round++ {
		issues, thrown, points := len(a.issues), len(a.flow.thrown), len(a.flow.points)
		back, out = a.pass(st, head)
		written = a.iterationWritten(st, back)
		if iterates {
			a.release(out)
			out = a.exhausted(st, back)
		}
		next = a.rejoin(s, back)
		if round >= widenAfter {
			a.widen(next, head)
		}
		final := &a.exits[len(a.exits)-1].final
		converged := *final || round == maxPasses || a.same(head, next)
		if converged && (*final || !a.unrollsInFinalWalk(deferred)) {
			a.release(next)
			break
		}
		a.issues, a.flow.thrown, a.flow.points = a.issues[:issues], a.flow.thrown[:thrown], a.flow.points[:points]
		a.release(out)
		if converged {
			*final = true
			a.release(next)
			continue
		}
		a.release(head)
		head = next
	}
	a.release(head)
	a.replace(s, out)
	if f, ok := ast.As[ast.Foreach](st); ok && a.exits[len(a.exits)-1].scope == nil {
		a.rewrite(f, written, s)
	}
	a.leave(s)
	if f, ok := ast.As[ast.Foreach](st); ok && f.ByRef() {
		a.writeBack(f, e.value, s)
	}
	switch {
	case s.exited:
	case st.Kind() == ast.KindFor, st.Kind() == ast.KindWhile && !iterates:
		a.absorb(s, entry)
	case st.Kind() == ast.KindForeach && iterates:
		a.isolateForeach(entry, s)
	}
}

func (a *Analyzer) isolated(s *scope) *scope {
	if a.features&FeatureIsolateLoopScopes != 0 {
		return a.clone(s)
	}
	entry := a.fresh()
	entry.exited = true
	return entry
}

func (a *Analyzer) isolateForeach(entry, s *scope) {
	if entry.exited {
		return
	}
	for i := range s.vars {
		if !s.vars[i].path && entry.find(s.vars[i].name) < 0 {
			s.vars[i].maybe = true
		}
	}
}

type iteration struct {
	key   valued
	value valued
}

func (a *Analyzer) iterationDim(f ast.Foreach) (string, string, bool) {
	subject, ok := ast.As[ast.Variable](f.Subject())
	if !ok || f.Key().IsNil() || f.ByRef() {
		return token.TextNone, token.TextNone, false
	}
	key, ok := ast.As[ast.Variable](f.Key())
	if !ok {
		return token.TextNone, token.TextNone, false
	}
	name := ast.VariableName(a.src.Text, subject)
	return name, a.variableDim(name, key), true
}

func (a *Analyzer) variableDim(array string, key ast.Variable) string {
	return array + dimOpen + token.TextVariablePrefix + ast.VariableName(a.src.Text, key) + dimClose
}

func (a *Analyzer) iterationWritten(st ast.Stmt, back *scope) iteration {
	f, ok := ast.As[ast.Foreach](st)
	if !ok || f.ByRef() {
		return iteration{}
	}
	bound, held := a.unchangedElement(f, back)
	if f.Key().IsNil() {
		if !held || back.exited {
			return iteration{}
		}
		return iteration{value: bound}
	}
	_, dim, ok := a.iterationDim(f)
	if !ok {
		return iteration{}
	}
	written, ok := back.get(dim)
	back.dropPath(dim)
	if !ok || back.exited || written.maybe || written.typ.IsNil() {
		return iteration{}
	}
	if held {
		written.valued = written.with(bound, a.narrower)
	}
	key, ok := back.get(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](f.Key())))
	if !ok || key.maybe || key.typ.IsNil() {
		return iteration{}
	}
	return iteration{key: key.valued, value: written.valued}
}

func (a *Analyzer) unchangedElement(f ast.Foreach, back *scope) (valued, bool) {
	v, ok := ast.As[ast.Variable](f.Value())
	if !ok {
		return valued{}, false
	}
	name := ast.VariableName(a.src.Text, v)
	held, ok := back.get(name)
	return held.valued, ok && !held.maybe && !held.typ.IsNil() && held.bound == boundByForeach
}

func (a *Analyzer) narrower(broad, narrow types.Type) types.Type {
	if broad.IsNil() || narrow.IsNil() || !a.check.Contains(broad, narrow) {
		return broad
	}
	return narrow
}

func (a *Analyzer) rewrite(f ast.Foreach, written iteration, s *scope) {
	subject, ok := ast.As[ast.Variable](f.Subject())
	if !ok || written.value.typ.IsNil() {
		return
	}
	name := ast.VariableName(a.src.Text, subject)
	array, ok := s.get(name)
	if !ok || array.maybe || !a.allOf(array.typ, func(t types.Type) bool { return t.Kind() == types.KindArray || t.Kind() == types.KindList }) {
		return
	}
	key, value := a.keyValue(array.typ)
	if written.key.typ.IsNil() {
		nativeKey, _ := a.keyValue(array.native)
		written.key = normalized(key, nativeKey)
	}
	if types.Equal(key, written.key.typ) && types.Equal(value, written.value.typ) {
		return
	}
	rewritten := func(array, key, value types.Type) types.Type {
		return a.arena.Map(array, func(atom types.Type) (types.Type, bool) {
			size := types.MaybeEmpty
			if atom.NonEmpty() {
				size = types.NonEmptySize
			}
			if atom.Kind() == types.KindList {
				return a.arena.List(value, size), true
			}
			return a.arena.Array(key, value, size), true
		})
	}
	t := rewritten(array.typ, written.key.typ, written.value.typ)
	if array.certain() && written.key.certain() && written.value.certain() {
		s.set(name, certain(t))
		return
	}
	s.set(name, normalized(t, rewritten(array.native, a.orArrayKey(written.key.native), a.orMixed(written.value.native))))
}

func (a *Analyzer) writeBack(f ast.Foreach, element valued, s *scope) {
	subject, ok := ast.As[ast.Variable](f.Subject())
	if !ok {
		return
	}
	value, ok := ast.As[ast.Variable](f.Value())
	if !ok {
		return
	}
	array, ok := s.get(ast.VariableName(a.src.Text, subject))
	if !ok || !a.allOf(array.typ, isArray) {
		return
	}
	written, _ := s.get(ast.VariableName(a.src.Text, value))
	s.set(ast.VariableName(a.src.Text, subject), array.with(element.with(written.valued, a.join), a.withElements))
}

func (a *Analyzer) withElements(array, elements types.Type) types.Type {
	size := types.MaybeEmpty
	if a.allOf(array, types.Type.NonEmpty) {
		size = types.NonEmptySize
	}
	if a.allOf(array, types.Type.IsList) {
		return a.arena.List(a.orMixed(elements), size)
	}
	key, _ := a.keyValue(array)
	return a.arena.Array(key, a.orMixed(elements), size)
}

func (a *Analyzer) rejoin(entry, back *scope) *scope {
	next := a.clone(entry)
	a.absorb(next, back)
	a.release(back)
	return next
}

func (a *Analyzer) pass(st ast.Stmt, head *scope) (*scope, *scope) {
	switch st.Kind() {
	case ast.KindWhile:
		w := ast.Narrow[ast.While](st)
		at := a.clone(head)
		body, held := a.enter(w.Cond(), at)
		a.loopOperand(held, w.Span())
		truth := a.truthAfter(w.Cond())
		a.stmt(w.Body(), body)
		a.continued(body)
		if truth.truth == types.AlwaysFalsy || !a.exits[len(a.exits)-1].escaped {
			a.loopCondition(w.Cond(), truth)
		}
		return body, at
	case ast.KindFor:
		f := ast.Narrow[ast.For](st)
		at := a.clone(head)
		n := f.Cond().Len()
		if n == 0 {
			at.exited = true
			body := a.clone(head)
			a.forBody(f, body)
			return body, at
		}
		for k := range n - 1 {
			a.expr(f.Cond().At(k), at)
		}
		body, _ := a.enter(f.Cond().At(n-1), at)
		a.forBody(f, body)
		return body, at
	case ast.KindForeach:
		f := ast.Narrow[ast.Foreach](st)
		e := &a.exits[len(a.exits)-1]
		body := a.clone(head)
		held := iteration{key: e.key, value: e.value}
		if a.quiet == 0 {
			a.iterationVarTags(f, held, body)
		}
		a.bindIteration(f, held, body)
		a.mixedAssigned(f.Value(), f.Subject(), e.value.typ, head)
		a.stmt(f.Body(), body)
		a.continued(body)
		return body, a.clone(head)
	}
	d := ast.Narrow[ast.DoWhile](st)
	body := a.clone(head)
	a.stmt(d.Body(), body)
	a.continued(body)
	reachable := !body.exited
	back, held := a.enter(d.Cond(), body)
	a.loopOperand(held, d.Span())
	truth, e := a.truthAfter(d.Cond()), a.exits[len(a.exits)-1]
	if reachable && !e.broken && (truth.truth == types.AlwaysFalsy || !e.escaped) {
		a.loopCondition(d.Cond(), truth)
	}
	return back, body
}

func (a *Analyzer) exhausted(st ast.Stmt, back *scope) *scope {
	out := a.clone(back)
	a.quiet++
	defer func() { a.quiet-- }()
	switch st.Kind() {
	case ast.KindWhile:
		body, _ := a.enter(ast.Narrow[ast.While](st).Cond(), out)
		a.release(body)
	case ast.KindFor:
		conds := ast.Narrow[ast.For](st).Cond()
		n := conds.Len()
		if n == 0 {
			out.exited = true
			return out
		}
		for k := range n - 1 {
			a.expr(conds.At(k), out)
		}
		body, _ := a.enter(conds.At(n-1), out)
		a.release(body)
	}
	return out
}

func nonEmptyArray(t types.Type) bool { return isArray(t) && t.NonEmpty() }

func emptyShape(t types.Type) bool { return sealedShape(t) && t.Len() == 0 }

func (a *Analyzer) unentered(f ast.Foreach, iterated valued, s *scope) {
	key, value := a.iterateValue(iterated)
	a.exits = append(a.exits, exit{loop: true, final: true, key: key, value: value})
	outer := a.silent
	if f.Subject().Kind() == ast.KindArray {
		a.silence(codes(UnresolvableArgument))
	}
	body, entry := a.pass(f.Stmt(), s)
	a.silent = outer
	a.release(body)
	a.release(entry)
	last := a.exits[len(a.exits)-1]
	a.exits = a.exits[:len(a.exits)-1]
	for _, dropped := range [...]*scope{last.scope, last.next} {
		if dropped != nil {
			a.release(dropped)
		}
	}
}

func (a *Analyzer) forBody(f ast.For, body *scope) {
	a.stmt(f.Body(), body)
	a.continued(body)
	a.exprs(f.Loop(), body)
}

func (a *Analyzer) enter(cond ast.Expr, s *scope) (*scope, types.Type) {
	if s.exited {
		return a.clone(s), types.Type{}
	}
	held := a.expr(cond, s)
	truth := a.truthAfter(cond)
	body := a.clone(s)
	a.narrow(cond, body, true)
	a.quiet++
	a.narrow(cond, s, false)
	a.quiet--
	switch truth.truth {
	case types.AlwaysTruthy:
		s.exited = true
	case types.AlwaysFalsy:
		body.exited = true
	}
	return body, held
}

func (a *Analyzer) loopOperand(held types.Type, at ast.Span) {
	if a.features&FeatureCheckLoopConditions != 0 {
		a.booleanOperand(held, token.While.Text(), at)
	}
}

func (a *Analyzer) loopCondition(cond ast.Expr, truth decision) {
	if !a.checked(cond) && (truth.truth != types.AlwaysTruthy || a.fn.returns.IsNil() || a.declaredReturn().Kind() != types.KindNever) {
		a.condition(cond, truth)
	}
}

func (a *Analyzer) escapes(from int, broken bool) {
	for i := max(from, a.fn.exits); i < len(a.exits); i++ {
		a.exits[i].escaped = true
		a.exits[i].broken = a.exits[i].broken || broken
	}
}

func (a *Analyzer) continued(back *scope) {
	e := &a.exits[len(a.exits)-1]
	if e.next == nil {
		return
	}
	a.absorb(back, e.next)
	a.release(e.next)
	e.next = nil
}

func (a *Analyzer) same(x, y *scope) bool {
	if len(x.vars) != len(y.vars) || x.exited != y.exited || len(x.facts) != len(y.facts) || !sameSetters(x.setters, y.setters) {
		return false
	}
	for _, f := range x.facts {
		if !slices.Contains(y.facts, f) {
			return false
		}
	}
	for _, v := range x.vars {
		if i := y.find(v.name); i < 0 || y.vars[i] != v {
			return false
		}
	}
	return true
}

func (a *Analyzer) widen(next, head *scope) {
	next.setters = slices.DeleteFunc(next.setters, func(p setterPath) bool { return !slices.Contains(head.setters, p) })
	for i := range next.vars {
		if j := head.find(next.vars[i].name); j >= 0 {
			next.vars[i].valued = head.vars[j].with(next.vars[i].valued, a.widenedPass)
		}
	}
}

func (a *Analyzer) widenedPass(before, after types.Type) types.Type {
	switch {
	case before == after || after.IsNil():
		return after
	case types.Equal(before, after):
		return a.arena.WithoutPrefix(after)
	}
	return a.widened(before, after)
}

func (a *Analyzer) widened(before, after types.Type) types.Type {
	return a.widenedAt(before, after, 0)
}

func (a *Analyzer) widenedAtoms(before, after types.Type) types.Type {
	was, okBefore := intBounds(before)
	now, okAfter := intBounds(after)
	if !okBefore || !okAfter {
		return a.arena.GeneralizeSpecific(a.arena.Map(after, func(atom types.Type) (types.Type, bool) {
			if atom.KeyBound().IsNil() || a.anyOf(before, func(was types.Type) bool { return types.Equal(was, atom) }) {
				return types.Type{}, false
			}
			return a.arena.Unbounded(atom), true
		}))
	}
	var r types.Range
	if was.HasMin && now.HasMin && now.Min >= was.Min {
		r.Min, r.HasMin = was.Min, true
	}
	if was.HasMax && now.HasMax && now.Max <= was.Max {
		r.Max, r.HasMax = was.Max, true
	}
	if !r.HasMin && !r.HasMax {
		return a.arena.Int()
	}
	return a.arena.IntRange(r)
}

func (a *Analyzer) leave(s *scope) {
	e := a.exits[len(a.exits)-1]
	if e.scope != nil {
		a.absorb(s, e.scope)
		a.release(e.scope)
	}
	if e.next != nil {
		a.release(e.next)
	}
	a.exits = a.exits[:len(a.exits)-1]
	a.leaveJumps()
}

func (a *Analyzer) jump(st ast.Stmt, levels ast.Expr, s *scope) {
	depth := 1
	if !levels.IsNil() {
		if l := a.expr(levels, s); l.Kind() == types.KindIntLit {
			depth = int(l.IntValue())
		}
	}
	if i := len(a.exits) - depth; i >= max(a.fn.exits, a.liveExits) && depth > 0 {
		e := &a.exits[i]
		if st.Kind() == ast.KindContinue && e.loop {
			a.collect(&e.next, s)
		} else {
			a.collect(&e.scope, s)
		}
	} else if i < a.fn.exits {
		a.breach(InvalidJump, st.Span(), msgJumpOutside, jumpWord(st))
		return
	}
	target := len(a.exits) - depth
	if st.Kind() == ast.KindContinue && !a.exits[target].loop {
		a.breach(ContinueTargetingSwitch, st.Span(), msgContinueSwitch, jumpWord(st))
	}
	a.exitPoint(st, target, s)
	if st.Kind() == ast.KindContinue {
		a.escapes(target+1, false)
	} else {
		a.escapes(target, true)
	}
	s.exited = true
}

func jumpWord(st ast.Stmt) string {
	if st.Kind() == ast.KindContinue {
		return token.TextContinue
	}
	return token.TextBreak
}

func (a *Analyzer) collect(dst **scope, s *scope) {
	switch {
	case s.exited:
	case *dst == nil:
		*dst = a.clone(s)
	default:
		a.absorb(*dst, s)
	}
}

func sealedShape(t types.Type) bool { return t.Kind() == types.KindShape && !t.Unsealed() }
