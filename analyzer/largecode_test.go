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
	largeCases       = "largecode.txt"
	largeIncluded    = "included.php"
	unlikeUsers      = 10
	alikeUsers       = 100
	manyStandInCases = "manystandins.txt"
	laterUserFile    = "userslater@.php"
	patternCases     = "manypatterns.txt"
	manyPatterns     = 400
	errLarge         = "with %d repetitions %s is %s, want %s"
	errNoneDumped    = "nothing is dumped"
	errStoodIn       = "the method is read %d times for %d users and %d times for %d"
	errPatterns      = "%d of %d patterns are still held after the file"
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
				f := b.Add(filepath.Join(dir, growthSource), casefile.Repeated(casefile.Numbered(c[2], repeats), c[3], repeats))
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

// TestStandInsAreFoundBehindUnlikeUsers has more users that are all unlike than are sought among at first.
func TestStandInsAreFoundBehindUnlikeUsers(t *testing.T) {
	for _, c := range casefile.Fixed(t, manyStandInCases, 4) {
		t.Run(c[0], func(t *testing.T) {
			read := func(alike int) int {
				b := codextest.NewBuilder(t, nil, token.PHP84)
				files := []codextest.File{b.Add(growthSource, c[1])}
				for i := range unlikeUsers + alike {
					name, user := userFile, c[2]
					if i >= unlikeUsers {
						name, user = laterUserFile, c[3]
					}
					files = append(files, b.Add(casefile.Numbered(name, i), casefile.Numbered(user, i)))
				}
				cfg := twinsConfig(analyzer.Extensions{})
				calls := 0
				cfg.Extenders = []analyzer.Extender{counting(&calls)}
				cfg.Load, cfg.Asked = codextest.Loader(t, files), func(analyzer.Asked) {}
				analyzer.New(b.Codebase, cfg).File(files[0].Input())
				return calls
			}
			few, many := read(alikeUsers), read(straightScale*alikeUsers)
			t.Logf(errStoodIn, few, unlikeUsers+alikeUsers, many, unlikeUsers+straightScale*alikeUsers)
			if few == 0 || many > few {
				t.Errorf(errStoodIn, few, unlikeUsers+alikeUsers, many, unlikeUsers+straightScale*alikeUsers)
			}
		})
	}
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
