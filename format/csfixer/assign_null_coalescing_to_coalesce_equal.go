package csfixer

import "github.com/stubbedev/phpkit/token"

type assignNullCoalescingToCoalesceEqual struct{ onKind }

var ternaryOrEnd = statementEnds.With(token.Question)

func (assignNullCoalescingToCoalesceEqual) fix(f *file) {
	f.shortenAssignments(coalescingAssignment)
}

func coalescingAssignment(f *file, i int) (token.Kind, bool) {
	return token.CoalesceEqual, f.At(i).Is(token.Coalesce) && !f.At(f.NextOf(i, ternaryOrEnd)).Is(token.Question)
}
