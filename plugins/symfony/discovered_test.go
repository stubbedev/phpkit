package symfony_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/token"
)

const (
	deepCases        = "deep.cases"
	deepGolden       = "testdata/deep.txt"
	findingsCompiled = "testdata/findings_compiled.txt"
	findingsYAML     = "testdata/findings_yaml.txt"
)

func TestFindings(t *testing.T) {
	p := load(t).project
	checkFindings(t, findingsCompiled, discover(t, p, compiled(t)))
	checkFindings(t, findingsYAML, discover(t, p))
}

func checkFindings(t *testing.T, path string, app *symfony.App) {
	t.Helper()
	var lines []string
	lines = codextest.AppendFindings(lines, app.Services())
	lines = codextest.AppendFindings(lines, app.Parameters())
	lines = codextest.AppendFindings(lines, app.Commands())
	lines = codextest.AppendFindings(lines, app.Forms())
	lines = codextest.AppendFindings(lines, app.Handlers())
	golden.Check(t, path, strings.Join(lines, token.TextNewline))
}

// TestServicesBehindManyAliases has a circle of aliases too.
func TestServicesBehindManyAliases(t *testing.T) {
	app := discover(t, codextest.Composer(t, casefile.Written(t, deepCases)).Project)
	golden.Check(t, deepGolden, strings.Join(codextest.AppendFindings(nil, app.Services()), token.TextNewline))
}
