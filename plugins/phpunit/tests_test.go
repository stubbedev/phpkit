package phpunit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/runnertest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/tests"
)

const (
	onlyCases      = "only.cases"
	onlyFile       = "testdata/only.txt"
	projects       = "testdata/tests"
	settingsSuffix = ".settings.txt"
	foundSuffix    = ".txt"
	listedFile     = "listed.txt"
)

func eachProject(t *testing.T, check func(t *testing.T, name string, p runnertest.Project)) {
	t.Helper()
	entries, err := os.ReadDir(projects)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			t.Run(entry.Name(), func(t *testing.T) {
				check(t, filepath.Join(projects, entry.Name()), runnertest.Open(t, filepath.Join(projects, entry.Name()), phpunit.Plugin()))
			})
		}
	}
}

func TestTests(t *testing.T) {
	eachProject(t, func(t *testing.T, name string, p runnertest.Project) {
		runner, found := p.Tests(t)
		golden.Check(t, name+foundSuffix, p.Written(t, runner, found))
		p.CheckFiles(t)
		golden.Check(t, name+settingsSuffix, p.Settings(t, runner))
	})
}

// The lists are what PHPUnit itself gives for --list-tests.
func TestTestsAreThoseThatPHPUnitLists(t *testing.T) {
	eachProject(t, func(t *testing.T, name string, p runnertest.Project) {
		p.CheckListed(t, filepath.Join(name, listedFile))
	})
}

func TestOnly(t *testing.T) {
	runnertest.CheckOnly(t, onlyCases, onlyFile, func(p plugins.Project) tests.Runner { return phpunit.NewRunner(p) })
}
