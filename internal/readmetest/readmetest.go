// Package readmetest checks that the documentation shows the examples that the tests run.
package readmetest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/phpref"
)

const (
	readmeFile = "README.md"
	question   = `(?ms)^// [^\n]*\nfunc .*?^}\n`
	goTool     = "go"
	goRun      = "run"
	docsFiles  = "docs/*.md"
	errReadme  = "neither README.md nor docs shows %s as it is"
	errRun     = "running %s: %v\n%s"
)

// Shows checks that the documentation has a program as it is.
func Shows(t *testing.T, source string) {
	t.Helper()
	shows(t, read(t, source))
}

// ShowsQuestions checks that the documentation has each function of a program that a one-line question
// is above.
func ShowsQuestions(t *testing.T, source string) {
	t.Helper()
	questions := regexp.MustCompile(question).FindAll(read(t, source), -1)
	if len(questions) == 0 {
		t.Fatalf(errReadme, source)
	}
	shows(t, questions...)
}

// Run gives what a program prints, which gets the variables of env besides those of the test.
func Run(t *testing.T, env []string, source string, args ...string) string {
	t.Helper()
	var failed strings.Builder
	run := exec.Command(goTool, append([]string{goRun, source}, args...)...) //nolint:gosec // the tests run their own examples
	run.Env = append(os.Environ(), env...)
	run.Stderr = &failed
	out, err := run.Output()
	if err != nil {
		t.Fatalf(errRun, source, err, failed.String())
	}
	return string(out)
}

func shows(t *testing.T, examples ...[]byte) {
	t.Helper()
	pages, err := filepath.Glob(filepath.Join(phpref.Root(), docsFiles))
	if err != nil {
		t.Fatal(err)
	}
	documented := read(t, filepath.Join(phpref.Root(), readmeFile))
	for _, page := range pages {
		documented = append(documented, read(t, page)...)
	}
	for _, example := range examples {
		if !bytes.Contains(documented, example) {
			t.Errorf(errReadme, example)
		}
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	content, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	return content
}
