package composer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	envAssign = string(rune(token.CharEquals))
	phpZero   = "0"
)

type environment map[string]string

func parseEnviron(environ []string) environment {
	env := make(environment, len(environ))
	for _, kv := range environ {
		if name, value, ok := strings.Cut(kv, envAssign); ok {
			env[envKey(name)] = value
		}
	}
	return env
}

func (e environment) get(name string) (string, bool) {
	v, ok := e[envKey(name)]
	return v, ok
}

func (e environment) truthy(name string) (string, bool) {
	v, ok := e.get(name)
	return v, ok && v != token.TextNone && v != phpZero
}
