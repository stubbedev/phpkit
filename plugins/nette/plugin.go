package nette

import "github.com/stubbedev/phpkit/plugins"

const (
	name                  = "nette"
	packageDI             = "nette/di"
	packageComponentModel = "nette/component-model"
)

func Plugin() plugins.Plugin {
	return plugins.Framework(name, Discover, packageDI, packageComponentModel)
}
