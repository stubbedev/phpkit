package all_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/token"
)

const (
	bladeTemplate  = "testdata/templates/page.blade.php"
	twigTemplate   = "testdata/templates/page.html.twig"
	branchesSuffix = ".branches"
	lineBranch     = "%d %s in %d %q\n"
	lineOutcome    = "\t%s %q\n"
)

// TestBranchesOfTemplates shows that what decides in a template is found where the template has it.
func TestBranchesOfTemplates(t *testing.T) {
	for path, lex := range map[string]lexer.Func{bladeTemplate: blade.Lexer(blade.Custom{}), twigTemplate: syntax.Lexer(syntax.Additions{})} {
		t.Run(path, func(t *testing.T) {
			read, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			src := string(read)
			lines := ast.NewLines(src)
			var out strings.Builder
			err = parser.InspectWith(lex, src, token.Latest, func(tree *ast.File) {
				if err := tree.Err(path, src); err != nil {
					t.Fatal(err)
				}
				found := branches.Find(tree, src)
				for i, branch := range found.Branches {
					line, _ := lines.Position(branch.Span.Start)
					fmt.Fprintf(&out, lineBranch, line+1, branch.Kind, branch.Unit, branch.Span.Text(src))
					for _, outcome := range found.Of(i) {
						fmt.Fprintf(&out, lineOutcome, outcome.Kind, outcome.Span.Text(src))
					}
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			golden.Check(t, path+branchesSuffix, out.String())
		})
	}
}
