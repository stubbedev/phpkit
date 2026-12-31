// Package calling has what frameworks run without a call being written: the action of a route, the
// listeners of an event, the hooks of a model. A plugin gives Rules, by which Read finds in each
// file what is registered to run and what makes it run.
//
// A Call says that a framework runs something, and a Trigger that code has it do so. The two meet in
// their Subject: a call for the class of an event runs where an object of that class, or of one
// below it, is dispatched.
package calling

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

// Kind is what a framework runs code as.
type Kind uint8

const (
	// Route is of an action that a request runs.
	Route Kind = iota
	Middleware
	// Command is of a command of the console.
	Command
	Schedule
	// Event is of a listener or subscriber, and of a hook of any other name.
	Event
	// Job is of what a queue runs.
	Job
	// Validation is of the rules and checks of input.
	Validation
	// Policy is of what decides whether somebody may do something.
	Policy
	Mail
	Notification
	Broadcast
	// Model is of what a stored object runs as it is read, written or used: hooks, accessors,
	// scopes, casts and relations.
	Model
	// Service is of what a container runs to make an object.
	Service
	// Template is of what renders a template, and of what a template runs.
	Template
	// Response is of what turns an object into a response or into data.
	Response
	// Error is of what handles an exception.
	Error
	// Setup is of what runs as the application starts.
	Setup
	// Migration is of a change of the database.
	Migration
	// File is of a file that a framework loads.
	File
	Test
	// Script is of what a tool such as Composer runs.
	Script
	// Extension is of a method that is added to a class while the application runs. A call of a
	// method that a class does not have is what triggers it.
	Extension
	// Hook is of a method that a class has in place of one of the framework, which calls it.
	Hook
	// Double is of a method that a test says of what a double of its class does in place of it. The
	// method itself does not run, but the test needs it to be there.
	Double
	NumKinds
)

const (
	textRoute        = "route"
	textMiddleware   = "middleware"
	textCommand      = "command"
	textSchedule     = "schedule"
	textEvent        = "event"
	textJob          = "job"
	textValidation   = "validation"
	textPolicy       = "policy"
	textMail         = "mail"
	textNotification = "notification"
	textBroadcast    = "broadcast"
	textModel        = "model"
	textService      = "service"
	textTemplate     = "template"
	textResponse     = "response"
	textError        = "error"
	textSetup        = "setup"
	textMigration    = "migration"
	textFile         = "file"
	textTest         = "test"
	textScript       = "script"
	textExtension    = "extension"
	textHook         = "hook"
	textDouble       = "double"
)

var kindTexts = [NumKinds]string{
	Route: textRoute, Middleware: textMiddleware, Command: textCommand, Schedule: textSchedule, Event: textEvent, Job: textJob,
	Validation: textValidation, Policy: textPolicy, Mail: textMail, Notification: textNotification, Broadcast: textBroadcast,
	Model: textModel, Service: textService, Template: textTemplate, Response: textResponse, Error: textError, Setup: textSetup,
	Migration: textMigration, File: textFile, Test: textTest, Script: textScript, Extension: textExtension, Hook: textHook, Double: textDouble,
}

func (k Kind) String() string { return kindTexts[k] }

// Outside tells whether something other than the code of the project has it run, as a request does.
func (k Kind) Outside() bool {
	switch k {
	case Route, Middleware, Command, Schedule, Setup, Migration, File, Test, Script, Error:
		return true
	}
	return false
}

// Subject is what makes a framework run something: a name, as that of an event or a command, objects
// of a class, or a name for objects of a class. A call without one runs by itself.
type Subject struct {
	Class, Name string
	// Like is a pattern, with Any for what may stand there, for the names that a call is for. It is
	// none where that is the Name.
	Like string
	// Open tells that not all is known of it, as of a name that is computed.
	Open bool
}

const (
	// Any stands in a name for any text.
	Any = string(rune(token.CharAsterisk))
	// unknownSubject is written for a subject of which nothing is known.
	unknownSubject = "?"
)

func (s Subject) String() string {
	if s.Class != token.TextNone && s.Name != token.TextNone {
		return s.Class + token.TextDoubleColon + s.Name
	}
	if s.Class == token.TextNone && s.Name == token.TextNone && s.Open {
		return unknownSubject
	}
	return s.Class + s.Name
}

// Certainty tells how sure it is that code uses or runs something. The least of two is the surer.
type Certainty uint8

const (
	// Certain is of what the types show.
	Certain Certainty = iota
	// Possible is of one among several that may run there, as the methods that override the one
	// that is called.
	Possible
	// ByName is of the same name on an object of which nothing tells the class.
	ByName
	certainties
)

const (
	textCertain  = "certain"
	textPossible = "possible"
	textByName   = "by name"
)

var certaintyTexts = [certainties]string{Certain: textCertain, Possible: textPossible, ByName: textByName}

