package analyzer

import (
	"math"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/types"
)

const unlimited = math.MaxInt

type arity struct {
	subject                  subject
	span                     ast.Span
	required, allowed, given int
}

type unionCall struct {
	opened    bool
	arities   []arity
	arguments []Issue
}

type unionMark struct{ arities, arguments int }

func (a *Analyzer) openUnionCall() unionMark {
	return unionMark{len(a.union.arities), len(a.union.arguments)}
}

func (a *Analyzer) takeUnionCall() bool {
	opened := a.union.opened
	a.union.opened = false
	return opened
}

func (a *Analyzer) closeUnionCall(mark unionMark) {
	arities, arguments := a.union.arities[mark.arities:], a.union.arguments[mark.arguments:]
	if len(arities) > 0 {
		joined := arities[0]
		for _, other := range arities[1:] {
			joined.required, joined.allowed = min(joined.required, other.required), max(joined.allowed, other.allowed)
		}
		a.checkArity(joined)
	}
	for i, issue := range arguments {
		if sharesSpan(arguments[:i], issue) {
			continue
		}
		buffered := len(a.typeBuf)
		for _, other := range arguments[i:] {
			if other.Span == issue.Span {
				a.typeBuf = append(a.typeBuf, other.types[0])
			}
		}
		issue.types[0] = a.arena.Union(a.typeBuf[buffered:]...)
		a.typeBuf = a.typeBuf[:buffered]
		a.checkArgument(issue)
	}
	a.union.arities, a.union.arguments = a.union.arities[:mark.arities], a.union.arguments[:mark.arguments]
}

func sharesSpan(issues []Issue, issue Issue) bool {
	for i := range issues {
		if issues[i].Span == issue.Span {
			return true
		}
	}
	return false
}

func arityOf(c callee, given int, at ast.Span) arity {
	n := arity{subject: c.subject, span: at, allowed: len(c.params), given: given}
	if c.extra {
		n.allowed = unlimited
	}
	for _, p := range c.params {
		if p.flags&symbols.Optional == 0 {
			n.required++
		}
		if p.flags&symbols.Variadic != 0 {
			n.allowed = unlimited
		}
	}
	return n
}

func (a *Analyzer) checkArity(n arity) {
	switch {
	case n.given < n.required:
		a.report(Issue{Code: TooFewArguments, Span: n.span, subject: n.subject, counts: [2]int{n.required, n.given}})
	case n.given > n.allowed:
		a.report(Issue{Code: TooManyArguments, Span: n.span, subject: n.subject, counts: [2]int{n.allowed, n.given}})
	}
}

func (a *Analyzer) checkArgument(issue Issue) {
	if code, rejected := a.argumentCode(issue.types[0], issue.types[1]); rejected {
		issue.Code = code
		a.report(issue)
	}
}

func (a *Analyzer) argumentCode(declared, given types.Type) (code Code, rejected bool) {
	switch a.accepts(declared, given) {
	case acceptsNone:
		return InvalidArgument, true
	case acceptsSome:
		return PossiblyInvalidArgument, true
	}
	return 0, false
}
