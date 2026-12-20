package lexer_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/lexer"
)

const (
	isNumericCases = "is_numeric.txt"
	errIsNumeric   = "IsNumeric(%q) = %v, want %v"
)

func TestIsNumeric(t *testing.T) {
	for _, c := range casefile.Fixed(t, isNumericCases, 2) {
		s, want := c[0], casefile.Bool(t, c[1])
		if got := lexer.IsNumeric(s); got != want {
			t.Errorf(errIsNumeric, s, got, want)
		}
	}
}