func (c Certainty) String() string { return certaintyTexts[c] }

// MatchedBy tells whether what is registered for a subject runs for another, and how sure that is.
// Below tells whether a class is or extends another.
func (s Subject) MatchedBy(by Subject, below func(class, of string) bool) (Certainty, bool) {
	certainty := Certain
	if s.Open || by.Open {
		certainty = Possible
	}
	switch {
	case s == Subject{}:
		return certainty, false
	case s.Class == token.TextNone:
	case by.Class == token.TextNone:
		if !by.Open {
			return certainty, false
		}
	case below(by.Class, s.Class):
	case below(s.Class, by.Class):
		certainty = Possible
	default:
		return certainty, false
	}
	names := s.Name
	if s.Like != token.TextNone {
		names = s.Like
	}
	switch {
	case names == token.TextNone || fits(names, by.Name) || fits(by.Name, names):
		return certainty, true
	case by.Name == token.TextNone && (by.Open || by.Class != token.TextNone && s.Class != token.TextNone):
		return max(certainty, Possible), true
	}
	return certainty, false
}

// fits tells whether a name is one that a pattern stands for.
func fits(pattern, name string) bool {
	before, rest, wild := strings.Cut(pattern, Any)
	if !wild {
		return pattern == name
	}
	if !strings.HasPrefix(name, before) {
		return false
	}
	name = name[len(before):]
	for {
		part, after, more := strings.Cut(rest, Any)
		if !more {
			return strings.HasSuffix(name, part)
		}
		at := strings.Index(name, part)
		if at < 0 {
			return false
		}
		name, rest = name[at+len(part):], after
	}
}

// Target is what a framework runs: a method of an object of Class that it has or makes, a function
// or a file. The zero Target is the code at the place of the call itself, as a closure is.
type Target struct {
	Class, Method string
	// Property is one of the Class that is read, in place of a Method.
	Property string
	Function string
	Path     string
	// IfAny tells that the class need not have the method. A constructor never has to be there.
	IfAny bool
}

// Call is something that a framework runs. At is what says so. Itself tells that no code does: the
// framework finds it, as by the class that it extends.
type Call struct {
	Kind      Kind
	On        Subject
	Runs      Target
	At        ast.Span
	Itself    bool
	Certainty Certainty
	// Leads is a trigger that the call is in turn, as a route leads to its middleware by name, or
	// nil. Such a call Runs nothing.
	Leads *Trigger
}

// Trigger is code that has the framework run what is registered for its subject. Where rules
// tell of an Event, an object that is made is taken as one that may be dispatched, and where they
// tell of an Error, what is thrown as one.
type Trigger struct {
	Kind      Kind
	On        Subject
	At        ast.Span
	Certainty Certainty
}

// Gap is a place that has a framework run something that is not known.
type Gap struct {
	Kind Kind
	At   ast.Span
	Why  analyzer.Unknown
	// Class tells that it is a method of an object of that class, if it is any. Why is UnknownName then.
	Class string
}

// Found is what a file says.
type Found struct {
	Calls    []Call
	Triggers []Trigger
	Gaps     []Gap
}

// Run adds a call.
func (f *Found) Run(c Call) { f.Calls = append(f.Calls, c) }

// Trigger adds a trigger.
func (f *Found) Trigger(t Trigger) { f.Triggers = append(f.Triggers, t) }

// Miss adds a gap.
func (f *Found) Miss(g Gap) { f.Gaps = append(f.Gaps, g) }

// Reading is an analysed file of PHP, or of a template, with the project that it is in.
type Reading struct {
	*phpfile.File
	analyzer.Result
	Scan     *codex.File
	Declared *codex.Codebase

	behind []func(codex.Class) []string
}

// Methods are what a framework runs of a class: the First that it has, if no method is given, and
// Each of the others. Any stands for all public ones, and a name with Any in it for all that fit it
// and are not private.
type Methods struct{ First, Each []string }

// None is the position of a parameter that there is not.
const None = -1

// Subjects tell what a call is about.
type Subjects uint8

const (
	// OfArgument is what is passed for the parameter On.
	OfArgument Subjects = iota
	// OfReceiver is the class that the method is called on.
	OfReceiver
	// OfBoth is the class that the method is called on with the name that is passed for the parameter On.
	OfBoth
	// OfFunction is the class that the method is called on with the name of the method.
	OfFunction
	// OfItsName is the name of the method alone.
	OfItsName
	// OfParameter is what the first parameter of the handler takes, or every subject where it takes
	// anything.
	OfParameter
	// OfAll is every subject.
	OfAll
	// OfHandler is each method of the handler that is registered, by its name, for the class that
	// is passed for the parameter On, or the one that the method is called on if that is None. For a
	// name that is passed, it is that name and the one of the method with a dot between them.
	OfHandler
)

