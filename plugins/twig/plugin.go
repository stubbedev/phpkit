// Package twig tells what the templates of Twig mean: what their filters, functions, tests and tags run,
// those of an application too, which members a name may stand for, and which files are templates.
package twig

import (
	_ "embed"

	"github.com/stubbedev/phpkit/plugins"
)

const (
	name        = "twig"
	packageTwig = "twig/twig"
)

const languagePath = "twig://language.php"

// language declares what Twig has itself, a kind of it in each namespace.
//
//go:embed language.php.stub
var language string

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageTwig}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p)
		if err != nil {
			return plugins.Facts{}, err
		}
		templates, err := app.templates(p.Host.FS)
		if err != nil {
			return plugins.Facts{}, err
		}
		return plugins.Facts{Declared: []plugins.Source{{Path: languagePath, Src: language}}, Extend: app.Extend, Names: app.names(p.Host.FS), Templates: templates}, nil
	}, Reads: Reads}
}
