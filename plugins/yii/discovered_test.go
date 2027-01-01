package yii_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/discovertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins/yii"
	"github.com/stubbedev/phpkit/token"
)

const (
	findingsSuffix  = "_findings.txt"
	includingCases  = "including.cases"
	includingGolden = "testdata/including.txt"
)

func TestFindings(t *testing.T) {
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			_, _, app := discover(t, fixture.name, fixture.analysed)
			checkFindings(t, filepath.Join(testdataDir, fixture.name+findingsSuffix), app)
		})
	}
}

// TestKeptFindings discovers the application with what was found in its files before.
func TestKeptFindings(t *testing.T) {
	checkFindings(t, filepath.Join(testdataDir, yii2App+findingsSuffix), discovertest.Anew(t, yii.Discover, project(t, yii2App).Project))
}

// TestBehaviorsOfIncludedFiles discovers classes that take behaviors from other files, also with what was found before.
func TestBehaviorsOfIncludedFiles(t *testing.T) {
	p := codextest.Composer(t, casefile.Written(t, includingCases)).Project
	app, err := yii.Discover(p)
	if err != nil {
		t.Fatal(err)
	}
	checkFindings(t, includingGolden, app)
	checkFindings(t, includingGolden, discovertest.Anew(t, yii.Discover, p))
}

func checkFindings(t *testing.T, path string, app *yii.App) {
	t.Helper()
	var lines []string
	lines = codextest.AppendFindings(lines, app.Components())
	lines = codextest.AppendFindings(lines, app.Definitions())
	lines = codextest.AppendFindings(lines, app.Identities())
	lines = codextest.AppendFindings(lines, app.Behaviors())
	lines = codextest.AppendFindings(lines, app.Relations())
	golden.Check(t, path, strings.Join(lines, token.TextNewline))
}