// Registering are functions that take what is to run. Without Classes they are functions, and else
// methods of these classes and those below them. A closure that is given in place of the subject is
// for what its first parameter takes. A string that names no code is taken as a Trigger.
type Registering struct {
	Kind               Kind
	Classes, Functions []string
	// Handler is the parameter that takes what runs, or an array of several.
	Handler int
	On      int
	By      Subjects
	// Keys tells what the keys of an array are that is given.
	Keys Keys
	// Methods are those of a class that is given without one.
	Methods Methods
	// Named gives the name that a string stands for, as throttle for "throttle:60".
	Named func(string) string
}

// Triggering are functions that make a framework run what is registered. Names are those of the
// subject where that is not what is passed.
type Triggering struct {
	Kind               Kind
	Classes, Functions []string
	On                 int
	// Of is the parameter that has the objects that the subject is about, as the model that somebody may
	// update, or None.
	Of    int
	By    Subjects
	Names []string
	Named func(string) string
}

// Start tells when a framework runs the methods of a class.
type Start uint8

const (
	// ByItself is without any code that says so.
	ByItself Start = iota
	// ByMaking is where an object of the class is made or one of the Starters is called on it.
	ByMaking
	// ByStarter is where one of the Starters is called on it.
	ByStarter
	// ByParameter is where a subject is of the class that the first parameter of the method has.
	ByParameter
	// ByContainer is where a container gives an object to a parameter of that class.
	ByContainer
	// ByGiving is where a call on anything else gives an object of it.
	ByGiving
)

// Convention are the methods that a framework runs of each class that is below Base or uses it, or
// has the Attribute.
type Convention struct {
	Kind      Kind
	Base      string
	Attribute string
	// Within is the directory that the class has to be in, or none.
	Within string
	Start  Start
	// On is what makes them run, where that is not the Start alone.
	On      Subject
	Methods Methods
	// Starters are methods that a call of, on the class or an object of it, runs it too. Any stands
	// for all of them.
	Starters []string
	// Except are bases of classes that the convention is not of.
	Except    []string
	Certainty Certainty
}

// Hidden are members that a framework runs where code reads, writes or calls another one, which the
// class need not have: getTitleAttribute() for $post->title.
type Hidden struct {
	Kind Kind
	Base string
	// Reads, Writes and Calls give the methods for the name of a property or a method.
	Reads, Writes, Calls func(name string) []string
	// Is tells whether a method that has the name itself is one of these.
	Is func(codex.Lookup) bool
	// Held gives another class whose methods read and write what a property of a class holds, as
	// that which casts it does.
	Held func(of codex.Class, property string) (Holder, bool)
}

// Holder is a class whose methods read and write a value.
type Holder struct {
	Class         string
	Reads, Writes Methods
}

// Holding are members of a class that hold what is to run: the default of a property, or what a
// method returns.
type Holding struct {
	Kind    Kind
	Base    string
	Members []string
	// On tells what the key of each entry is.
	On Keys
	// Own tells that a string is a method of the class itself.
	Own bool
	// Methods and Named are those of Registering.
	Methods Methods
	Named   func(string) string
}

// Keys tell what the keys of what a class holds are.
type Keys uint8

const (
	// NoSubject is of keys that say nothing.
	NoSubject Keys = iota
	// IsSubject is of the class or name that the entry is for.
	IsSubject
	// IsClassOfHandler is of the class for whose objects each method of the entry runs by its name.
	IsClassOfHandler
	// IsHandler is of a key that is what runs, or a value that has none.
	IsHandler
)

// Code finds in the PHP of a project what the other rules cannot tell.
type Code struct {
	// In tells whether a file may have something, by its path and text.
	In   func(path, src string) bool
	Read func(in Reading, found *Found)
}

// Files finds calls in files that are no PHP of the project, as in a configuration.
type Files struct {
	// List gives the files that there are at the time.
	List func() ([]string, error)
	Read func(path, src string, found *Found) error
}

// Rules is what a plugin knows of what its framework runs.
type Rules struct {
	Registering []Registering
	Triggering  []Triggering
	Conventions []Convention
	Holding     []Holding
	Marking     []Marking
	Hidden      []Hidden
	Code        []Code
	Files       []Files
	Container   Container
	// Own are the namespaces of the framework. It may run any method that a class of the project has
	// in place of one of theirs.
	Own []string
	// Wraps tells that what is registered as an Extension of a method that a class has runs around it.
	Wraps bool
	// Behind gives the classes that take the calls on another one, as the service behind a facade.
	Behind func(of codex.Class) []string
}

// Container is what makes the objects of an application.
type Container struct {
	// Makes gives the class of which it makes an object for another one, or for a name.
	Makes func(abstract string) (class string, ok bool)
	// Fills tells whether it gives the parameters of a method their objects.
	Fills func(of codex.Class, method string) bool
}
