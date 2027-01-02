// Package tests says what a test of a project is, whatever runs it: where it is written, what
// gives it data, which groups it is in, which tests it needs and what it says that it covers.
//
// A plugin for something that runs tests gives a Runner. It reads nothing before it is asked, so
// a project whose tests nobody asks for pays nothing for them.
package tests

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// ID is what tells a test from all others. Class is the class that it runs in, which a runner
// may make up, and Name is its method, or what the runner knows it by there. Data is the key of
// the set of data that it runs with, empty for a test without data and for all its sets together.
type ID struct {
	Class, Name, Data string
}

// Whole is the test without its data.
func (id ID) Whole() ID { return ID{Class: id.Class, Name: id.Name} }

// Place is where something is written.
type Place struct {
	File string
	Span ast.Span
}

type Kind uint8

const (
	// KindMethod is a test that is a method of a class.
	KindMethod Kind = iota
	// KindCall is a test that a call of a function makes, mostly with a closure.
	KindCall
	// KindScenario is a test in a language of its own.
	KindScenario
)

const (
	textMethod   = "method"
	textCall     = "call"
	textScenario = "scenario"
)

func (k Kind) String() string {
	return [...]string{KindMethod: textMethod, KindCall: textCall, KindScenario: textScenario}[k]
}

// Test is a test as it is written. One that a class inherits is a test of that class, and its
// Place is where the method is. Title is what a person reads.
type Test struct {
	ID
	Place
	Title string
	// In is the file that the runner is given to run the test: that of the class, where Place may
	// be in one that it inherits from.
	In string
	// Filter is what the option --filter of the runner matches a test by, and empty where it has no
	// such option. What follows it is the set of data.
	Filter ID
	// Base is the class that gives the test its $this, or that it is a method of.
	Base string
	Kind Kind
	// CoversNothing tells that no coverage counts for the test.
	CoversNothing bool
	Data          []Data
	Groups        []string
	Needs         []Need
	Targets       []Target
}

type DataKind uint8

const (
	// DataMethod is a method that gives sets of data.
	DataMethod DataKind = iota
	// DataShared are sets of data that are declared by name for several tests.
	DataShared
	// DataSet is one set, written at the test.
	DataSet
	// DataList are sets written at the test, or a closure there that gives them.
	DataList
)

const (
	textDataShared = "shared"
	textDataSet    = "set"
	textDataList   = "list"
)

func (k DataKind) String() string {
	return [...]string{DataMethod: textMethod, DataShared: textDataShared, DataSet: textDataSet, DataList: textDataList}[k]
}

// Data is something that gives a test its data. Place is empty when what Class and Name say is
// not found. The Name of a DataSet is its key, as in ID.
type Data struct {
	Place
	Class, Name string
	Kind        DataKind
}

// Need is a test that has to pass before another runs. Without a Name it is every test of Class.
type Need struct {
	Class, Name string
}

type Use uint8

const (
	// Covers is what a test is there to test.
	Covers Use = iota
	// Uses is what it may run besides.
	Uses
)

const (
	textCovers = "covers"
	textUses   = "uses"
)

func (u Use) String() string { return [...]string{Covers: textCovers, Uses: textUses}[u] }

type TargetKind uint8

const (
	TargetClass TargetKind = iota
	TargetTrait
	TargetMethod
	TargetFunction
	TargetNamespace
	// TargetExtending are the classes that extend one.
	TargetExtending
	// TargetImplementing are the classes that implement an interface.
	TargetImplementing
	TargetFile
	// TargetDirectory are the files in a directory, without those further down.
	TargetDirectory
	// TargetTree are all files below a directory.
	TargetTree
)

const (
	textClass        = "class"
	textTrait        = "trait"
	textFunction     = "function"
	textNamespace    = "namespace"
	textExtending    = "extending"
	textImplementing = "implementing"
	textFile         = "file"
	textDirectory    = "directory"
	textTree         = "tree"
)

func (k TargetKind) String() string {
	return [...]string{
		TargetClass: textClass, TargetTrait: textTrait, TargetMethod: textMethod, TargetFunction: textFunction, TargetNamespace: textNamespace,
		TargetExtending: textExtending, TargetImplementing: textImplementing, TargetFile: textFile, TargetDirectory: textDirectory, TargetTree: textTree,
	}[k]
}

// OnDisk tells whether the name of a target is a path.
func (k TargetKind) OnDisk() bool {
	return k == TargetFile || k == TargetDirectory || k == TargetTree
}

