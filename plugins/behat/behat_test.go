package behat_test

import (
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/runnertest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/behat"
	"github.com/stubbedev/phpkit/tests"
)

const (
	deepCases     = "deep.cases"
	deepFile      = "testdata/deep.txt"
	circularCases = "circular.cases"
	onlyCases     = "only.cases"
	onlyFile      = "testdata/only.txt"
	fixture       = "testdata/project"
	fixtureOlder  = "testdata/older"
	fixtureUnread = "testdata/unread"
	foundFile     = "testdata/project.txt"
	olderFile     = "testdata/older.txt"
	settingsFile  = "testdata/settings.txt"
	errorFile     = "testdata/unread.txt"
	listedFile    = "testdata/listed.txt"
	idCases       = "ids.cases"
	idFields      = 4
	errID         = "%s reads as %v, %t, want %v, %t"
	errWritten    = "%s is written as %s"
	errRead       = "the settings of %s were read"
	lineEnd       = "\n"
)

func TestTests(t *testing.T) {
	p := runnertest.Open(t, fixture, behat.Plugin())
	runner, found := p.Tests(t)
	golden.Check(t, foundFile, p.Written(t, runner, found))
	p.CheckFiles(t)
	golden.Check(t, settingsFile, p.Settings(t, runner))
}

// The list is what Behat keeps to run again when every scenario fails.
func TestTestsAreThoseThatBehatRuns(t *testing.T) {
	runnertest.Open(t, fixture, behat.Plugin()).CheckListed(t, listedFile)
}

func TestSettingsInYAML(t *testing.T) {
	p := runnertest.Open(t, fixtureOlder, behat.Plugin())
	runner, _ := p.Tests(t)
	golden.Check(t, olderFile, p.Settings(t, runner))
}

func TestSettingsThatOnlyRunningTells(t *testing.T) {
	p := runnertest.Open(t, fixtureUnread, behat.Plugin())
	runner, _ := p.Tests(t)
	_, err := runner.Settings()
	if err == nil {
		t.Fatalf(errRead, fixtureUnread)
	}
	golden.Check(t, errorFile, filepath.Base(err.Error())+lineEnd)
}

func TestIDs(t *testing.T) {
	runner, _ := runnertest.Open(t, fixture, behat.Plugin()).Tests(t)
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
}

func TestOnly(t *testing.T) {
	runnertest.CheckOnly(t, onlyCases, onlyFile, func(p plugins.Project) tests.Runner { return behat.NewRunner(p) })
}

func TestSettingsThatManyFilesImport(t *testing.T) {
	p := runnertest.Open(t, casefile.Written(t, deepCases), behat.Plugin())
	runner, _ := p.Tests(t)
	golden.Check(t, deepFile, p.Settings(t, runner))
}

func TestSettingsThatImportThemselves(t *testing.T) {
	runner, _ := runnertest.Open(t, casefile.Written(t, circularCases), behat.Plugin()).Tests(t)
	if _, err := runner.Settings(); err == nil {
		t.Errorf(errRead, circularCases)
	}
}
