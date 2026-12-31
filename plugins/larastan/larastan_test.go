package larastan_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/larastan"
	"github.com/stubbedev/phpkit/token"
)

const (
	app          = "testdata/app"
	issuesGolden = "testdata/issues.txt"
)

func TestIssues(t *testing.T) {
	namingtest.CheckIssues(t, app, token.TextSourceExtension, issuesGolden, larastan.Plugin())
}
