package symfony_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/callingtest"
	"github.com/stubbedev/phpkit/internal/discovertest"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/plugins/twig"
)

const (
	callsApp    = "testdata/calls"
	callsGolden = "testdata/calls.txt"
)

func TestCalls(t *testing.T) {
	callingtest.Check(t, callsApp, callsGolden, symfony.Plugin(), twig.Plugin())
	callingtest.Check(t, callsApp, callsGolden, discovertest.Again(symfony.Plugin()), discovertest.Again(twig.Plugin()))
}
