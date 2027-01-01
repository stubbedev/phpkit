package analyzer_test

import (
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	largeCases    = "largecode.txt"
	largeIncluded = "included.php"
	patternCases  = "manypatterns.txt"
	manyPatterns  = 400
	errLarge      = "with %d repetitions %s is %s, want %s"
	errNoneDumped = "nothing is dumped"
	errPatterns   = "%d of %d patterns are still held after the file"
)

// TestLargeCodeIsKnownAsSmallCodeIs has bodies, classes and included files of any size.
func TestLargeCodeIsKnownAsSmallCodeIs(t *testing.T) {
	for _, c := range casefile.Fixed(t, largeCases, 6) {
		t.Run(c[0], func(t *testing.T) {
			t.Parallel()
			many, err := strconv.Atoi(c[1])
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			for _, repeats := range [...]int{1, many} {
				b := codextest.NewBuilder(t, nil, token.PHP84)
				f := b.Add(filepath.Join(dir, growthSource), casefile.Repeated(c[2], c[3], repeats))
				files := []codextest.File{f, b.Add(filepath.Join(dir, largeIncluded), casefile.Repeated(c[4], c[3], repeats))}
				result := analyzer.New(b.Codebase, inferring(codextest.Loader(t, files))).Inspect(f.Input(), types.NewArena())
				dumped, found := dumpedExpr(f)
				if !found {
					t.Fatal(errNoneDumped)
				}
				if is := result.TypeOf(dumped.ID()).String(); is != c[5] {
					t.Errorf(errLarge, repeats, dumped.Span().Text(f.Src), is, c[5])
				}
			}
		})
	}
}

func dumpedExpr(f codextest.File) (dumped ast.Expr, found bool) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if call, ok := ast.As[ast.Call](n); ok && call.Callee().Span().Text(f.Src) == dumpFunction {
			dumped, found = call.Args().Args().At(0).Value(), true
		}
		return !found
	})
	return dumped, found
}

// TestAllPatternsOfAFileAreHeld has none parsed twice, which each round of a loop would else do.
func TestAllPatternsOfAFileAreHeld(t *testing.T) {
	for _, c := range casefile.Fixed(t, patternCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			a, in := straightFile(t, analyzer.Configure(analyzer.MaxLevel), c, manyPatterns)
			a.File(in)
			if held := a.PatternsHeld(); held != manyPatterns {
				t.Errorf(errPatterns, held, manyPatterns)
			}
		})
	}
}
