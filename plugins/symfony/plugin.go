package symfony

import "github.com/stubbedev/phpkit/plugins"

const (
	name = "symfony"
	// compiledName is of what is found next to a compiled container.
	compiledName           = name + "/compiled"
	packageFrameworkBundle = "symfony/framework-bundle"
)

func Plugin(options ...Option) plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageFrameworkBundle}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p, options...)
		if err != nil {
			return plugins.Facts{}, err
		}
		named, err := names(p)
		if err != nil {
			return plugins.Facts{}, err
		}
		return plugins.Facts{Extend: app.Extend, Names: named, Calls: app.calls(p)}, nil
	}, Reads: Reads}.SetUpBy(plugins.EnvironmentFiles)
}
