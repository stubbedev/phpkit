package htmltag_test

import (
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/htmltag"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	pairCases = "pairs.txt"
	errPair   = "the pair at %d of %q is %v, want %d to %d and %d to %d"
)

func TestPairs(t *testing.T) {
	for _, c := range casefile.Fixed(t, pairCases, 5) {
		src, end := c[0], uint32(casefile.Int(t, c[4]))
		start := uint32(casefile.Int(t, c[2]))
		size := uint32(len(c[1]))
		want := htmltag.Pair{Start: ast.Span{Start: start, End: start + size}, End: ast.Span{Start: end, End: end + size}}
		tree, err := parser.Parse(src, token.Latest)
		treetest.Keep(t, tree, err)
		off := uint32(casefile.Int(t, c[3]))
		got, ok := htmltag.PairAt(tree, src, off)
		if ok != (size > 0) || ok && got != want {
			t.Errorf(errPair, off, src, got, want.Start.Start, want.Start.End, want.End.Start, want.End.End)
		}
	}
}
