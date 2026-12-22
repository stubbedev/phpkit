package lexer_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/lexer"
)

const (
	isNumericCases     = "is_numeric.txt"
	leadingNumberCases = "leading_number.txt"
	errIsNumeric       = "IsNumeric(%q) = %v, want %v"
	errLeadingNumber   = "LeadingNumber(%q) = %q, want %q"
)

func TestIsNumeric(t *testing.T) {
	for _, c := range casefile.Fixed(t, isNumericCases, 2) {
		s, want := c[0], casefile.Bool(t, c[1])
		if got := lexer.IsNumeric(s); got != want {
			t.Errorf(errIsNumeric, s, got, want)
		}
	}
}

func TestLeadingNumber(t *testing.T) {
	for _, c := range casefile.Fixed(t, leadingNumberCases, 2) {
		if got := lexer.LeadingNumber(c[0]); got != c[1] {
			t.Errorf(errLeadingNumber, c[0], got, c[1])
		}
	}
}
