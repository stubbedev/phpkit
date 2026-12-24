package lexer

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	unquoteCases    = "unquote.txt"
	heredocCases    = "unquote_heredoc.txt"
	stringPartCases = "unescape_string_part.txt"
	errUnquote      = "%s: got %q, %v; want %q, %v"
)

func TestUnquote(t *testing.T) { checkDecoding(t, unquoteCases, Unquote) }

func TestUnquoteHeredoc(t *testing.T) { checkDecoding(t, heredocCases, UnquoteHeredoc) }

func TestUnescapeStringPart(t *testing.T) { checkDecoding(t, stringPartCases, UnescapeStringPart) }

func checkDecoding(t *testing.T, cases string, decode func(string) (string, bool)) {
	t.Helper()
	for _, c := range casefile.Fixed(t, cases, 3) {
		text, want, wantOK := c[0], c[1], casefile.Bool(t, c[2])
		got, ok := decode(text)
		if got != want || ok != wantOK {
			t.Errorf(errUnquote, text, got, ok, want, wantOK)
		}
	}
}
