package tests_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/tests"
)

const (
	patternCases  = "patterns.cases"
	patternFields = 5
	errHas        = "%+v has %s: %t, want %t"
)

func TestPatternHas(t *testing.T) {
	for _, c := range casefile.Fixed(t, patternCases, patternFields) {
		pattern, file, want := tests.Pattern{Path: c[0], Prefix: c[1], Suffix: c[2]}, c[3], casefile.Bool(t, c[4])
		if got := pattern.Has(file); got != want {
			t.Errorf(errHas, pattern, file, got, want)
		}
	}
}
