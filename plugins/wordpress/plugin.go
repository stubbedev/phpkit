package wordpress

import "github.com/stubbedev/phpkit/plugins"

const (
	name             = "wordpress"
	packageCore      = "johnpbloch/wordpress-core"
	packageFull      = "roots/wordpress-full"
	packageNoContent = "roots/wordpress-no-content"

	configFile = "wp-config.php"
)

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageCore, packageFull, packageNoContent}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p)
		if err != nil {
			return plugins.Facts{}, err
		}
		stubs, err := app.Stubs(Core | WooCommerce)
		if err != nil {
			return plugins.Facts{}, err
		}
		return plugins.Facts{Declared: stubs, Excludes: app.Excludes(), LoadOrder: app.LoadOrder(), Extend: app.Extend, Calls: calls()}, nil
	}}.SetUpBy(plugins.EnvironmentFile, configFile)
}
