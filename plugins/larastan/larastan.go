// Package larastan has the types that Larastan adds to those of docblocks.
package larastan

import (
	_ "embed"

	"github.com/stubbedev/phpkit/plugins"
)

const (
	name          = "larastan"
	packageNow    = "larastan/larastan"
	packageBefore = "nunomaduro/larastan"

	typesPath  = "larastan://types.php"
	classTypes = `Larastan\Types`
)

// types declares them as aliases. A collection or builder that a model has of its own is not told
// apart from that of Eloquent.
//
//go:embed types.php.stub
var types string

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageNow, packageBefore}, Discover: func(plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Declared: []plugins.Source{{Path: typesPath, Src: types}}, Aliases: []string{classTypes}}, nil
	}}
}
