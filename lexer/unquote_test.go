package lexer

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	unquoteCases    = "unquote.txt"
	stringPartCases = "unescape_string_part.txt"
	errUnquote      = "%s: got %q, %v; want %q, %v"
)

func TestUnquote(t *testing.T) {
	for _, c := range casefile.Fixed(t, unquoteCases, 3) {
		lit, want, wantOK := c[0], c[1], casefile.Bool(t, c[2])
		got, ok := Unquote(lit)
		if got != want || ok != wantOK {
			t.Errorf(errUnquote, lit, got, ok, want, wantOK)
		}
	}
}

func TestUnescapeStringPart(t *testing.T) {
	for _, c := range casefile.Fixed(t, stringPartCases, 3) {
		part, want, wantOK := c[0], c[1], casefile.Bool(t, c[2])
		got, ok := UnescapeStringPart(part)
		if got != want || ok != wantOK {
			t.Errorf(errUnquote, part, got, ok, want, wantOK)
		}
	}
}
