package doctrine_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const findingsGolden = "testdata/findings.txt"

func TestFindings(t *testing.T) {
	_, _, app := discover(t)
	var lines []string
	lines = codextest.AppendFindings(lines, app.Entities())
	golden.Check(t, findingsGolden, strings.Join(lines, token.TextNewline))
}
