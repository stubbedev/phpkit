package codeigniter_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/callingtest"
	"github.com/stubbedev/phpkit/plugins/codeigniter"
)

const (
	callsApp    = "testdata/calls"
	callsGolden = "testdata/calls.txt"
)

func TestCalls(t *testing.T) { callingtest.Check(t, callsApp, callsGolden, codeigniter.Plugin()) }
