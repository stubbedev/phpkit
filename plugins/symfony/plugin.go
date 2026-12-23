package symfony

import "github.com/stubbedev/phpkit/plugins"

const (
	name                   = "symfony"
	packageFrameworkBundle = "symfony/framework-bundle"
)

func Plugin(options ...Option) plugins.Plugin {
	return plugins.Framework(name, func(p plugins.Project) (*App, error) { return Discover(p, options...) }, packageFrameworkBundle).Reading(Reads)
}
