package lexer

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	writtenCases = "written.txt"
	errWritten   = "%q writes %q: %v, and in any case: %v"
)

func TestWritesName(t *testing.T) {
	for _, c := range casefile.Fixed(t, writtenCases, 4) {
		exact, folded := WritesName(c[0], c[1]), WritesNameFold(c[0], c[1])
		if exact != casefile.Bool(t, c[2]) || folded != casefile.Bool(t, c[3]) {
			t.Errorf(errWritten, c[0], c[1], exact, folded)
		}
	}
}
