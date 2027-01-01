// Package plugins says what a plugin is: something that reads what a framework
// or library adds to a project and extends the analyzer with it.
package plugins

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	// EnvironmentFile holds environment variables in many frameworks, and EnvironmentFiles matches it with
	// those for one environment, such as .env.testing.
	EnvironmentFile  = ".env"
	EnvironmentFiles = EnvironmentFile + "*"

	errPackages = "reading the installed packages of %s: %w"
	errPlugin   = "%s: %w"

	msgNoHostname = "the name of the host is not known"
)

var errNoHostname = errors.New(msgNoHostname)

// Project is what a plugin reads. Packages is empty when Composer has installed
// nothing. Every file is read through Host.FS, so a caller that holds the text of
// a source serves it from there.
type Project struct {
	Host     composer.Host
	Autoload *composer.Autoload
	Packages []composer.Package
	// Replaces are the packages that the project has within itself, as composer.Autoload.Replaces gives them.
	Replaces []string
	Sources  []string
	Version  token.Version
}

// Evaluation is what evaluated code of the project sees of the machine: its files, but not the name of
// the host.
func (p Project) Evaluation() consteval.Host {
	return consteval.Host{
		Realpath: func(path string) (string, error) {
			path = p.Autoload.Physical(path)
			_, err := fs.Stat(p.Host.FS, hostfs.Name(path))
			return path, err
		},
		Hostname: func() (string, error) { return token.TextNone, errNoHostname },
	}
}

// Read loads the project at root for plugins to discover.
func Read(root project.Root) (Project, error) {
	autoload, sources, err := root.Sources()
	if err != nil {
		return Project{}, err
	}
	return Listed(root, autoload, sources)
}

// Listed is Read for a project whose sources are known, as project.Root.Sources gives them.
func Listed(root project.Root, autoload *composer.Autoload, sources []string) (Project, error) {
	packages, err := composer.Installed(root.Host.FS, autoload.VendorDir())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Project{}, fmt.Errorf(errPackages, root.Dir, err)
	}
	for i := range packages {
		packages[i].Dir = autoload.Physical(packages[i].Dir)
	}
	return Project{Host: root.Host, Autoload: autoload, Packages: packages, Replaces: autoload.Replaces(), Sources: sources, Version: root.Version}, nil
}

// Installs reports whether the project has one of the named packages: installed by Composer, or within another package or
// the project itself, as InstalledVersions::isInstalled() tells.
func (p Project) Installs(names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool {
		return slices.Contains(p.Replaces, name) || slices.ContainsFunc(p.Packages, func(installed composer.Package) bool { return installed.Has(name) })
	})
}

type Source struct {
	Path, Src string
}

// Facts is what a plugin adds to a project. Every field is optional.
type Facts struct {
	// Declared are sources no file on disk holds, such as facade aliases.
	Declared []Source
	// Aliases are the classes among Declared whose type aliases every docblock of the project may use, as
	// it does the words that PHPStan has itself.
	Aliases []string
	// Sources are further files to index.
	Sources []string
	// Excludes are files and directories to leave out.
	Excludes []string
	// LoadOrder lists the scripts project.Index.SetLoadOrder takes.
	LoadOrder []string
	// Classes serves the classes project.Index.SupplyClasses takes.
	Classes func(*project.Index) project.ClassSource
	// Extend is asked for the analyzer's extensions again after every update,
	// and must not change the codebase.
	Extend Extend
	Names  naming.Names
	// Environment are patterns, as fs.Glob takes them in the directory of the project, of the files that set
	// it up on one machine. Version control mostly leaves them out, and they may not be there.
	Environment []string
	Templates   Templates
	// Calls tells what the framework runs without a call being written.
	Calls calling.Rules
	// Tests reads the tests that the library runs, nothing when it runs none.
	Tests tests.Runner
	// Told has a sum of each fact that the plugin tells no more of with hostfs.Reader.Made, as extension.Facts gives them. It is another
	// once the fact is. Who learns a fact has to note it, so that a change concerns nobody else.
	Told map[codex.Fact]uint64
}

// Template are files of a language that holds PHP. They are analysed like the PHP of the project.
type Template struct {
	Is  func(path string) bool
	Lex lexer.Func
	// Files are those that there are when the project is opened.
	Files []string
	// Comment is how the language marks what is no part of a template.
	Comment Marks
}

// Marks are what a part of a text begins and ends with.
type Marks struct{ Open, Close string }

// Templates are the languages other than PHP that a project has.
type Templates []Template

// Of gives the language of a file, which is none for one of PHP.
func (t Templates) Of(path string) *Template {
	for i := range t {
		if t[i].Is(path) {
			return &t[i]
		}
	}
	return nil
}

// Lexer gives what reads a file, which is nothing for one of PHP.
func (t Templates) Lexer(path string) lexer.Func {
	if one := t.Of(path); one != nil {
		return one.Lex
	}
	return nil
}

// Parse is parser.Parse for a file of the project, in its own language.
func (t Templates) Parse(path, src string, version token.Version) (*ast.File, error) {
	if lex := t.Lexer(path); lex != nil {
		return parser.ParseWith(lex, src, version)
	}
	return parser.Parse(src, version)
}