// Target is code that a test says it covers or uses. Method is only there for a TargetMethod.
type Target struct {
	Name, Method string
	Kind         TargetKind
	Use          Use
}

// Named is what a test covers that only gives a name, which may be that of a class, a trait or a
// function. It is taken for a class where there is none.
func Named(cb *codex.Codebase, name string, use Use) Target {
	target := Target{Name: name, Kind: TargetClass, Use: use}
	if k, ok := cb.Class(name); ok {
		if k.Decl().Kind() == symbols.Trait {
			target.Kind = TargetTrait
		}
	} else if _, ok := cb.Function(name); ok {
		target.Kind = TargetFunction
	}
	return target
}

type HookKind uint8

const (
	BeforeAll HookKind = iota
	BeforeEach
	AfterEach
	AfterAll
)

const (
	textBeforeAll  = "before all"
	textBeforeEach = "before each"
	textAfterEach  = "after each"
	textAfterAll   = "after all"
)

func (k HookKind) String() string {
	return [...]string{BeforeAll: textBeforeAll, BeforeEach: textBeforeEach, AfterEach: textAfterEach, AfterAll: textAfterAll}[k]
}

// Hook is code that runs around the tests of Class. Within is the part of the file whose tests
// it is for, empty when it is for all of them.
type Hook struct {
	Place
	Class  string
	Name   string
	Within ast.Span
	Kind   HookKind
}

type Part uint8

const (
	PartName Part = iota
	PartData
	PartGroup
	PartNeed
	PartTarget
	PartBase
)

const (
	textName  = "name"
	textData  = "data"
	textGroup = "group"
	textNeed  = "need"
	textBase  = "base"
)

func (p Part) String() string {
	return [...]string{PartName: textName, PartData: textData, PartGroup: textGroup, PartNeed: textNeed, PartTarget: textTarget, PartBase: textBase}[p]
}

const textTarget = "target"

// Unread is a place that says something of the tests which only running it tells. A test whose
// name is not known is not in the table.
type Unread struct {
	Place
	Part Part
}

// Table lists tests in the order they are written, the inherited ones of a class first.
type Table struct {
	Tests  []Test
	Hooks  []Hook
	Unread []Unread
}

// Add adds what another table lists. It makes room for as much again, as the tables of many files are added one by one.
func (t *Table) Add(other Table) {
	t.Tests, t.Hooks, t.Unread = added(t.Tests, other.Tests), added(t.Hooks, other.Hooks), added(t.Unread, other.Unread)
}

func added[T any](all, more []T) []T {
	if len(all)+len(more) > cap(all) {
		all = slices.Grow(all, len(all)+len(more))
	}
	return append(all, more...)
}

// File is a file with its tree.
type File struct {
	Path  string
	Src   string
	Tree  *ast.File
	Names *names.Table
}

func (f File) Source() codex.Source { return codex.Source{Path: f.Path, Text: f.Src, Names: f.Names} }

// Files gives the files of a project by their path.
type Files interface {
	File(path string) (File, error)
	// Text gives the source of a file alone, for who looks into it before having it parsed.
	Text(path string) (string, error)
}

// Finder finds the tests that a file declares. It is good until the project changes.
type Finder interface {
	Find(dst *Table, path string) error
}

// Lister is a Finder that finds tests in files that are not PHP as well, which it lists.
type Lister interface {
	Finder
	Paths() ([]string, error)
}

// Reader is a Finder that reads a file by itself, several of them at once. What it gives adds the tests of the
// file, and is asked to for one file after another.
type Reader interface {
	Finder
	Read(path string) (func(dst *Table) error, error)
}

// Runner is what runs tests: how a project tells it where they are, what it takes for a test, and
// how it writes the ID of one in its reports.
type Runner interface {
	Settings() (Settings, error)
	Open(cb *codex.Codebase, files Files) (Finder, error)
	Write(id ID) string
	Read(written string) (ID, bool)
	// Only gives the commands that run what is chosen and no other test, more than one where the
	// runner cannot take it all at once. It fails with ErrInexact when a choice cannot be run alone.
	// A group that the settings of the project exclude stays excluded.
	Only(chosen []Choice) ([]Command, error)
	// All gives the command that runs every test that the settings of the project have. Besides are
	// the binaries of other runners whose tests it runs as well.
	All() (run Command, besides []string)
}

// Member writes the class and method of a test, as PHP code names them.
func (id ID) Member() string { return id.Class + token.TextDoubleColon + id.Name }
