package codeigniter

import "github.com/stubbedev/phpkit/plugins"

const (
	name             = "codeigniter"
	packageFramework = "codeigniter4/framework"
)

func Plugin() plugins.Plugin {
	return plugins.Framework(name, Discover, packageFramework).Reading(Reads).SetUpBy(plugins.EnvironmentFile)
}
