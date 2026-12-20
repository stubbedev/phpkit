package codex_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	expandDir    = "testdata/expand"
	expandGolden = "testdata/expand.txt"
	lineExpanded = "%s::%s %s => %s"
)

func TestExpand(t *testing.T) {
	cb, classes := codebase(t, expandDir)
	a := types.NewArena()
	var lines []string
	for _, name := range classes {
		k, ok := cb.Class(name)
		if !ok {
			t.Fatalf(errNoClass, name)
		}
		for l := range k.Members() {
			if l.Member().Kind() != symbols.Method {
				continue
			}
			declared := l.Type(a)
			lines = append(lines, fmt.Sprintf(lineExpanded, k.Name(), l.Name(), show(declared), show(cb.Expand(a, declared))))
		}
	}
	golden.Check(t, expandGolden, strings.Join(lines, token.TextNewline)+token.TextNewline)
}
