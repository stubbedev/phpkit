package format_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	endedCases   = "ended.txt"
	docCases     = "continued.txt"
	cursorMarker = "|"
	errTyped     = "%q: %q, want %q"
)

// typedCases gives each source of a file of cases with its tree, the cursor and what is wanted.
func typedCases(t *testing.T, name string, use func(tree *ast.File, src string, off uint32, want string)) {
	t.Helper()
	for _, c := range casefile.Fixed(t, name, 2) {
		before, after, _ := strings.Cut(c[0], cursorMarker)
		src := token.TextOpenTag + token.TextNewline + before + after
		tree, err := parser.Parse(src, token.Latest)
		treetest.Keep(t, tree, err)
		use(tree, src, uint32(len(src)-len(after)), c[1])
	}
}

func TestEndedAt(t *testing.T) {
	typedCases(t, endedCases, func(tree *ast.File, src string, off uint32, want string) {
		at, ok := format.EndedAt(tree, off)
		if got := at.Text(src); got != want || ok != (want != token.TextNone) {
			t.Errorf(errTyped, src, got, want)
		}
	})
}

func TestContinueDoc(t *testing.T) {
	typedCases(t, docCases, func(tree *ast.File, src string, off uint32, want string) {
		got, err := format.ContinueDoc(tree, src, off).Apply(src)
		if got = strings.TrimPrefix(got, token.TextOpenTag+token.TextNewline); err != nil || got != want {
			t.Errorf(errTyped, src, got, want)
		}
	})
}
