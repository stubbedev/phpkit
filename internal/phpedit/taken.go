package phpedit

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/ast"
)

// Taken are the places of a source that something changes, in the order of the source and none
// of them overlapping another.
type Taken struct{ places []ast.Span }

// Add takes a place that does not overlap another.
func (t *Taken) Add(at ast.Span) {
	t.places = slices.Insert(t.places, t.before(at), at)
}

// Edits takes the places of edits that do not meet others.
func (t *Taken) Edits(edits ast.TextEdits) {
	for _, edit := range edits {
		t.Add(edit.Span)
	}
}

// Overlaps tells whether a place has text in common with a taken one.
func (t *Taken) Overlaps(at ast.Span) bool {
	i := t.before(at)
	return i > 0 && t.places[i-1].End > at.Start || i < len(t.places) && t.places[i].Start < at.End
}

// Meets tells whether edits cannot be made together with what is taken, as they change the same
// text or text next to it.
func (t *Taken) Meets(edits ast.TextEdits) bool {
	return slices.ContainsFunc(edits, func(edit ast.TextEdit) bool {
		i := t.before(edit.Span)
		return i > 0 && t.places[i-1].End >= edit.Span.Start || i < len(t.places) && t.places[i].Start <= edit.Span.End
	})
}

func (t *Taken) before(at ast.Span) int {
	i, _ := slices.BinarySearchFunc(t.places, at, func(x, y ast.Span) int {
		return cmp.Or(cmp.Compare(x.Start, y.Start), cmp.Compare(x.End, y.End))
	})
	return i
}
