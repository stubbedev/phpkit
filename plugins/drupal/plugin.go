package drupal

import (
	"errors"

	"github.com/stubbedev/phpkit/plugins"
)

const (
	name        = "drupal"
	packageCore = "drupal/core"

	siteSettings    = "sites/*/settings*.php"
	webSiteSettings = "*/" + siteSettings
)

// Plugin adds a Drupal site. A project that installs the core and has no site around it, as
// that of a module by itself, gets nothing.
func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageCore}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p)
		if errors.Is(err, ErrNoDrupal) {
			return plugins.Facts{}, nil
		}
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
		return plugins.Facts{Sources: sources, Extend: app.Extend, Calls: app.Calls(p)}, nil
	}}.SetUpBy(siteSettings, webSiteSettings)
}
