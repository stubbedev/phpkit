// Package twig tells what the templates of Twig mean: what their filters, functions, tests and tags run,
// those of an application too, which members a name may stand for, and which files are templates.
package twig

import (
	_ "embed"

	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
)

const (
	name        = "twig"
	packageTwig = "twig/twig"
)

const (
	languagePath   = "twig://language.php"
	componentsPath = "twig://components.php"
)

// language declares what Twig has itself, a kind of it in each namespace.
//
//go:embed language.php.stub
var language string

// languageOfComponents declares what components add to that.
//
//go:embed components.php.stub
var languageOfComponents string

func isLanguage(path string) bool { return path == languagePath || path == componentsPath }

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageTwig}, Languages: plugins.Languages{{Name: name, Extension: syntax.Extension, Lex: syntax.Lexer(syntax.Additions{})}}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		app, err := Discover(p)
		if err != nil {
			return plugins.Facts{}, err
		}
		templates, err := app.templates(p.Host.FS)
		if err != nil {
			return plugins.Facts{}, err
		}
		declared := []plugins.Source{{Path: languagePath, Src: language}}
		if app.additions.Components != nil {
			declared = append(declared, plugins.Source{Path: componentsPath, Src: languageOfComponents})
		}
		return plugins.Facts{Declared: declared, Extend: app.Extend, Names: app.names(p.Host.FS), Templates: templates, Calls: calls()}, nil
	}, Reads: Reads}
}
