package phpunit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/runnertest"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/token"
)

const (
	projects       = "testdata/tests"
	settingsSuffix = ".settings.txt"
	foundSuffix    = ".txt"
	listedFile     = "listed.txt"
	errUnlisted    = "%s is found, but PHPUnit does not list it"
	errUnfound     = "PHPUnit lists %s, which is not found"
	errID          = "%s does not read as the ID of a test"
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
		golden.Check(t, name+settingsSuffix, p.Settings(t, runner))
	})
}

// The lists are what PHPUnit itself gives for --list-tests.
func TestTestsAreThoseThatPHPUnitLists(t *testing.T) {
	eachProject(t, func(t *testing.T, name string, p runnertest.Project) {
		runner, found := p.Tests(t)
		listed, err := os.ReadFile(filepath.Join(name, listedFile))
		if err != nil {
			t.Fatal(err)
		}
		runs := map[string]bool{}
		for line := range strings.Lines(string(listed)) {
			line = strings.TrimSuffix(line, token.TextNewline)
			id, ok := runner.Read(line)
			if !ok {
				t.Errorf(errID, line)
			}
			runs[runner.Write(id.Whole())] = true
		}
		for _, test := range found.Tests {
			id := runner.Write(test.ID)
			if !runs[id] {
				t.Errorf(errUnlisted, id)
			}
			delete(runs, id)
		}
		for id := range runs {
			t.Errorf(errUnfound, id)
		}
	})
}
