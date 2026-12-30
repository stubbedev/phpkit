package wordpress_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/callingtest"
	"github.com/stubbedev/phpkit/plugins/wordpress"
)

const (
	callsApp    = "testdata/calls"
	callsGolden = "testdata/calls.txt"
)

func TestCalls(t *testing.T) { callingtest.Check(t, callsApp, callsGolden, wordpress.Plugin()) }
