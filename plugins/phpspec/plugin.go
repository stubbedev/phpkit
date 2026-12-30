// Package phpspec finds the examples of PHPSpec. Up to its release 8 they are the methods of classes
// that extend ObjectBehavior, and since 9 the calls of it() in .spec.php files, and the scenarios
// of .feature files.
//
// The class that a spec describes is what its examples cover.
package phpspec

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/features"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	name            = "phpspec"
	packagePHPSpec  = "phpspec/phpspec"
	classBehavior   = `PhpSpec\ObjectBehavior`
	classStories    = `PhpSpec\StoryBDD\Feature`
	examplePattern  = `^(?:it|its)[^a-zA-Z]`
	hashPattern     = `^[0-9a-f]{12}$`
	specSuffix      = "Spec"
	specPrefix      = "spec"
	hookLet         = "let"
	hookLetGo       = "letGo"
	hashMark        = "@"
	wordGap         = "_"
	wordSpace       = " "
	suffixPHP       = ".php"
	specFileDefault = ".spec.php"
)

var (
	exampleNamed = regexp.MustCompile(examplePattern)
	hashed       = regexp.MustCompile(hashPattern)
)

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packagePHPSpec}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Tests: NewRunner(p)}, nil
	}}
}

// Runner reads tests as PHPSpec does.
type Runner struct{ project plugins.Project }

func NewRunner(p plugins.Project) Runner { return Runner{project: p} }

func (r Runner) Open(cb *codex.Codebase, files tests.Files) (tests.Finder, error) {
	_, stories := cb.Class(classStories)
	f := &finder{lines: features.Lines{Project: r.project}, cb: cb, files: files, declared: map[string]*codex.File{}, stories: stories}
	for file := range cb.Files() {
		f.declared[file.Path()] = file
	}
	return f, nil
}

// Write gives what PHPSpec takes on its command line. That is the file and line of a scenario, of
// which its reports only have a hash that cannot be given to run it, and for an example of a
// .spec.php file the file and the hash of its titles. An example that is a method has no such form,
// and is written as PHP names the method.
func (r Runner) Write(id tests.ID) string {
	switch {
	case features.Is(id.Class):
		return features.Lines{Project: r.project}.Write(id)
	case hashed.MatchString(id.Name):
		return id.Class + hashMark + id.Name
	}
	return id.Member()
}

// Read takes what Write gives, with the title of the example in place of the method as well, which
// is what the reports of PHPSpec have beside the class.
func (r Runner) Read(written string) (tests.ID, bool) {
	if id, ok := (features.Lines{Project: r.project}).Read(written); ok {
		return id, true
	}
	if at := strings.LastIndex(written, hashMark); at > 0 && hashed.MatchString(written[at+len(hashMark):]) {
		return tests.ID{Class: features.Relative(r.project, written[:at]), Name: written[at+len(hashMark):]}, true
	}
	class, method, ok := strings.Cut(written, token.TextDoubleColon)
	if !ok || class == token.TextNone || !exampleNamed.MatchString(method) {
		return tests.ID{}, false
	}
	return tests.ID{Class: class, Name: strings.ReplaceAll(method, wordSpace, wordGap)}, true
}

type finder struct {
	lines    features.Lines
	cb       *codex.Codebase
	files    tests.Files
	declared map[string]*codex.File
	stories  bool
}

func (f *finder) Paths() ([]string, error) {
	if !f.stories {
		return nil, nil
	}
	return features.Paths(f.lines.Project)
}

func (f *finder) Find(dst *tests.Table, path string) error {
	switch {
	case features.Is(path):
		return f.lines.Find(dst, path)
	case strings.HasSuffix(path, specFileDefault):
		return f.script(dst, path)
	case strings.HasSuffix(path, suffixClass):
		f.class(dst, path)
	}
	return nil
}

// class adds the examples of the first class of a file, which is the one that PHPSpec looks at.
func (f *finder) class(dst *tests.Table, path string) {
	file, ok := f.declared[path]
	if !ok {
		return
	}
	for decl := range file.Classes() {
		if _, _, anonymous := codex.ParseAnonymousClassName(decl.Name()); anonymous || decl.Kind() != symbols.Class {
			continue
		}
		if k := f.cb.Declared(decl); decl.Flags()&symbols.Abstract == 0 && k.Extends(classBehavior) {
			f.examples(dst, k)
		}
		return
	}
}

func (f *finder) examples(dst *tests.Table, k codex.Class) {
	targets := f.described(k.Name())
	for look := range k.Members() {
		m := look.Member()
		if m.Kind() != symbols.Method || look.Visibility() != symbols.Public {
			continue
		}
		at := tests.Place{File: m.File().Path(), Span: m.Span()}
		switch {
		case strings.EqualFold(look.Name(), hookLet):
			dst.Hooks = append(dst.Hooks, tests.Hook{Place: at, Class: k.Name(), Name: look.Name(), Kind: tests.BeforeEach})
		case strings.EqualFold(look.Name(), hookLetGo):
			dst.Hooks = append(dst.Hooks, tests.Hook{Place: at, Class: k.Name(), Name: look.Name(), Kind: tests.AfterEach})
		case exampleNamed.MatchString(look.Name()):
			dst.Tests = append(dst.Tests, tests.Test{
				Class: k.Name(), Name: look.Name(), Place: at, Title: strings.ReplaceAll(look.Name(), wordGap, wordSpace),
				Base: k.Name(), Kind: tests.KindMethod, Targets: targets,
			})
		}
	}
}

// described gives the class that a class of examples is about by its name, if there is one.
func (f *finder) described(spec string) []tests.Target {
	name := strings.TrimSuffix(spec, specSuffix)
	if first, rest, ok := strings.Cut(name, token.TextNamespaceSeparator); ok && first == specPrefix {
		name = rest
	}
	return f.target(name)
}

func (f *finder) target(name string) []tests.Target {
	if _, ok := f.cb.Class(name); !ok {
		return nil
	}
	return []tests.Target{tests.Named(f.cb, name, tests.Covers)}
}

func (r Runner) absolute(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(r.project.Autoload.Dir(), path)
}
