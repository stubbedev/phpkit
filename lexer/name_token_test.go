package lexer

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	isNameCases = "is_name.txt"
	errIsName   = "%s: IsName(%s) = %v, want %v"
	errNoWord   = "%s: no token %s"
)

func TestIsNameReadsKeywordsWhereANameGoes(t *testing.T) {
	for _, tc := range casefile.Fixed(t, isNameCases, 3) {
		src, word, want := tc[0], tc[1], casefile.Bool(t, tc[2])
		tokens := Significant(Lex(src, token.Latest))
		found := false
		for i, tok := range tokens {
			if tok.Text(src) != word {
				continue
			}
			found = true
			if got := IsName(tok.Kind, tokens[i-1].Kind); got != want {
				t.Errorf(errIsName, src, word, got, want)
			}
		}
		if !found {
			t.Errorf(errNoWord, src, word)
		}
	}
}
