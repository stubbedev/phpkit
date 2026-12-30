// Package naming has what frameworks name in strings, as config('app.name') does: configuration
// keys, routes, views and the like. A plugin says where such names are given and which parameters
// take one.
package naming

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
)

type Kind uint8

const (
	Config Kind = iota
	Route
	View
	Translation
	// Environment is of a variable of the environment.
	Environment
	kinds
)

const (
	textConfig      = "config key"
	textRoute       = "route"
	textView        = "view"
	textTranslation = "translation"
	textEnvironment = "environment variable"
)

var kindTexts = [kinds]string{Config: textConfig, Route: textRoute, View: textView, Translation: textTranslation, Environment: textEnvironment}

func (k Kind) String() string { return kindTexts[k] }

// Add takes a name and where a file gives it, which is nowhere for one that the whole file has.
type Add func(name string, at ast.Span)

// Code finds names in the PHP files of a project.
type Code struct {
	Kind Kind
	// In tells whether a file may give names, by its path and text.
	In   func(path, src string) bool
	Read func(f *phpfile.File, add Add)
}

// Files finds names in files that are no PHP of the project.
type Files struct {
	Kind Kind
	// List gives the files that there are at the time.
	List func() ([]string, error)
	// Read asks for the text of a file only if the names are not those of its path.
	Read func(path string, text func() (string, error), add Add) error
}

// Taker is a parameter that takes a name, by its position. Class is the one that declares the
// method, or a facade, and none for a function.
type Taker struct {
	Kind            Kind
	Class, Function string
	Parameter       int
}

// Names is what a plugin knows of names.
type Names struct {
	Code   []Code
	Files  []Files
	Takers []Taker
}
