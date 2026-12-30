package symfony_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/plugins/twig"
)

const (
	namedApp    = "testdata/named"
	namedGolden = "testdata/named.txt"
)

func TestNames(t *testing.T) {
	namingtest.Check(t, namedApp, namedGolden, symfony.Plugin(), twig.Plugin())
}
