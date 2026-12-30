package shopware_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/shopware"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/plugins/twig"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
)

const (
	app          = "testdata/app"
	namesGolden  = "testdata/names.txt"
	issuesGolden = "testdata/issues.txt"
)

func TestNames(t *testing.T) {
	namingtest.Check(t, app, namesGolden, twig.Plugin(), shopware.Plugin())
}

// TestIssues has what is reported in templates that get their variables through the tags.
func TestIssues(t *testing.T) {
	namingtest.CheckIssues(t, app, syntax.Extension, issuesGolden, symfony.Plugin(), twig.Plugin(), shopware.Plugin())
}
