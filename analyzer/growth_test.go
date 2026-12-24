package analyzer_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
)

const (
	growthCases    = "growth.txt"
	growthSource   = "growth.php"
	growthPlace    = "/* repeated */"
	growthNumber   = "@"
	growthRepeats  = 100
	growthLimit    = 3
	growthOperands = 100
	bytesLimit     = 2
	conditionCases = "conditions.txt"
	errGrowth      = "%d repetitions carry %d facts through their branches, %d carry %d"
	errBytes       = "a condition of %d operands takes %d bytes, one of %d takes %d"
)

func growing(t *testing.T, source, body string) (*analyzer.Analyzer, analyzer.Input) {
	b := codextest.NewBuilder(t, nil, token.PHP84)
	f := b.Add(growthSource, strings.Replace(source, growthPlace, body, 1))
	return analyzer.New(b.Codebase, analyzer.Configure(analyzer.MaxLevel)), f.Input()
}

func repeated(text, separator string, repeats int) string {
	var all strings.Builder
	for i := range repeats {
		if i > 0 {
			all.WriteString(separator)
		}
		all.WriteString(strings.ReplaceAll(text, growthNumber, strconv.Itoa(i)))
	}
	return all.String()
}

func factsThroughBranches(t *testing.T, source, statement string, repeats int) int {
	a, in := growing(t, source, repeated(statement, token.TextNewline, repeats))
	a.File(in)
	return repeats * a.FactsCarried()
}

func bytesThroughCondition(t *testing.T, source string, condition []string, operands int) uint64 {
	prepared := repeated(condition[0], token.TextNewline, operands)
	joined := repeated(condition[1], condition[2], operands)
	a, in := growing(t, source, prepared+strings.Replace(condition[3], growthNumber, joined, 1))
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	a.File(in)
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

func growthTemplate(t *testing.T) string {
	source, err := os.ReadFile(filepath.Join(testdata, growthSource))
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func TestFactsThroughRepeatedStatementsGrowLinearly(t *testing.T) {
	source := growthTemplate(t)
	for _, c := range casefile.Fixed(t, growthCases, 2) {
		t.Run(c[0], func(t *testing.T) {
			once, twice := factsThroughBranches(t, source, c[1], growthRepeats), factsThroughBranches(t, source, c[1], 2*growthRepeats)
			if twice > growthLimit*once {
				t.Errorf(errGrowth, growthRepeats, once, 2*growthRepeats, twice)
			}
		})
	}
}

func TestBytesOfLongConditionsGrowLinearly(t *testing.T) {
	source := growthTemplate(t)
	for _, c := range casefile.Fixed(t, conditionCases, 5) {
		t.Run(c[0], func(t *testing.T) {
			once, twice := bytesThroughCondition(t, source, c[1:], growthOperands), bytesThroughCondition(t, source, c[1:], 2*growthOperands)
			if twice > bytesLimit*once {
				t.Errorf(errBytes, growthOperands, once, 2*growthOperands, twice)
			}
		})
	}
}
