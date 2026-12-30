package folding_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/folding"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/token"
)

const (
	codeFile     = "testdata/code.php"
	codeFolds    = "testdata/code.txt"
	brokenFile   = "testdata/broken.php"
	brokenFolds  = "testdata/broken.txt"
	templateFile = "testdata/template.blade.php"
	templateFold = "testdata/template.txt"
	lineFold     = "%d:%d-%d:%d %s\n"
)

func TestFolds(t *testing.T) {
	for file, want := range map[string]string{codeFile: codeFolds, brokenFile: brokenFolds, templateFile: templateFold} {
		t.Run(file, func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			src := string(raw)
			var tree *ast.File
			if strings.HasSuffix(file, blade.Extension) {
				tree, err = parser.ParseWith(blade.Lexer(blade.Custom{}), src, token.Latest)
			} else {
				tree, err = parser.Parse(src, token.Latest)
			}
			treetest.Keep(t, tree, err)
			lines := ast.NewLines(src)
			var out strings.Builder
			for _, fold := range folding.Of(tree, src) {
				from, start := lines.Position(fold.Span.Start)
				to, end := lines.Position(fold.Span.End)
				if from == to {
					continue
				}
				kind := fold.Kind.String()
				if fold.Name != token.TextNone {
					kind += string(rune(token.CharSpace)) + fold.Name
				}
				fmt.Fprintf(&out, lineFold, from+1, start+1, to+1, end+1, kind)
			}
			golden.Check(t, want, out.String())
		})
	}
}
