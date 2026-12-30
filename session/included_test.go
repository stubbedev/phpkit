package session_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
)

const (
	includedProject = "testdata/included"
	includedFile    = "src/start.php"
	includedGolden  = "testdata/included.txt"
	lineIncluded    = "%s: %q %v\n"
)

func TestIncluded(t *testing.T) {
	root, s := openAt(t, includedProject, analyzer.Configure(analyzer.MaxLevel))
	path := filepath.Join(root.Dir, includedFile)
	seen, err := s.InspectUses(path)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if include, ok := ast.As[ast.Include](n); ok {
			to, known := seen.Included(path, include)
			to = strings.TrimPrefix(to, root.Dir)
			to = filepath.ToSlash(strings.TrimPrefix(to, filepath.VolumeName(to)))
			fmt.Fprintf(&out, lineIncluded, include.Operand().Span().Text(seen.Src), to, known)
		}
		return true
	})
	golden.Check(t, includedGolden, out.String())
}
