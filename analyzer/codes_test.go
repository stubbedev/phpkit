package analyzer_test

import (
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	codeKindCases = "code_kinds.txt"
	errCodeKind   = "%s: deprecation %t, unnecessary %t"
)

func TestCodeKinds(t *testing.T) {
	for _, c := range casefile.Fixed(t, codeKindCases, 3) {
		code, ok := analyzer.ParseCode(c[0])
		if !ok || code.Deprecation() != casefile.Bool(t, c[1]) || code.Unnecessary() != casefile.Bool(t, c[2]) {
			t.Errorf(errCodeKind, c[0], code.Deprecation(), code.Unnecessary())
		}
	}
}
