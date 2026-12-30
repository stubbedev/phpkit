// Package naming has what frameworks name in strings, as config('app.name') does: configuration
// keys, routes, views and the like. A plugin says where such names are given and which parameters
// take one.
package naming

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/types"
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
	// Component is of what a tag of a template stands for, as card in <x-card>.
	Component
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
	textComponent   = "component"
)

var kindTexts = [NumKinds]string{Config: textConfig, Route: textRoute, View: textView, Translation: textTranslation, Environment: textEnvironment, Service: textService, Parameter: textParameter, Component: textComponent}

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
	// Templates tells that these are templates, whose names follow from their paths.
	Templates bool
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
	Rendering       Rendering
}

// Rendering tells whether what takes the name of a template renders it, and with which variables.
type Rendering struct {
	Renders bool
	// Variables is the parameter that takes the variables by their names, if any.
	Variables int
	Scope     Scope
	// Closing is an argument with which nothing of the Scope is passed, if there is one.
	Closing string
	// Scoping is the parameter that tells whether the Scope is passed, if any.
	Scoping int
	// Returned tells that the variables are what the method returns that has the attribute.
	Returned bool
}

// Scope tells which variables of the code that renders a template are passed too.
type Scope uint8

const (
	ScopeNone Scope = iota
	ScopeOfCall
	// ScopeOfEnd is of what a file renders once all of it has run.
	ScopeOfEnd
)

// Taking is a parameter of some functions, each of some classes, that takes a name.
type Taking struct {
	Kind               Kind
	Parameter          int
	Classes, Functions []string
	Rendering          Rendering
}

// Takers gives the parameters one by one.
func Takers(takings []Taking) (all []Taker) {
	for _, t := range takings {
		for _, class := range t.Classes {
			for _, function := range t.Functions {
				all = append(all, Taker{Kind: t.Kind, Class: class, Function: function, Parameter: t.Parameter, Rendering: t.Rendering})
			}
		}
	}
	return all
}

// Tag is markup that a component stands for, as <x-card title="a"> is. It renders the template of
// that name, unless one of the Classes is declared, which renders what it likes.
type Tag struct {
	// At is where the name of the component is written.
	At      ast.Span
	Classes []string
	Passed  []TagVariable
	// Open tells that more may be passed than is written.
	Open bool
}

// TagVariable is one that a tag passes: the value of the expression at a place, or else a type.
type TagVariable struct {
	Name string
	At   ast.Span
	Type func(*types.Arena) types.Type
}

// Owner is a class whose objects pass what they have themselves to the templates that they render,
// over what is passed by that name else.
type Owner struct {
	Class string
	// Methods are those that give what is rendered, in lower case.
	Methods []string
	// Passes gives what the template has of a member of a class that extends this one, if any.
	Passes func(dst *types.Arena, of codex.Class, member codex.Lookup) (types.Type, bool)
}

// Names is what a plugin knows of names.
type Names struct {
	Code   []Code
	Files  []Files
	Takers []Taker
	// Adding are the methods of what a rendering call gives that pass more variables: one by its
	// name and value, or an array of them.
	Adding []string
	// Shared are the variables that the framework gives each template anew, so that they are not
	// passed on with others of a scope.
	Shared []string
	// Tags reads the markup of a template that components stand for.
	Tags func(src string) []Tag
	// Defaults are the functions with an array of the variables that a template takes: those
	// with a key have its value where nothing is passed, or null.
	Defaults []string
	// Setting are the functions that set variables of a template whatever is passed: the one that
	// a string names, or those of an array.
	Setting []string
	Owners  []Owner
}
