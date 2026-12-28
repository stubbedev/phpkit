package constevaltest

import (
	"testing"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const NoReturn = "no return"

func Interpret(t *testing.T, src string, opts consteval.Options) string {
	t.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	v, ok := consteval.Prepare(tree, src, names.Resolve(tree, src)).Run(opts)
	if !ok {
		return NoReturn
	}
	return v.String()
}
