package csscolor_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/csscolor"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	page      = "testdata/page.php"
	colors    = "testdata/page.txt"
	lineColor = "%s: %s %s\n"
)

func TestColors(t *testing.T) {
	raw, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	tree, err := parser.Parse(src, token.Latest)
	treetest.Keep(t, tree, err)
	var out strings.Builder
	for at, color := range csscolor.In(tree, src) {
		fmt.Fprintf(&out, lineColor, at.Text(src), color.Hex(), color.RGB())
	}
	golden.Check(t, colors, out.String())
}
