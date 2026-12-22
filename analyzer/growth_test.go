package analyzer_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
)

const (
	growthCases   = "growth.txt"
	growthSource  = "growth.php"
	growthPlace   = "/* repeated */"
	growthNumber  = "@"
	growthRepeats = 100
	growthLimit   = 3
	errGrowth     = "%d repetitions carry %d facts through their branches, %d carry %d"
)

func factsThroughBranches(t *testing.T, source, statement string, repeats int) int {
	var body strings.Builder
	for i := range repeats {
		body.WriteString(strings.ReplaceAll(statement, growthNumber, strconv.Itoa(i)))
		body.WriteString(token.TextNewline)
	}
	b := codextest.NewBuilder(t, nil, token.PHP84)
	f := b.Add(growthSource, strings.Replace(source, growthPlace, body.String(), 1))
	a := analyzer.New(b.Codebase, analyzer.Configure(analyzer.MaxLevel))
	a.File(f.Input())
	return repeats * a.FactsCarried()
}

func TestFactsThroughRepeatedStatementsGrowLinearly(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(testdata, growthSource))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range casefile.Fixed(t, growthCases, 2) {
		t.Run(c[0], func(t *testing.T) {
			once, twice := factsThroughBranches(t, string(source), c[1], growthRepeats), factsThroughBranches(t, string(source), c[1], 2*growthRepeats)
			if twice > growthLimit*once {
				t.Errorf(errGrowth, growthRepeats, once, 2*growthRepeats, twice)
			}
		})
	}
}
