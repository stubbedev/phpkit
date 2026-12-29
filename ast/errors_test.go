package ast_test

import (
	"errors"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	errorCases    = "errors.txt"
	errorPath     = "a.php"
	errAsError    = "%q: %q, want %q"
	errAsNoSyntax = "%q: %v is no SyntaxError"
)

func TestSyntaxErrorsAsErrors(t *testing.T) {
	for _, c := range casefile.Fixed(t, errorCases, 2) {
		err := mustParse(t, c[0], token.Latest).Err(errorPath, c[0])
		if err == nil {
			if c[1] != token.TextNone {
				t.Errorf(errAsError, c[0], token.TextNone, c[1])
			}
			continue
		}
		if err.Error() != c[1] {
			t.Errorf(errAsError, c[0], err, c[1])
		}
		if syntax := (*ast.SyntaxError)(nil); !errors.As(err, &syntax) {
			t.Errorf(errAsNoSyntax, c[0], err)
		}
	}
}
