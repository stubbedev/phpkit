package cakephp

import "github.com/stubbedev/phpkit/plugins"

const (
	name           = "cakephp"
	packageCakePHP = "cakephp/cakephp"
)

func Plugin() plugins.Plugin { return plugins.Framework(name, Discover, packageCakePHP).Reading(Reads) }
