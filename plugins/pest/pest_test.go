package pest_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/runnertest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/pest"
	"github.com/stubbedev/phpkit/tests"
)

const (
	onlyCases   = "only.cases"
	onlyFile    = "testdata/only.txt"
	fixture     = "testdata/project"
	foundFile   = "testdata/project.txt"
	listedFile  = "testdata/listed.txt"
	classCases  = "classes.cases"
	classFields = 3
	errClass    = "the class of %s is %q, %t, want %q, %t"
)

func TestTests(t *testing.T) {
	p := runnertest.Open(t, fixture, pest.Plugin())
	runner, found := p.Tests(t)
	golden.Check(t, foundFile, p.Written(t, runner, found))
	p.CheckFiles(t)
}

// The list is what Pest itself gives for --list-tests.
func TestTestsAreThoseThatPestLists(t *testing.T) {
	runnertest.Open(t, fixture, pest.Plugin()).CheckListed(t, listedFile)
}

func TestClassName(t *testing.T) {
	for _, c := range casefile.Fixed(t, classCases, classFields) {
		want, valid := c[1], casefile.Bool(t, c[2])
		if got, ok := pest.ClassName(c[0]); got != want || ok != valid {
			t.Errorf(errClass, c[0], got, ok, want, valid)
		}
	}
}

func TestOnly(t *testing.T) {
	runnertest.CheckOnly(t, onlyCases, onlyFile, func(p plugins.Project) tests.Runner { return pest.NewRunner(p) })
}
