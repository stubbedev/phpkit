package laminas

import "github.com/stubbedev/phpkit/plugins"

const (
	name                  = "laminas"
	packageServiceManager = "laminas/laminas-servicemanager"
)

func Plugin() plugins.Plugin { return plugins.Framework(name, Discover, packageServiceManager) }
