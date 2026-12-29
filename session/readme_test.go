package session_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/readmetest"
	"github.com/stubbedev/phpkit/token"
)

const (
	exampleSource = "testdata/example/main.go"
	exampleGolden = "testdata/example.txt"
	askingSource  = "testdata/asking/main.go"
	askingProject = "testdata/asking/project"
	askingNewer   = "testdata/asking/newer"
	askingFile    = "testdata/asking/project/orders.php"
	askingGolden  = "testdata/asking.txt"
)

func TestReadmeExampleRuns(t *testing.T) {
	readmetest.Shows(t, exampleSource)
	root := at(t, token.TextNone)
	out := readmetest.Run(t, nil, exampleSource, root, at(t, reportFile))
	slashed := codextest.SlashPaths(out, at(t, invoiceFile), at(t, reportFile))
	golden.Check(t, exampleGolden, strings.ReplaceAll(slashed, filepath.ToSlash(root), fixture))
}

// TestReadmeQuestionsRun runs a program of which the README shows each function that asks something.
func TestReadmeQuestionsRun(t *testing.T) {
	readmetest.ShowsQuestions(t, askingSource)
	args := []string{askingProject, askingNewer, askingFile}
	for i, name := range args {
		path, err := filepath.Abs(name)
		if err != nil {
			t.Fatal(err)
		}
		args[i] = path
	}
	golden.Check(t, askingGolden, readmetest.Run(t, nil, askingSource, args...))
}
