package assert

import "github.com/stubbedev/phpkit/plugins"

const (
	name             = "assert"
	packageWebmozart = "webmozart/assert"
	packageBeberlei  = "beberlei/assert"
)

func Plugin() plugins.Plugin { return plugins.Library(name, Extend, packageWebmozart, packageBeberlei) }
