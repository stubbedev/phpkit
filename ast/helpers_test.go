package ast_test

import (
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const errNoKindNamed = "no kind is named %s"

func mustParse(tb testing.TB, src string, version token.Version) *ast.File {
	tb.Helper()
	tree, err := parser.Parse(src, version)
	return treetest.Keep(tb, tree, err)
}

func kindNamed(tb testing.TB, name string) ast.Kind {
	tb.Helper()
	for k := range ast.Kind(ast.NumKinds) {
		if k.String() == name {
			return k
		}
	}
	tb.Fatalf(errNoKindNamed, name)
	return ast.KindInvalid
}

func firstOfKind(file *ast.File, kind ast.Kind) ast.Node {
	var found ast.Node
	ast.Walk(file.Program(), func(n ast.Node) bool {
		if found.IsNil() && n.Kind() == kind {
			found = n
		}
		return found.IsNil()
	})
	return found
}
