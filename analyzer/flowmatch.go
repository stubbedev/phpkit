package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

func lastArm(m ast.Match) ast.NodeID {
	n := m.Arms().Len()
	if n == 0 {
		return 0
	}
	conds := m.Arms().At(n - 1).Conds()
	if conds.Len() == 0 {
		return 0
	}
	return conds.At(conds.Len() - 1).ID()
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
	if a.fn.member == (codex.Member{}) {
		return false
	}
	for t := range a.fn.member.Throws() {
		if a.check.Contains(a.expand(a.arena.Import(t)), unhandled) {
			return true
		}
	}
	return false
}

func (a *Analyzer) matchThrows(m ast.Match, mark int) {
	if remaining, ok := a.unmatched(m, mark); !ok || remaining.Kind() != types.KindNever {
		a.throwsType(a.arena.Named(token.TextUnhandledMatch, types.Exact), thrownDirectly)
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
