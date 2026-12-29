package session_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	readmeFile    = "../README.md"
	exampleSource = "testdata/example/main.go"
	exampleGolden = "testdata/example.txt"
	askingSource  = "testdata/asking/main.go"
	askingProject = "testdata/asking/project"
	askingNewer   = "testdata/asking/newer"
	askingFile    = "testdata/asking/project/orders.php"
	askingGolden  = "testdata/asking.txt"
	askingExample = `(?ms)^// [^\n]*\nfunc .*?^}\n`
	goTool        = "go"
	goRun         = "run"
	errReadme     = "README.md does not show %s as it is"
	errRun        = "running %s: %v\n%s"
)

func readmeShows(t *testing.T, examples ...[]byte) {
	t.Helper()
	readme, err := os.ReadFile(readmeFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, example := range examples {
		if !bytes.Contains(readme, example) {
			t.Errorf(errReadme, example)
		}
	}
}

func readExample(t *testing.T, source string) []byte {
	t.Helper()
	example, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	return example
}

func runExample(t *testing.T, source string, args ...string) string {
	t.Helper()
	var failed strings.Builder
	run := exec.Command(goTool, append([]string{goRun, source}, args...)...)
	run.Stderr = &failed
	out, err := run.Output()
	if err != nil {
		t.Fatalf(errRun, source, err, failed.String())
	}
	return string(out)
}

func TestReadmeExampleRuns(t *testing.T) {
	readmeShows(t, readExample(t, exampleSource))
	root := at(t, token.TextNone)
	out := runExample(t, exampleSource, root, at(t, reportFile))
	slashed := codextest.SlashPaths(out, at(t, invoiceFile), at(t, reportFile))
	golden.Check(t, exampleGolden, strings.ReplaceAll(slashed, filepath.ToSlash(root), fixture))
}

// TestReadmeQuestionsRun runs a program of which the README shows each function that asks something.
func TestReadmeQuestionsRun(t *testing.T) {
	questions := regexp.MustCompile(askingExample).FindAll(readExample(t, askingSource), -1)
	if len(questions) == 0 {
		t.Fatalf(errReadme, askingSource)
	}
	readmeShows(t, questions...)
	args := []string{askingProject, askingNewer, askingFile}
	for i, name := range args {
		path, err := filepath.Abs(name)
		if err != nil {
			t.Fatal(err)
		}
		args[i] = path
	}
	golden.Check(t, askingGolden, runExample(t, askingSource, args...))
}
