package mockery

import "github.com/stubbedev/phpkit/plugins"

const (
	name           = "mockery"
	packageMockery = "mockery/mockery"
)

func Plugin() plugins.Plugin { return plugins.Library(name, Extend, packageMockery).Running(calls()) }
