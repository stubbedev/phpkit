package wordpress_test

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
			app := load(t, fixture).site
			var lines []string
			lines = codextest.AppendFindings(lines, app.Hooks())
			golden.Check(t, filepath.Join(testdata, fixture.name+findingsSuffix), strings.Join(lines, token.TextNewline))
		})
	}
}
