package cursor_test

import (
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

func mustParse(tb testing.TB, src string, version token.Version) *ast.File {
	tb.Helper()
	tree, err := parser.Parse(src, version)
	return treetest.Keep(tb, tree, err)
}
