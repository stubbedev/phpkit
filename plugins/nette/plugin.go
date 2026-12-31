package nette

import "github.com/stubbedev/phpkit/plugins"

const (
	name                  = "nette"
	packageDI             = "nette/di"
	packageComponentModel = "nette/component-model"

	configs    = "config/*.neon"
	appConfigs = "app/" + configs
)

func Plugin() plugins.Plugin {
	return plugins.Framework(name, Discover, packageDI, packageComponentModel).SetUpBy(configs, appConfigs)
}
