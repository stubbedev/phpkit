package symfony

import "github.com/stubbedev/phpkit/plugins"

const (
	name                   = "symfony"
	packageFrameworkBundle = "symfony/framework-bundle"
)

func Plugin(options ...Option) plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageFrameworkBundle}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p, options...)
		if err != nil {
			return plugins.Facts{}, err
		}
		return plugins.Facts{Extend: app.Extend, Names: names(p.Host.FS, p.Autoload.Dir()), Calls: app.calls(p)}, nil
	}, Reads: Reads}.SetUpBy(plugins.EnvironmentFiles)
}
