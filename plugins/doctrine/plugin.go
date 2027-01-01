package doctrine

import "github.com/stubbedev/phpkit/plugins"

const (
	name       = "doctrine"
	packageORM = "doctrine/orm"
	packageODM = "doctrine/mongodb-odm"
)

func Plugin() plugins.Plugin {
	return plugins.Framework(name, Discover, packageORM, packageODM).Reading(Reads)
}
