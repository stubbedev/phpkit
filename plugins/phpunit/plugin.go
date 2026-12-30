package phpunit

import "github.com/stubbedev/phpkit/plugins"

const (
	name           = "phpunit"
	packagePHPUnit = "phpunit/phpunit"
)

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packagePHPUnit}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Extend: Extend, Calls: calls(), Tests: NewRunner(p)}, nil
	}}
}
