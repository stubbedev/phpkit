package magento

import "github.com/stubbedev/phpkit/plugins"

const (
	name             = "magento"
	packageFramework = "magento/framework"

	deployment = "app/etc/*.php"
)

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageFramework}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p)
		if err != nil {
			return plugins.Facts{}, err
		}
		return plugins.Facts{Classes: app.Classes, Extend: app.Extend, Calls: app.Calls(p)}, nil
	}}.SetUpBy(deployment)
}
