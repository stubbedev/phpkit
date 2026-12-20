package parser

import (
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/caseversion"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/token"
)

const (
	programCases = "programs.txt"
	versionNever = "never"
)

func programs(tb testing.TB) []string {
	tb.Helper()
	return casefile.Strings(tb, programCases)
}

func caseVersion(tb testing.TB, field string) token.Version {
	tb.Helper()
	if field == versionNever {
		return token.Latest + 1
	}
	return caseversion.Read(tb, field)
}

func mustParse(tb testing.TB, src string, version token.Version) *ast.File {
	tb.Helper()
	tree, err := Parse(src, version)
	return treetest.Keep(tb, tree, err)
}

func mustParseGrammars(tb testing.TB, grammars GrammarRange, src string) *ast.File {
	tb.Helper()
	tree, err := grammars.Parse(src)
	return treetest.Keep(tb, tree, err)
}
