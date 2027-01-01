package cakephp_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/discovertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins/cakephp"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const findingsGolden = "testdata/findings.txt"

func TestFindings(t *testing.T) {
	_, _, app := discover(t)
	checkFindings(t, app)
}

// TestKeptFindings discovers the application with what was found in its files before.
func TestKeptFindings(t *testing.T) {
	checkFindings(t, discovertest.Anew(t, cakephp.Discover, codextest.Composer(t, fixture).Project))
}

func checkFindings(t *testing.T, app *cakephp.App) {
	t.Helper()
	var lines []string
	lines = codextest.AppendFindings(lines, app.Tables())
	lines = codextest.AppendFindings(lines, app.Columns(types.NewArena()))
	golden.Check(t, findingsGolden, strings.Join(lines, token.TextNewline))
}
