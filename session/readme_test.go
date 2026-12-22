package session_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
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
	goTool        = "go"
	goRun         = "run"
	errReadme     = "README.md does not show %s as it is"
	errRun        = "running %s: %v\n%s"
)

func TestReadmeExampleRuns(t *testing.T) {
	readme, err := os.ReadFile(readmeFile)
	if err != nil {
		t.Fatal(err)
	}
	example, err := os.ReadFile(exampleSource)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(readme, example) {
		t.Errorf(errReadme, exampleSource)
	}
	root := at(t, token.TextNone)
	var failed strings.Builder
	run := exec.Command(goTool, goRun, exampleSource, root, at(t, reportFile))
	run.Stderr = &failed
	out, err := run.Output()
	if err != nil {
		t.Fatalf(errRun, exampleSource, err, failed.String())
	}
	slashed := codextest.SlashPaths(string(out), at(t, invoiceFile), at(t, reportFile))
	golden.Check(t, exampleGolden, strings.ReplaceAll(slashed, filepath.ToSlash(root), fixture))
}
