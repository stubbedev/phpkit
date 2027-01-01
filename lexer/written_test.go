package lexer

import (
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	writtenCases = "written.txt"
	errWritten   = "%q writes %q: %v, and in any case: %v"
	errLabels    = "%q has %q, and %q is or is not among them"
)

func TestWritesName(t *testing.T) {
	for _, c := range casefile.Fixed(t, writtenCases, 4) {
		exact, folded := WritesName(c[0], c[1]), WritesNameFold(c[0], c[1])
		if exact != casefile.Bool(t, c[2]) || folded != casefile.Bool(t, c[3]) {
			t.Errorf(errWritten, c[0], c[1], exact, folded)
		}
		if labels := slices.Collect(Labels(c[0])); IsLabel(c[1]) && slices.Contains(labels, c[1]) != exact {
			t.Errorf(errLabels, c[0], labels, c[1])
		}
	}
}
