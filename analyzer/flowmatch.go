package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type matching struct {
	subject    ast.Expr
	remaining  types.Type
	conditions bool
	settled    bool
	exhausted  bool
}

func (a *Analyzer) match(m ast.Match, s *scope) types.Type {
	subject := a.expr(m.Subject(), s)
	matched := matching{subject: m.Subject(), remaining: subject, conditions: subject.Kind() == types.KindTrue}
	rest, after := a.clone(s), a.clone(s)
	after.exited = true
	last, silent := a.flow.last, a.silent
	mark := len(a.typeBuf)
	for i, arm := range m.Arms().All() {
		branch, taken := a.armTaken(&matched, arm.Conds(), rest, i == m.Arms().Len()-1)
		if matched.settled {
			a.silence(conditionCodes)
		}
		t := a.expr(arm.Body(), branch)
		if taken {
			a.typeBuf = append(a.typeBuf, t)
		}
		branch.exited = branch.exited || t.Kind() == types.KindNever && ends(arm.Body())
		a.absorb(after, branch)
		a.release(branch)
	}
	if !matched.exhausted {
		a.absorb(after, s)
	}
	a.flow.last, a.silent = last, silent
	a.release(rest)
	arms := a.typeBuf[mark:]
	t := a.arena.Union(arms...)
	if slices.ContainsFunc(arms, types.Type.IsNil) {
		t = types.Type{}
	}
	a.typeBuf = a.typeBuf[:mark]
	if after.exited {
		a.release(after)
	} else {
		a.replace(s, after)
	}
	return t
}

func (a *Analyzer) armTaken(m *matching, conds ast.Nodes[ast.Expr], rest *scope, last bool) (*scope, bool) {
	if conds.Len() == 0 {
		m.exhausted = true
		return a.clone(rest), true
	}
	var branch *scope
	taken := false
	for _, cond := range conds.All() {
		if last {
			a.flow.last = cond.ID()
		}
		t := a.expr(cond, rest)
		truth := a.armTruth(m, cond, t)
		next := a.clone(rest)
		if m.conditions {
			a.narrow(cond, next, true)
			a.narrow(cond, rest, false)
		} else {
			a.narrowIdentity(m.subject, cond, next, true)
			a.narrowIdentity(m.subject, cond, rest, false)
		}
		if literal(t) && settled(m.remaining) {
			m.remaining = a.check.Subtract(a.arena, m.remaining, t, &a.cases)
		}
		taken = taken || truth != types.AlwaysFalsy && !m.settled
		m.settled = m.settled || truth == types.AlwaysTruthy
		m.exhausted = m.exhausted || m.settled || m.remaining.Kind() == types.KindNever
		if branch == nil {
			branch = next
			continue
		}
		a.absorb(branch, next)
		a.release(next)
	}
	return branch, taken
}

func (a *Analyzer) armTruth(m *matching, cond ast.Expr, t types.Type) types.Truth {
	switch {
	case m.settled:
		return types.MaybeTruthy
	case m.conditions:
		return a.truthAfter(cond)
	case a.dynamic(m.subject) || a.dynamic(cond):
		return types.MaybeTruthy
	}
	truth := a.identical(m.remaining, t)
	a.condition(cond, truth)
	return truth
}

func (a *Analyzer) exhaustive(m ast.Match, mark int) {
	if !a.reports(codes(MatchNotExhaustive)) {
		return
	}
	remaining, ok := a.unmatched(m, mark)
	if !ok || remaining.Kind() == types.KindNever || a.handlesUnmatched() {
		return
	}
	a.report(typed(MatchNotExhaustive, m.Subject().Span(), m.Subject().Span().Text(a.src.Text), remaining))
}

func (a *Analyzer) handlesUnmatched() bool {
	unhandled := a.arena.Named(token.TextUnhandledMatch, types.Exact)
	if a.declares(a.flow.covers[a.flow.coverFrom:], unhandled) {
		return true
	}
	for t := range a.fn.throws.Throws() {
		if a.check.Contains(a.expand(a.arena.Import(t)), unhandled) {
			return true
		}
	}
	return false
}

func (a *Analyzer) matchThrows(m ast.Match, mark int) {
	if remaining, ok := a.unmatched(m, mark); !ok || remaining.Kind() != types.KindNever {
		a.throwsType(a.arena.Named(token.TextUnhandledMatch, types.Exact), thrownDirectly, m.Span())
	}
}

func (a *Analyzer) unmatched(m ast.Match, mark int) (types.Type, bool) {
	for _, arm := range m.Arms().All() {
		if arm.Conds().Len() == 0 {
			return a.arena.Never(), true
		}
	}
	remaining, ok := a.evaluatedType(m.Subject(), mark)
	if !ok || !settled(remaining) {
		return types.Type{}, false
	}
	for _, arm := range m.Arms().All() {
		for _, cond := range arm.Conds().All() {
			t, ok := a.evaluatedType(cond, mark)
			if !ok || !settled(t) {
				return types.Type{}, false
			}
			if literal(t) {
				remaining = a.check.Subtract(a.arena, remaining, t, &a.cases)
			}
		}
	}
	return remaining, true
}
