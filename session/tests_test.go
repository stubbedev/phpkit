package session_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/internal/runnertest"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/tests"
)

const (
	testsProject  = "../plugins/phpunit/testdata/tests/attributes"
	testsFile     = "tests/Unit/ProductTest.php"
	otherTests    = "testdata/tests/other.php.txt"
	otherFile     = "tests/Unit/Other@Test.php"
	otherCount    = 200
	testsRuns     = 20
	errTestsAlloc = "the tests of a file take %v allocations, and %v with %d other files"
	errNoTests    = "%s has no tests"
)

// TestTestsInAskForOneFile has the same cost whatever other files the project has.
func TestTestsInAskForOneFile(t *testing.T) {
	phpref.SkipPooledAllocs(t)
	p := runnertest.Open(t, testsProject, phpunit.Plugin())
	path := filepath.Join(p.Dir, testsFile)
	ask := func() {
		if err := p.Session.TestsIn(path, func(_ tests.Runner, found tests.Table) {
			if len(found.Tests) == 0 {
				t.Errorf(errNoTests, path)
			}
		}); err != nil {
			t.Fatal(err)
		}
	}
	ask()
	alone := testing.AllocsPerRun(testsRuns, ask)
	src, err := os.ReadFile(otherTests)
	if err != nil {
		t.Fatal(err)
	}
	for i := range otherCount {
		if _, err := p.Session.Set(filepath.Join(p.Dir, casefile.Numbered(otherFile, i)), casefile.Numbered(string(src), i)); err != nil {
			t.Fatal(err)
		}
	}
	ask()
	if among := testing.AllocsPerRun(testsRuns, ask); among > alone {
		t.Errorf(errTestsAlloc, alone, among, otherCount)
	}
}

// TestTestsWhileFilesCome asks for the tests while the project gets more files.
func TestTestsWhileFilesCome(t *testing.T) {
	p := runnertest.Open(t, testsProject, phpunit.Plugin())
	src, err := os.ReadFile(otherTests)
	if err != nil {
		t.Fatal(err)
	}
	var asking sync.WaitGroup
	asking.Go(func() {
		for range testsRuns {
			if err := p.Session.Tests(func(tests.Runner, tests.Table) {}); err != nil {
				t.Error(err)
			}
		}
	})
	for i := range testsRuns {
		if _, err := p.Session.Set(filepath.Join(p.Dir, casefile.Numbered(otherFile, i)), casefile.Numbered(string(src), i)); err != nil {
			t.Error(err)
		}
	}
	asking.Wait()
}
