package cakephp

import "github.com/stubbedev/phpkit/plugins"

const (
	name           = "cakephp"
	packageCakePHP = "cakephp/cakephp"

	configEnvironment = "config/" + plugins.EnvironmentFile
	configLocal       = "config/app_local.php"
)

func Plugin() plugins.Plugin {
	return plugins.Framework(name, Discover, packageCakePHP).Reading(Reads).SetUpBy(configEnvironment, configLocal)
}