// Inspect is parser.Inspect for a file of the project, in its own language.
func (t Templates) Inspect(path, src string, version token.Version, use func(*ast.File)) error {
	if lex := t.Lexer(path); lex != nil {
		return parser.InspectWith(lex, src, version, use)
	}
	return parser.Inspect(src, version, use)
}

// Language is a language of templates as it is by itself, without what an application adds to it.
type Language struct {
	// Name is what editors call it.
	Name string
	// Extension is what the names of its files end in.
	Extension string
	// PHP tells whether code of PHP may be written in it.
	PHP bool
	Lex lexer.Func
}

type Languages []Language

// Named gives the language of a name.
func (l Languages) Named(name string) (Language, bool) {
	return l.find(func(one Language) bool { return one.Name == name })
}

// Of gives the language of a file by its extension.
func (l Languages) Of(path string) (Language, bool) {
	return l.find(func(one Language) bool { return hostfs.HasSuffix(path, one.Extension) })
}

func (l Languages) find(is func(Language) bool) (Language, bool) {
	if at := slices.IndexFunc(l, is); at >= 0 {
		return l[at], true
	}
	return Language{}, false
}

type Extend func(*codex.Codebase) analyzer.Extender

// Plugin discovers a project once, before it is indexed. It applies to projects
// that install one of its Packages, and to every project when it names none.
type Plugin struct {
	Name     string
	Packages []string
	Discover func(Project) (Facts, error)
	// Reads reports whether Discover reads a source with this text. A caller
	// that keeps the answers can leave the other files out of Project.Sources.
	// It is nil when Discover does not choose its sources by their text.
	Reads func(src []byte) bool
	// Languages are those whose templates the plugin reads.
	Languages Languages
}

// Reading sets the sources the plugin reads.
func (p Plugin) Reading(reads func(src []byte) bool) Plugin {
	p.Reads = reads
	return p
}

// Always applies the plugin whatever Composer installed.
func (p Plugin) Always() Plugin {
	p.Packages = nil
	return p
}

func (p Plugin) applies(to Project) bool { return len(p.Packages) == 0 || to.Installs(p.Packages...) }

// Library is a plugin that extends the analyzer and reads nothing itself.
func Library(name string, extend Extend, packages ...string) Plugin {
	return Plugin{Name: name, Packages: packages, Discover: func(Project) (Facts, error) { return Facts{Extend: extend}, nil }}
}

// Running adds what the framework runs, for a plugin whose Discover does not tell it.
func (p Plugin) Running(calls calling.Rules) Plugin {
	discover := p.Discover
	p.Discover = func(to Project) (Facts, error) {
		facts, err := discover(to)
		facts.Calls = calls
		return facts, err
	}
	return p
}

// SetUpBy adds what sets up the project on one machine, for a plugin whose Discover does not tell it, by the patterns
// of Facts.Environment.
func (p Plugin) SetUpBy(patterns ...string) Plugin {
	discover := p.Discover
	p.Discover = func(to Project) (Facts, error) {
		facts, err := discover(to)
		facts.Environment = append(facts.Environment, patterns...)
		return facts, err
	}
	return p
}

// App is what a framework plugin discovered in a project.
type App interface {
	Extend(*codex.Codebase) analyzer.Extender
	// Calls tells what the framework runs of the project.
	Calls(Project) calling.Rules
}

// Framework is a plugin whose discovery gives an App and nothing else.
func Framework[A App](name string, discover func(Project) (A, error), packages ...string) Plugin {
	return Plugin{Name: name, Packages: packages, Discover: func(p Project) (Facts, error) {
		app, err := discover(p)
		if err != nil {
			return Facts{}, err
		}
		return Facts{Extend: app.Extend, Calls: app.Calls(p)}, nil
	}}
}

type Set []Plugin

// With adds plugins, in place of those of the same name.
func (s Set) With(plugins ...Plugin) Set { return append(s.Without(plugins...), plugins...) }

// Without leaves plugins out.
func (s Set) Without(plugins ...Plugin) Set {
	return slices.DeleteFunc(slices.Clone(s), func(p Plugin) bool {
		return slices.ContainsFunc(plugins, func(left Plugin) bool { return left.Name == p.Name })
	})
}

// Languages gives those of all the plugins.
func (s Set) Languages() (all Languages) {
	for _, plugin := range s {
		all = append(all, plugin.Languages...)
	}
	return all
}

// Discover asks the plugins that apply to the project side by side, and gives what they found in
// the order of the set.
func (s Set) Discover(p Project) ([]Facts, error) {
	applying := slices.DeleteFunc(slices.Clone(s), func(plugin Plugin) bool { return !plugin.applies(p) })
	out, errs := make([]Facts, len(applying)), make([]error, len(applying))
	parallel.For(len(applying), 1, func(int) func(int) {
		return func(i int) {
			if out[i], errs[i] = applying[i].Discover(p); errs[i] != nil {
				errs[i] = fmt.Errorf(errPlugin, applying[i].Name, errs[i])
			}
		}
	})
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return out, nil
}
