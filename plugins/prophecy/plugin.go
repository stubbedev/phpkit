package prophecy

import "github.com/stubbedev/phpkit/plugins"

const (
	name            = "prophecy"
	packageProphecy = "phpspec/prophecy"
)

func Plugin() plugins.Plugin { return plugins.Library(name, Extend, packageProphecy) }
