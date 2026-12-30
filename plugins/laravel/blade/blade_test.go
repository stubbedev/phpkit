package blade_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/token"
)

const (
	inputs           = "testdata/*.blade.php"
	inputSuffix      = ".blade.php"
	goldenSuffix     = ".txt"
	call             = "datetime"
	condition        = "disk"
	componentsInput  = "testdata/components/tags.blade.php"
	componentsGolden = "testdata/components/tags.txt"
	lineComponent    = "%s open:%t slots:%v\n"
	lineAttribute    = "\t%s %d %q\n"
	indentUnit       = "  "
	lineNode         = "%s%s %q\n"
	lineError        = "%d: %s\n"
	errOutside       = "%s at %v is not within the %s at %v"
)

func TestTemplates(t *testing.T) {
	paths, err := filepath.Glob(inputs)
	if err != nil {
		t.Fatal(err)
	}
	lex := blade.Lexer(blade.Custom{Calls: []string{call}, Conditions: []string{condition}})
	for _, path := range paths {
		read, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		src := string(read)
		var out strings.Builder
		err = parser.InspectWith(lex, src, token.Latest, func(tree *ast.File) {
			for _, e := range tree.Errors {
				fmt.Fprintf(&out, lineError, 1+strings.Count(src[:e.Start], token.TextNewline), e.Message)
			}
			var show func(n ast.Node, depth int)
			show = func(n ast.Node, depth int) {
				fmt.Fprintf(&out, lineNode, strings.Repeat(indentUnit, depth), n.Kind(), n.Span().Text(src))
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
		if err != nil {
			t.Fatal(err)
		}
		golden.Check(t, strings.TrimSuffix(path, inputSuffix)+goldenSuffix, out.String())
	}
}

// TestComponents lists the components of a template, and reads it as far as it may be written.
func TestComponents(t *testing.T) {
	read, err := os.ReadFile(componentsInput)
	if err != nil {
		t.Fatal(err)
	}
	src := string(read)
	var out strings.Builder
	for _, c := range (blade.Custom{}).Components(src) {
		fmt.Fprintf(&out, lineComponent, c.Name, c.Open, c.Slots)
		for _, a := range c.Attributes {
			fmt.Fprintf(&out, lineAttribute, a.Name, a.Kind, a.At.Text(src))
		}
	}
	golden.Check(t, componentsGolden, out.String())
	for end := range src {
		blade.Custom{}.Components(src[:end])
	}
}
