package codeception_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/runnertest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/codeception"
	"github.com/stubbedev/phpkit/tests"
)

const (
	deepCases     = "deep.cases"
	deepFile      = "testdata/deep.txt"
	circularCases = "circular.cases"
	presetCases   = "presets.cases"
	onlyCases     = "only.cases"
	onlyFile      = "testdata/only.txt"
	fixture       = "testdata/project"
	fixtureUnread = "testdata/unread"
	foundFile     = "testdata/project.txt"
	settingsFile  = "testdata/settings.txt"
	listedFile    = "testdata/listed.txt"
	idCases       = "ids.cases"
	idFields      = 5
	errID         = "%s reads as %v, %t, want %v, %t"
	errWritten    = "%s is written as %s"
	errRead       = "the settings of %s were read"
)

func TestTests(t *testing.T) {
	p := runnertest.Open(t, fixture, codeception.Plugin())
	runner, found := p.Tests(t)
	golden.Check(t, foundFile, p.Written(t, runner, found))
	p.CheckFiles(t)
	golden.Check(t, settingsFile, p.Settings(t, runner))
}

// The list is of the signatures that Codeception's own loader gives.
func TestTestsAreThoseThatCodeceptionLoads(t *testing.T) {
	runnertest.Open(t, fixture, codeception.Plugin()).CheckListed(t, listedFile)
}

func TestSettingsWithAParameter(t *testing.T) {
	runner, _ := runnertest.Open(t, fixtureUnread, codeception.Plugin()).Tests(t)
	if _, err := runner.Settings(); err == nil {
		t.Errorf(errRead, fixtureUnread)
	}
}

func TestIDs(t *testing.T) {
	runner, _ := runnertest.Open(t, fixture, codeception.Plugin()).Tests(t)
	for _, c := range casefile.Fixed(t, idCases, idFields) {
		want, valid := tests.ID{Class: c[1], Name: c[2], Data: c[3]}, casefile.Bool(t, c[4])
		got, ok := runner.Read(c[0])
		if got != want || ok != valid {
			t.Errorf(errID, c[0], got, ok, want, valid)
		}
		if ok && runner.Write(got) != c[0] {
			t.Errorf(errWritten, c[0], runner.Write(got))
		}
	}
}

func TestOnly(t *testing.T) {
	runnertest.CheckOnly(t, onlyCases, onlyFile, func(p plugins.Project) tests.Runner { return codeception.NewRunner(p) })
}

func TestSettingsThatIncludeManyProjects(t *testing.T) {
	p := runnertest.Open(t, casefile.Written(t, deepCases), codeception.Plugin())
	runner, _ := p.Tests(t)
	golden.Check(t, deepFile, p.Settings(t, runner))
}

func TestSettingsThatLeadBackToThemselves(t *testing.T) {
	for _, cases := range [...]string{circularCases, presetCases} {
		runner, _ := runnertest.Open(t, casefile.Written(t, cases), codeception.Plugin()).Tests(t)
		if _, err := runner.Settings(); err == nil {
			t.Errorf(errRead, cases)
		}
	}
}
