package pest_test

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/stubbedev/phpkit/codex"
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
	codeDir     = "src"
	errParsed   = "%s declares no test and was parsed"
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

// noting is Pest's runner, which notes the files that it has parsed.
type noting struct {
	pest.Runner
	parsed *sync.Map
}

func (r noting) Open(cb *codex.Codebase, files tests.Files) (tests.Finder, error) {
	return r.Runner.Open(cb, notedFiles{files, r.parsed})
}

type notedFiles struct {
	tests.Files
	parsed *sync.Map
}

func (f notedFiles) File(path string) (tests.File, error) {
	f.parsed.Store(path, nil)
	return f.Files.File(path)
}

func TestTestsParseWhatWritesAFunctionOfPest(t *testing.T) {
	var parsed sync.Map
	p := runnertest.Open(t, fixture, plugins.Plugin{Name: pest.Plugin().Name, Discover: func(of plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Tests: noting{pest.NewRunner(of), &parsed}}, nil
	}})
	runner, found := p.Tests(t)
	golden.Check(t, foundFile, p.Written(t, runner, found))
	for _, path := range p.Session.Files() {
		if _, was := parsed.Load(path); was && filepath.Dir(path) == filepath.Join(p.Dir, codeDir) {
			t.Errorf(errParsed, path)
		}
	}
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
