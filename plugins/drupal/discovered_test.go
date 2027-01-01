package drupal_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/discovertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins/drupal"
	"github.com/stubbedev/phpkit/token"
)

const (
	deepCases      = "deep.cases"
	deepGolden     = "testdata/deep.txt"
	findingsGolden = "testdata/findings.txt"
)

func TestFindings(t *testing.T) {
	_, app := discover(t)
	checkFindings(t, app)
}

// TestKeptFindings discovers the site with what was found in its files before.
func TestKeptFindings(t *testing.T) {
	checkFindings(t, discovertest.Anew(t, drupal.Discover, codextest.Composer(t, fixture).Project))
}

func checkFindings(t *testing.T, app *drupal.App) {
	t.Helper()
	var lines []string
	lines = codextest.AppendFindings(lines, app.Services())
	lines = codextest.AppendFindings(lines, app.EntityTypes())
	lines = codextest.AppendFindings(lines, app.Hooks())
	lines = codextest.AppendFindings(lines, app.HookMethods())
	golden.Check(t, findingsGolden, strings.Join(lines, token.TextNewline))
}

// TestServicesBehindManyAliases has a circle of aliases too.
func TestServicesBehindManyAliases(t *testing.T) {
	app, err := drupal.Discover(codextest.Composer(t, casefile.Written(t, deepCases)).Project)
	if err != nil {
		t.Fatal(err)
	}
	golden.Check(t, deepGolden, strings.Join(codextest.AppendFindings(nil, app.Services()), token.TextNewline))
}
