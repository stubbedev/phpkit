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
	// Service is of what a container of services gives by its id.
	Service
	Parameter
	NumKinds
)

const (
	textConfig      = "config key"
	textRoute       = "route"
	textView        = "view"
	textTranslation = "translation"
	textEnvironment = "environment variable"
	textService     = "service"
	textParameter   = "parameter"
)

var kindTexts = [NumKinds]string{Config: textConfig, Route: textRoute, View: textView, Translation: textTranslation, Environment: textEnvironment, Service: textService, Parameter: textParameter}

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

// Text reads the text of a file.
type Text func() (string, error)

// Files finds names in files that are no PHP of the project.
type Files struct {
	Kind Kind
	// List gives the files that there are at the time.
	List func() ([]string, error)
	// Read asks for the text of a file only if the names are not those of its path.
	Read func(path string, text Text, add Add) error
}

// Taker is a parameter that takes a name, by its position. Class is the one that declares the
// method, a facade or an attribute, and none for a function.
type Taker struct {
	Kind            Kind
	Class, Function string
	Parameter       int
}

// Taking is a parameter of some functions, each of some classes, that takes a name.
type Taking struct {
	Kind               Kind
	Parameter          int
	Classes, Functions []string
}

// Takers gives the parameters one by one.
func Takers(takings []Taking) (all []Taker) {
	for _, t := range takings {
		for _, class := range t.Classes {
			for _, function := range t.Functions {
				all = append(all, Taker{Kind: t.Kind, Class: class, Function: function, Parameter: t.Parameter})
			}
		}
	}
	return all
}

// Names is what a plugin knows of names.
type Names struct {
	Code   []Code
	Files  []Files
	Takers []Taker
}
