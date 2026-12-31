package phpspec_test

import (
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/runnertest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/phpspec"
	"github.com/stubbedev/phpkit/tests"
)

const (
	onlyCases      = "only.cases"
	onlyFile       = "testdata/only.txt"
	testdata       = "testdata"
	fixtureClassic = "classic"
	fixtureModern  = "modern"
	foundSuffix    = ".txt"
	settingsSuffix = ".settings.txt"
	listedSuffix   = ".listed.txt"
	idCases        = "ids.cases"
	idFields       = 4
	titled         = `spec\Shop\OrderSpec::it has a total`
	titledMethod   = "it_has_a_total"
	errID          = "%s reads as %v, %t, want %v, %t"
	errWritten     = "%s is written as %s"
)

// The lists are of what PHPSpec ran: release 8 for the classes, and 9 for the scripts.
func TestTests(t *testing.T) {
	for _, name := range [...]string{fixtureClassic, fixtureModern} {
		t.Run(name, func(t *testing.T) {
			at := filepath.Join(testdata, name)
			p := runnertest.Open(t, at, phpspec.Plugin())
			runner, found := p.Tests(t)
			golden.Check(t, at+foundSuffix, p.Written(t, runner, found))
			p.CheckFiles(t)
			golden.Check(t, at+settingsSuffix, p.Settings(t, runner))
			p.CheckListed(t, at+listedSuffix)
		})
	}
}

func TestIDs(t *testing.T) {
	runner, _ := runnertest.Open(t, filepath.Join(testdata, fixtureClassic), phpspec.Plugin()).Tests(t)
	for _, c := range casefile.Fixed(t, idCases, idFields) {
		want, valid := tests.ID{Class: c[1], Name: c[2]}, casefile.Bool(t, c[3])
		got, ok := runner.Read(c[0])
		if got != want || ok != valid {
			t.Errorf(errID, c[0], got, ok, want, valid)
		}
		if ok && runner.Write(got) != c[0] {
			t.Errorf(errWritten, c[0], runner.Write(got))
		}
	}
	if got, ok := runner.Read(titled); !ok || got.Name != titledMethod {
		t.Errorf(errID, titled, got, ok, titledMethod, true)
	}
}

func TestOnly(t *testing.T) {
	runnertest.CheckOnly(t, onlyCases, onlyFile, func(p plugins.Project) tests.Runner { return phpspec.NewRunner(p) })
}
