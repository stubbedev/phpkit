package drupal

import "github.com/stubbedev/phpkit/plugins"

const (
	name        = "drupal"
	packageCore = "drupal/core"
)

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageCore}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p)
		if err != nil {
			return plugins.Facts{}, err
		}
		if err := app.Register(p.Autoload); err != nil {
			return plugins.Facts{}, err
		}
		sources, err := app.Sources(p.Host.FS)
		if err != nil {
			return plugins.Facts{}, err
		}
		return plugins.Facts{Sources: sources, Extend: app.Extend}, nil
	}}
}
