package phpunit_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/callingtest"
	"github.com/stubbedev/phpkit/plugins/phpunit"
)

const (
	callsApp    = "testdata/calls"
	callsGolden = "testdata/calls.txt"
)

func TestCalls(t *testing.T) { callingtest.Check(t, callsApp, callsGolden, phpunit.Plugin()) }
