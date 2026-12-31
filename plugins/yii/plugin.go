package yii

import "github.com/stubbedev/phpkit/plugins"

const (
	name = "yii"

	configLocal    = "config/*-local.php"
	appConfigLocal = "*/" + configLocal
)

func Plugin() plugins.Plugin {
	return plugins.Framework(name, Discover, packageYii2, packageDI).Reading(Reads).SetUpBy(plugins.EnvironmentFile, configLocal, appConfigLocal)
}
