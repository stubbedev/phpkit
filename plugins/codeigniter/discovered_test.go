package codeigniter_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const findingsGolden = "testdata/findings.txt"

func TestFindings(t *testing.T) {
	_, _, app := discover(t)
	var lines []string
	lines = codextest.AppendFindings(lines, app.Models())
	lines = codextest.AppendFindings(lines, app.Columns(types.NewArena()))
	golden.Check(t, findingsGolden, strings.Join(lines, token.TextNewline))
}
