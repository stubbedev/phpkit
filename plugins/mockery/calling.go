package mockery

import (
	"github.com/stubbedev/phpkit/internal/mocking"
	"github.com/stubbedev/phpkit/plugins/calling"
)

const (
	namespaceMockery    = `Mockery\`
	methodReceived      = "shouldHaveReceived"
	methodNotReceived   = "shouldNotHaveReceived"
	methodAllowsMocking = "shouldReceiveMessages"
)

// calls tells which methods the expectations of doubles are of.
func calls() calling.Rules {
	return calling.Rules{
		Own: []string{namespaceMockery},
		Code: []calling.Code{mocking.Doubles{
			Making:  []string{methodMock, methodSpy, methodNamedMock, methodPartialMock},
			Naming:  []string{methodShouldReceive, methodShouldNot, methodAllows, methodExpects, methodReceived, methodNotReceived, methodAllowsMocking},
			Opening: []string{methodShouldReceive, methodShouldNot, methodAllows, methodExpects, methodReceived, methodNotReceived},
		}.Code()},
	}
}
