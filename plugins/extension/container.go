package extension

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	ClassPsrContainer    = `Psr\Container\ContainerInterface`
	ServicesKey          = "services"
	ServiceClassKey      = "class"
	ServiceAliasKey      = "alias"
	ServiceReference     = "@"
	ParameterMark        = "%"
	PrivateServicePrefix = "_"
)

// IsServiceID tells an id from the defaults of a file and the namespaces that it registers.
func IsServiceID(key string) bool {
	return !strings.HasPrefix(key, PrivateServicePrefix) && !strings.HasSuffix(key, token.TextNamespaceSeparator)
}
