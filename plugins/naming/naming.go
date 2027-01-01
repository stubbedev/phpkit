// Package naming has what frameworks name in strings, as config('app.name') does: configuration
// keys, routes, views and the like. A plugin says where such names are given and which parameters
// take one.
package naming

import (
	"strings"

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
	// Middleware is of what stands for a class, or for a group of them, that runs around a request.
	Middleware
	// Ability is of what a user may be allowed to do.
	Ability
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
	textMiddleware  = "middleware"
	textAbility     = "ability"
)

var kindTexts = [NumKinds]string{Config: textConfig, Route: textRoute, View: textView, Translation: textTranslation, Environment: textEnvironment, Service: textService, Parameter: textParameter, Component: textComponent, Macro: textMacro, Block: textBlock, Middleware: textMiddleware, Ability: textAbility}

func (k Kind) String() string { return kindTexts[k] }

// Within tells that a name of the kind is known only within a template and those that have to do with it,
// so that others may have the same one for something else.
func (k Kind) Within() bool { return k == Macro || k == Block }

// Add takes a name and where a file gives it, which is nowhere for one that the whole file has.
type Add func(name string, at ast.Span)

// Code finds names in the PHP files of a project, in several of them at once.
type Code struct {
	Kind Kind
	// In tells whether a file may give names, by its path and text.
	In   func(path, src string) bool
	Read func(f *phpfile.File, add Add)
	// Extent tells what else the file says of the names, if any does.
	Extent func(f *phpfile.File) Extent
}

// Extent is what a file says of the names of a kind next to those that it gives.
type Extent struct {
	Includes []Inclusion
	// Open are names that there may be besides, as one that is computed.
	Open []Pattern
}

// Inclusion tells that a file, or each one in a directory, gives its names below a prefix.
type Inclusion struct{ Path, Prefix string }

// Pattern is of all names that begin and end with some texts.
type Pattern struct{ Begins, Ends string }

func (p Pattern) Has(name string) bool {
	return len(name) >= len(p.Begins)+len(p.Ends) && strings.HasPrefix(name, p.Begins) && strings.HasSuffix(name, p.Ends)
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
	// Extent is that of Code.
	Extent func(path string, text Text) (Extent, error)
	// Packaged tells that these are what packages have. For a Check they are read only if nothing else
	// has a name.
	Packaged bool
	// Fallback tells that a name of these is one only where nothing else gives it.
	Fallback bool
}

// Segment is a name in a text that has more than that, or that stands below another one: web in
// Auth::guard('web') is what the configuration has as auth.guards.web.
type Segment struct {
	Kind Kind
	At   ast.Span
	// Above is what the name begins with that is not written.
	Above string
}

// Check reports names that nothing gives, of a kind of which the files say all that there are.
type Check struct {
	Kind Kind
	Code analyzer.Code
	// Asking are the functions that tell whether there is a name, and Allowing the others that take one
	// that there need not be.
	Asking, Allowing []string
	// Classes tells that the name of a class may be given as well.
	Classes bool
	// Nullable tells that a name which is not there gives null, so that ?? may stand behind the call.
	Nullable bool
	// Optional tells whether a call goes on without the name that it is given at a place.
	Optional func(c analyzer.Call, at int) bool
	// Sayable tells whether a name that is not known is an error, by the names that are.
	Sayable func(name string, known func(string) bool) bool
}

// Taker is a parameter that takes a name, by its position. Class is the one that declares the
// method, a facade or an attribute, and none for a function.
type Taker struct {
	Kind            Kind
	Class, Function string
	Parameter       int
	Rendering       Rendering
	Spread          Spread
	// Segments finds the names in a text that is more than one of the Kind.
	Segments func(text string) []Segment
}

// Spread tells which arguments give names besides a string for the parameter itself.
type Spread uint8

const (
	// SpreadNone is of a parameter that takes one name.
	SpreadNone Spread = iota
	// SpreadArray is of one that takes an array of names too.
	SpreadArray
	// SpreadRest is of one that does, and those behind it.
	SpreadRest
)

// Takes tells whether the parameter at a place takes a name.
func (t Taker) Takes(parameter int) bool {
	return parameter == t.Parameter || t.Spread == SpreadRest && parameter > t.Parameter
}

// Named gives the names in a text that the parameter is given.
func (t Taker) Named(text string) []Segment {
	if t.Segments != nil {
		return t.Segments(text)
	}
	return []Segment{{Kind: t.Kind, At: ast.Span{End: uint32(len(text))}}}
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
	Spread             Spread
	Segments           func(text string) []Segment
}

// Takers gives the parameters one by one.
func Takers(takings []Taking) (all []Taker) {
	for _, t := range takings {
		for _, class := range t.Classes {
			for _, function := range t.Functions {
				all = append(all, Taker{Kind: t.Kind, Class: class, Function: function, Parameter: t.Parameter, Rendering: t.Rendering, Spread: t.Spread, Segments: t.Segments})
			}
		}
	}
	return all
}

// Tag is markup that a component stands for, as <x-card title="a"> is. It renders the template of
// that name, unless one of the Classes is declared, which renders what it likes.
type Tag struct {
	// At is where the name of the component is written, and Name what it is if that is written in
	// another way.
	At      ast.Span
	Name    string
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
	// Views gives the names of the view that a class without any of the methods renders, if there is one
	// for it.
	Views func(class string) []string
}

// Names is what a plugin knows of names.
type Names struct {
	Code   []Code
	Files  []Files
	Takers []Taker
	Checks []Check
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
