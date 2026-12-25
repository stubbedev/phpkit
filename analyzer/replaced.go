package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/types"
)

// replacedValue is what a variable held before an operand of a condition that
// may not run assigned it: `!$x instanceof C || $x = f()` tests the former.
type replacedValue struct {
	assign ast.Span
	name   string
	valued
}

func (a *Analyzer) replaces(as ast.Assign, name string, before valued) {
	if a.flow.optional == 0 {
		return
	}
	at := as.Span()
	i := slices.IndexFunc(a.flow.replaced, func(r replacedValue) bool { return r.assign == at })
	if i < 0 {
		a.flow.replaced = append(a.flow.replaced, replacedValue{at, name, before})
		return
	}
	a.flow.replaced[i].valued = before
}

func (a *Analyzer) optionalOperand(operand ast.Expr, skipped, s *scope) types.Type {
	a.flow.optional++
	t := a.expr(operand, s)
	a.flow.optional--
	for i := range a.flow.replaced {
		r := &a.flow.replaced[i]
		if !assignedIn(operand, r) {
			continue
		}
		if held, ok := skipped.get(r.name); ok && !held.maybe {
			r.valued = held.valued
		}
	}
	return t
}

func assignedIn(operand ast.Expr, r *replacedValue) bool {
	at := operand.Span()
	return at.Start <= r.assign.Start && r.assign.End <= at.End
}

func (a *Analyzer) restoreReplaced(operand ast.Expr, s *scope) {
	for i := range a.flow.replaced {
		r := &a.flow.replaced[i]
		if at := s.find(r.name); at >= 0 && assignedIn(operand, r) {
			s.vars[at].valued = r.valued
		}
	}
}
