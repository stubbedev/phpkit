package laravel

import (
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
)

const name = "laravel"

func Plugin(options ...Option) plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{discovery.FrameworkPackage}, Languages: plugins.Languages{{Name: blade.Name, Extension: blade.Extension, PHP: true, Lex: blade.Lexer(blade.Custom{})}}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p, options...)
		if err != nil {
			return plugins.Facts{}, err
		}
		aliases, err := app.installed.Aliases()
		if err != nil {
			return plugins.Facts{}, err
		}
		templates, err := app.templates(p.Host.FS)
		if err != nil {
			return plugins.Facts{}, err
		}
		names, err := app.names(p, app.templating)
		if err != nil {
			return plugins.Facts{}, err
		}
		return plugins.Facts{Declared: []plugins.Source{{Path: discovery.Path, Src: aliases.Source()}, {Path: blade.Path, Src: app.directives.Declarations()}}, Extend: app.Extend, Names: names, Templates: templates, Calls: app.calls(), Told: app.told()}, nil
	}, Reads: Reads}.SetUpBy(plugins.EnvironmentFiles)
}
