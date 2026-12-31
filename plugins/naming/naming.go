// Package naming has what frameworks name in strings, as config('app.name') does: configuration
// keys, routes, views and the like. A plugin says where such names are given and which parameters
// take one.
package naming

import (
	"github.com/stubbedev/phpkit/analyzer"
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
	// Macro is of what a template declares to be called with arguments.
	Macro
	// Block is of a part of a template that those which extend it may replace.
	Block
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
	textMacro       = "macro"
	textBlock       = "block"
)

var kindTexts = [NumKinds]string{Config: textConfig, Route: textRoute, View: textView, Translation: textTranslation, Environment: textEnvironment, Service: textService, Parameter: textParameter, Component: textComponent, Macro: textMacro, Block: textBlock}

func (k Kind) String() string { return kindTexts[k] }

// Within tells that a name of the kind is known only within a template and those that have to do with it,
// so that others may have the same one for something else.
func (k Kind) Within() bool { return k == Macro || k == Block }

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
	// Base is the class that all of these extend. One of its heirs may be what a tag stands for that has
	// neither a class nor a template by its name.
	Base string
	// Methods are those that run of the class, next to its constructor.
	Methods []string
	Passed  []TagVariable
	// More are the places of expressions that give arrays of further variables.
	More []ast.Span
	// Open tells that more may be passed than is written.
	Open bool
	// Awaited is where the name of a further variable goes that is being written where the source ends.
	Awaited ast.Span
}

// TagVariable is one that a tag passes: the value of the expression at a place, or else a type.
type TagVariable struct {
	Name string
	At   ast.Span
	Type func(*types.Arena) types.Type
}

// Part is a template, or one that is written within another and has no name. It has the names of the
// kinds that are known only Within templates.
type Part struct {
	Given    []GivenWithin
	Used     []UsedWithin
	Inherits []Inherited
	// Open tells that the part may have more names, of templates that are not known.
	Open bool
}

// GivenWithin is a name that a part gives, and where.
type GivenWithin struct {
	Kind Kind
	Text string
	At   ast.Span
}

// UsedWithin is a name that a part uses. It may write another there that it has for it, or none yet.
type UsedWithin struct {
	Kind Kind
	Text string
	At   ast.Span
	// Template is the view that has the name, or none for the part itself.
	Template string
	// Needed tells that the template fails where nothing has the name, and that each view that the use
	// itself names is known.
	Needed bool
}

// Inherited tells that a part has the names of a kind that a view has, except some and those that it
// gives itself.
type Inherited struct {
	Kind     Kind
	Template string
	Except   []string
	// Either tells that this is one of some of which there need be only one.
	Either bool
}

// Lacking is how a name is reported that is known only Within templates, is needed, and that nothing has.
type Lacking struct {
	Kind Kind
	// Code has a text that takes the name.
	Code analyzer.Code
	// Folds tells that the case of its letters does not matter.
	Folds bool
	// Lent tells that a template may have the name from any that has it in turn, as from one that extends it.
	Lent bool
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
	// Parts reads a template for the names that are known only within some: the template itself, and
	// then those that are written in it. It gives none for a file of another language.
	Parts func(path, src string) []Part
	// Lacking are the kinds of these names that are reported where there is none.
	Lacking []Lacking
	// Defaults are the functions with an array of the variables that a template takes: those
	// with a key have its value where nothing is passed, or null.
	Defaults []string
	// Setting are the functions that set variables of a template whatever is passed: the one that
	// a string names, or those of an array.
	Setting []string
	Owners  []Owner
}
