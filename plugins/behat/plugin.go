// Package behat finds the tests of Behat: the scenarios of the .feature files of a project, and the
// hooks of its contexts.
//
// A scenario is known by its file and line, as Behat takes it on its command line and keeps it for
// another run. Each row of examples is a test. A hook that is only for some tags or scenarios is
// given like any other.
package behat

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/gherkin"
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

	lineMark = ":"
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
type Runner struct{ project plugins.Project }

func NewRunner(p plugins.Project) Runner { return Runner{project: p} }

func (r Runner) Open(cb *codex.Codebase, files tests.Files) (tests.Finder, error) {
	f := &finder{project: r.project, cb: cb, files: files, declared: map[string]*codex.File{}}
	for file := range cb.Files() {
		f.declared[file.Path()] = file
	}
	return f, nil
}

// Write gives the path of the feature from the directory of the project, and the line of the
// scenario or of the row.
func (Runner) Write(id tests.ID) string { return id.Class + lineMark + id.Name }

// Read takes what Write gives, and the same with a path from the root.
func (r Runner) Read(written string) (tests.ID, bool) {
	at := strings.LastIndex(written, lineMark)
	if at < 0 || !features.Is(written[:at]) {
		return tests.ID{}, false
	}
	line := written[at+len(lineMark):]
	if number, err := strconv.Atoi(line); err != nil || number <= 0 {
		return tests.ID{}, false
	}
	return tests.ID{Class: relative(r.project, written[:at]), Name: line}, true
}

func relative(p plugins.Project, path string) string {
	if below, ok := strings.CutPrefix(path, p.Autoload.Dir()+string(filepath.Separator)); ok {
		path = below
	}
	return filepath.ToSlash(path)
}

type finder struct {
	project  plugins.Project
	cb       *codex.Codebase
	files    tests.Files
	declared map[string]*codex.File
	doc      phpdoc.Doc
}

func (f *finder) Paths() ([]string, error) { return features.Paths(f.project) }

func (f *finder) Find(dst *tests.Table, path string) error {
	if !features.Is(path) {
		return f.contexts(dst, path)
	}
	file, err := features.Read(f.project, path)
	if err != nil {
		return err
	}
	lines := ast.NewLines(file.Src)
	shown := relative(f.project, path)
	file.Find(dst, func(test *tests.Test, run gherkin.Run) {
		line, _ := lines.Position(file.Span(run).Start)
		test.ID = tests.ID{Class: shown, Name: strconv.Itoa(line + 1)}
		if run.Row >= 0 {
			own := file.Rows[run.Row].Tags
			for _, tag := range file.Tags[own.From:own.To] {
				test.Groups = append(test.Groups, tag.Name)
			}
		}
	})
	return nil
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
