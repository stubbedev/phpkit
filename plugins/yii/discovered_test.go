package yii_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const findingsSuffix = "_findings.txt"

func TestFindings(t *testing.T) {
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			_, _, app := discover(t, fixture.name, fixture.analysed)
			var lines []string
			lines = codextest.AppendFindings(lines, app.Components())
			lines = codextest.AppendFindings(lines, app.Definitions())
			lines = codextest.AppendFindings(lines, app.Identities())
			lines = codextest.AppendFindings(lines, app.Behaviors())
			lines = codextest.AppendFindings(lines, app.Relations())
			golden.Check(t, filepath.Join(testdataDir, fixture.name+findingsSuffix), strings.Join(lines, token.TextNewline))
		})
	}
}
