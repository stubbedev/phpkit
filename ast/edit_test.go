package ast

import (
	"errors"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	editSource        = "abcdef"
	errEdited         = "%v gives %q and %v, want %q and %v"
	textX             = "X"
	editedTwice       = "YYbcdX"
	editedInserts     = "abXYYcdef"
	editedInsertFirst = "abYYXef"
	editedAdjacent    = "aXYYf"
	editedEnd         = "abcdefX"
	textYY            = "YY"
)

func TestTextEdits(t *testing.T) {
	for _, c := range []struct {
		edits TextEdits
		want  string
		err   error
	}{
		{nil, editSource, nil},
		{TextEdits{{Span{4, 6}, textX}, {Span{0, 1}, textYY}}, editedTwice, nil},
		{TextEdits{{Span{2, 2}, textX}, {Span{2, 2}, textYY}}, editedInserts, nil},
		{TextEdits{{Span{2, 4}, textX}, {Span{2, 2}, textYY}}, editedInsertFirst, nil},
		{TextEdits{{Span{1, 3}, textX}, {Span{3, 5}, textYY}}, editedAdjacent, nil},
		{TextEdits{{Span{6, 6}, textX}}, editedEnd, nil},
		{TextEdits{{Span{1, 4}, textX}, {Span{3, 5}, textYY}}, token.TextNone, ErrOverlap},
		{TextEdits{{Span{1, 4}, textX}, {Span{2, 2}, textYY}}, token.TextNone, ErrOverlap},
		{TextEdits{{Span{5, 7}, textX}}, token.TextNone, ErrOutside},
		{TextEdits{{Span{3, 2}, textX}}, token.TextNone, ErrOutside},
	} {
		if got, err := c.edits.Apply(editSource); got != c.want || !errors.Is(err, c.err) {
			t.Errorf(errEdited, c.edits, got, err, c.want, c.err)
		}
	}
}
