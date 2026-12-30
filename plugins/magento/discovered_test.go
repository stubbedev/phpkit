package magento_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const findingsGolden = "testdata/findings.txt"

func TestFindings(t *testing.T) {
	app := load(t).app
	var lines []string
	lines = codextest.AppendFindings(lines, app.Preferences())
	lines = codextest.AppendFindings(lines, app.ExtensionAttributes())
	golden.Check(t, findingsGolden, strings.Join(lines, token.TextNewline))
}
