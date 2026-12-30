package links_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/links"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	page     = "testdata/page.php"
	leads    = "testdata/page.txt"
	lineLink = "%s, included %v\n"
)

func TestLinks(t *testing.T) {
	raw, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	tree, err := parser.Parse(src, token.Latest)
	treetest.Keep(t, tree, err)
	var out strings.Builder
	for _, link := range links.Of(tree, src) {
		fmt.Fprintf(&out, lineLink, link.Span.Text(src), !link.Include.IsNil())
	}
	golden.Check(t, leads, out.String())
}
