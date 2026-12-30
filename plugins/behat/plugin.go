// Package behat finds the tests of Behat: the scenarios of the .feature files of a project, and the
// hooks of its contexts.
//
// A scenario is known by its file and line, as Behat takes it on its command line and keeps it for
// another run. Each row of examples is a test. A hook that is only for some tags or scenarios is
// given like any other.
package behat

import (
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/doctags"
	"github.com/stubbedev/phpkit/internal/features"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	name         = "behat"
	packageBehat = "behat/behat"
	classContext = `Behat\Behat\Context\Context`
	hooks        = `Behat\Hook\`

	beforeSuite    = "BeforeSuite"
	beforeFeature  = "BeforeFeature"
	beforeScenario = "BeforeScenario"
	beforeStep     = "BeforeStep"
	afterStep      = "AfterStep"
	afterScenario  = "AfterScenario"
	afterFeature   = "AfterFeature"
	afterSuite     = "AfterSuite"
)

var hookSpecs = [...]struct {
	name string
	kind tests.HookKind
}{
	{name: beforeSuite, kind: tests.BeforeAll},
	{name: beforeFeature, kind: tests.BeforeAll},
	{name: beforeScenario, kind: tests.BeforeEach},
	{name: beforeStep, kind: tests.BeforeEach},
	{name: afterStep, kind: tests.AfterEach},
	{name: afterScenario, kind: tests.AfterEach},
	{name: afterFeature, kind: tests.AfterAll},
	{name: afterSuite, kind: tests.AfterAll},
}

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageBehat}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Tests: NewRunner(p)}, nil
	}}
}

// Runner reads tests as Behat does.
type Runner struct{ features.Lines }

func NewRunner(p plugins.Project) Runner { return Runner{Project: p} }

func (r Runner) Open(cb *codex.Codebase, files tests.Files) (tests.Finder, error) {
	f := &finder{lines: r.Lines, cb: cb, files: files, declared: map[string]*codex.File{}}
	for file := range cb.Files() {
		f.declared[file.Path()] = file
	}
	return f, nil
}

type finder struct {
	lines    features.Lines
	cb       *codex.Codebase
	files    tests.Files
	declared map[string]*codex.File
	doc      phpdoc.Doc
}

func (f *finder) Paths() ([]string, error) { return features.Paths(f.lines.Project) }

func (f *finder) Find(dst *tests.Table, path string) error {
	if !features.Is(path) {
		return f.contexts(dst, path)
	}
	return f.lines.Find(dst, path)
}

// contexts adds the hooks of the contexts that a file declares.
func (f *finder) contexts(dst *tests.Table, path string) error {
	file, ok := f.declared[path]
	if !ok {
		return nil
	}
	for decl := range file.Classes() {
		k := f.cb.Declared(decl)
		if decl.Kind() != symbols.Class || decl.Flags()&symbols.Abstract != 0 || !k.Extends(classContext) {
			continue
		}
		for look := range k.Members() {
			if look.Member().Kind() != symbols.Method || look.Visibility() != symbols.Public {
				continue
			}
			if err := f.hooks(dst, k, look); err != nil {
				return err
			}
		}
	}
	return nil
}

func (f *finder) hooks(dst *tests.Table, k codex.Class, look codex.Lookup) error {
	m := look.Member()
	at := tests.Place{File: m.File().Path(), Span: m.Span()}
	add := func(written string) {
		for _, spec := range hookSpecs {
			if strings.EqualFold(spec.name, written) {
				dst.Hooks = append(dst.Hooks, tests.Hook{Place: at, Class: k.Name(), Name: look.Name(), Kind: spec.kind})
			}
		}
	}
	for attr := range m.Attributes() {
		if token.HasPrefixFold(attr.Name(), hooks) {
			add(attr.Name()[len(hooks):])
		}
	}
	if at.File == token.TextNone {
		return nil
	}
	file, err := f.files.File(at.File)
	if err != nil {
		return err
	}
	for tag := range doctags.At(&f.doc, file, at.Span) {
		add(tag)
	}
	return nil
}
