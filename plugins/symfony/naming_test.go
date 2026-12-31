package symfony_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/plugins/twig"
	"github.com/stubbedev/phpkit/token"
)

const (
	namedApp    = "testdata/named"
	namedGolden = "testdata/named.txt"

	composedApp    = "testdata/routed"
	composedNames  = "testdata/routed.txt"
	composedIssues = "testdata/routed_findings.txt"
)

func TestNames(t *testing.T) {
	namingtest.Check(t, namedApp, namedGolden, symfony.Plugin(), twig.Plugin())
}

// TestComposedNames has names of configuration in PHP and XML, of files that others import and of bundles.
func TestComposedNames(t *testing.T) {
	namingtest.Check(t, composedApp, composedNames, symfony.Plugin())
}

func TestUnknownRoutes(t *testing.T) {
	namingtest.CheckIssues(t, composedApp, token.TextSourceExtension, composedIssues, symfony.Plugin())
}
