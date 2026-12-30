package pint_test

import (
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/readmetest"
)

const (
	exampleSource  = "testdata/example/main.go"
	exampleProject = "testdata/example/project"
	exampleFile    = "Order.php"
	exampleGolden  = "testdata/example.txt"
)

func TestDocumentedExampleRuns(t *testing.T) {
	readmetest.Shows(t, exampleSource)
	root, err := filepath.Abs(exampleProject)
	if err != nil {
		t.Fatal(err)
	}
	golden.Check(t, exampleGolden, readmetest.Run(t, nil, exampleSource, root, exampleFile))
}
