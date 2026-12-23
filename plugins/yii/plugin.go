package yii

import "github.com/stubbedev/phpkit/plugins"

const name = "yii"

func Plugin() plugins.Plugin {
	return plugins.Framework(name, Discover, packageYii2, packageDI).Reading(Reads)
}
