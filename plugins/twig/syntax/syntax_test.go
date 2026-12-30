package syntax_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/token"
)

const (
	inputs       = "testdata/*" + syntax.Extension
	language     = "testdata/language" + syntax.Extension
	goldenSuffix = ".txt"
	indentUnit   = "  "
	lineNode     = "%s%s %q\n"
	lineUse      = "%s%s %s %q\n"
	lineError    = "%d: %s\n"
	errOutside   = "%s at %v is not within the %s at %v"
	own          = "testdata/own" + syntax.Extension
	components   = "testdata/components" + syntax.Extension
	and          = "&&"
	or           = "||"
	contains     = "contains any"
	classAnd     = `Twig\Node\Expression\Binary\AndBinary`
	classOr      = `Twig\Node\Expression\Binary\OrBinary`
	classOwn     = `App\ContainsBinary`
	errOrder     = "%v is out of order in the first %d bytes"
)

var lex = syntax.Lexer(syntax.Additions{Components: func(name string) []string { return []string{name} }, Operators: syntax.Operators{
	{Text: and, Class: classAnd, Precedence: 15}, {Text: or, Class: classOr, Precedence: 10}, {Text: contains, Class: classOwn, Precedence: 20},
}})

func read(t *testing.T, path string) string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func inspect(t *testing.T, src string, use func(*ast.File)) {
	t.Helper()
	if err := parser.InspectWith(lex, src, token.Latest, use); err != nil {
		t.Fatal(err)
	}
}

// TestTemplates shows the trees of templates, in which the operators group as they do in the trees
// of Twig 3.
func TestTemplates(t *testing.T) {
	paths, err := filepath.Glob(inputs)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		src := read(t, path)
		var out strings.Builder
		inspect(t, src, func(tree *ast.File) {
			for _, e := range tree.Errors {
				fmt.Fprintf(&out, lineError, 1+strings.Count(src[:e.Start], token.TextNewline), e.Message)
			}
			var show func(n ast.Node, depth int)
			show = func(n ast.Node, depth int) {
				if use, ok := ast.As[ast.TemplateUse](n); ok {
					fmt.Fprintf(&out, lineUse, strings.Repeat(indentUnit, depth), n.Kind(), use.Use(), n.Span().Text(src))
				} else {
					fmt.Fprintf(&out, lineNode, strings.Repeat(indentUnit, depth), n.Kind(), n.Span().Text(src))
				}
				ast.Children(n, func(c ast.Node) {
					if c.Span().Start < n.Span().Start || c.Span().End > n.Span().End {
						t.Errorf(errOutside, c.Kind(), c.Span(), n.Kind(), n.Span())
					}
					show(c, depth+1)
				})
			}
			for _, stmt := range tree.Program().Stmts().All() {
				show(stmt.Node(), 0)
			}
		})
		golden.Check(t, strings.TrimSuffix(path, syntax.Extension)+goldenSuffix, out.String())
	}
}

// TestUnfinished reads a template as far as it may be written.
func TestUnfinished(t *testing.T) {
	src := read(t, language) + read(t, own) + read(t, components)
	var tokens []lexer.Token
	for end := range src {
		tokens = lex(tokens[:0], src[:end], token.Latest)
		last := uint32(0)
		for _, at := range tokens {
			if at.Start > at.End || at.End < last || int(at.End) > end {
				t.Fatalf(errOrder, at, end)
			}
			last = at.End
		}
		inspect(t, src[:end], func(*ast.File) {})
	}
}
