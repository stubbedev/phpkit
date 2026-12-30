// Package codeception finds the tests of Codeception: the methods of Cest classes, the scripts that
// are Cepts, the scenarios of .feature files, and the tests of PHPUnit that it runs as well.
//
// The hooks are those of a whole class. Not among them are the methods that an attribute Before or
// After, or a tag of that name, runs around a single test. The groups are those written at a test,
// without what the configuration adds by its path.
package codeception

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/gherkin"
	"github.com/stubbedev/phpkit/internal/features"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	name               = "codeception"
	packageCodeception = "codeception/codeception"

	suffixCest = "Cest.php"
	suffixCept = "Cept.php"
	suffixTest = "Test.php"
	suffixPHP  = ".php"
	classCest  = "Cest"
	hiddenMark = "_"

	hookBefore = "_before"
	hookAfter  = "_after"
	hookPassed = "_passed"
	hookFailed = "_failed"

	idMark      = ":"
	cellsMark   = " | "
	cellsJoin   = ", "
	dataPattern = `^(?:[^\s:]+:)*(?:[0-9a-f]{7}|[^\s:]+)$`

	wantedPattern  = `\$I->(wantTo|wantToTest)\(\s*['"](.*?)['"]\s*\);`
	wantedTest     = "wantToTest"
	wantedPrefix   = "test "
	wordEndPattern = `([A-Z]+)([A-Z][a-z])`
	wordPattern    = `([a-z\d])([A-Z])`
	wordsApart     = "$1 $2"
)

var (
	dataWritten = regexp.MustCompile(dataPattern)
	wanted      = regexp.MustCompile(wantedPattern)
	wordEnd     = regexp.MustCompile(wordEndPattern)
	word        = regexp.MustCompile(wordPattern)
)

var hookSpecs = [...]struct {
	name string
	kind tests.HookKind
}{
	{name: hookBefore, kind: tests.BeforeEach},
	{name: hookAfter, kind: tests.AfterEach},
	{name: hookPassed, kind: tests.AfterEach},
	{name: hookFailed, kind: tests.AfterEach},
}

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageCodeception}, Discover: func(p plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Tests: NewRunner(p)}, nil
	}}
}

// Runner reads tests as Codeception does.
type Runner struct{ project plugins.Project }

func NewRunner(p plugins.Project) Runner { return Runner{project: p} }

func (r Runner) Open(cb *codex.Codebase, files tests.Files) (tests.Finder, error) {
	f := &finder{
		project: r.project, cb: cb, files: files, declared: map[string]*codex.File{}, phpunit: phpunit.NewReader(cb, files),
		marks: marker{cb: cb, files: files, arena: types.NewArena()},
	}
	for file := range cb.Files() {
		f.declared[file.Path()] = file
	}
	return f, nil
}

// Write gives the signature that Codeception has for a test, such as Tests\LoginCest:signIn. A
// Cept has no class. For a scenario the class is the name of its file.
func (Runner) Write(id tests.ID) string {
	written := id.Name
	if id.Class != token.TextNone {
		written = id.Class + idMark + written
	}
	if id.Data != token.TextNone {
		written += idMark + id.Data
	}
	return written
}

// Read takes what Write gives. The data is the environment that a test runs in and the first
// digits of the hash of its example, as far as it has them.
func (Runner) Read(written string) (tests.ID, bool) {
	class, rest, ok := strings.Cut(written, idMark)
	if !ok {
		return tests.ID{Name: written}, strings.HasSuffix(written, strings.TrimSuffix(suffixCept, suffixPHP))
	}
	if class == token.TextNone || rest == token.TextNone {
		return tests.ID{}, false
	}
	end := 0
	for end < len(rest) && lexer.IsLabelChar(rest[end]) {
		end++
	}
	if data, ok := strings.CutPrefix(rest[end:], idMark); ok && end > 0 && dataWritten.MatchString(data) {
		return tests.ID{Class: class, Name: rest[:end], Data: data}, true
	}
	return tests.ID{Class: class, Name: rest}, true
}

type finder struct {
	project  plugins.Project
	cb       *codex.Codebase
	files    tests.Files
	declared map[string]*codex.File
	phpunit  *phpunit.Reader
	marks    marker
}

func (f *finder) Paths() ([]string, error) { return features.Paths(f.project) }

func (f *finder) Find(dst *tests.Table, path string) error {
	switch {
	case features.Is(path):
		return f.feature(dst, path)
	case strings.HasSuffix(path, suffixCept):
		return f.cept(dst, path)
	case strings.HasSuffix(path, suffixCest):
		return f.classes(path, func(k codex.Class) error {
			if !strings.HasSuffix(k.Name(), classCest) {
				return nil
			}
			return f.cest(dst, k)
		})
	case strings.HasSuffix(path, suffixTest):
		return f.classes(path, func(k codex.Class) error {
			if !k.Extends(phpunit.ClassTestCase) {
				return nil
			}
			return f.unit(dst, k)
		})
	}
	return nil
}

// classes gives those that a file declares and that can be made.
func (f *finder) classes(path string, use func(codex.Class) error) error {
	file, ok := f.declared[path]
	if !ok {
		return nil
	}
	for decl := range file.Classes() {
		_, _, anonymous := codex.ParseAnonymousClassName(decl.Name())
		if anonymous || decl.Kind() != symbols.Class || decl.Flags()&symbols.Abstract != 0 {
			continue
		}
		if err := use(f.cb.Declared(decl)); err != nil {
			return err
		}
	}
	return nil
}

func placeOf(look codex.Lookup) tests.Place {
	m := look.Member()
	return tests.Place{File: m.File().Path(), Span: m.Span()}
}

func (f *finder) unit(dst *tests.Table, k codex.Class) error {
	first := len(dst.Tests)
	if err := f.phpunit.Class(dst, k); err != nil {
		return err
	}
	for i := first; i < len(dst.Tests); i++ {
		if look, ok := k.Method(dst.Tests[i].Name); ok {
			if err := f.marks.read(dst, &dst.Tests[i], k, look); err != nil {
				return err
			}
		}
	}
	return nil
}

func (f *finder) cest(dst *tests.Table, k codex.Class) error {
	for look := range f.phpunit.Methods(k) {
		if look.Visibility() != symbols.Public {
			continue
		}
		at := placeOf(look)
		if strings.HasPrefix(look.Name(), hiddenMark) {
			for _, spec := range hookSpecs {
				if strings.EqualFold(spec.name, look.Name()) {
					dst.Hooks = append(dst.Hooks, tests.Hook{Place: at, Class: k.Name(), Name: look.Name(), Kind: spec.kind})
				}
			}
			continue
		}
		file, err := f.files.File(at.File)
		if err != nil {
			return err
		}
		test := tests.Test{Class: k.Name(), Name: look.Name(), Place: at, Title: titled(at.Span.Text(file.Src), spoken(look.Name())), Base: k.Name(), Kind: tests.KindMethod}
		if err := f.marks.read(dst, &test, k, look); err != nil {
			return err
		}
		if err := f.phpunit.Cover(&test, k, look); err != nil {
			return err
		}
		dst.Tests = append(dst.Tests, test)
	}
	return nil
}

// spoken makes words of the name of a method.
func spoken(method string) string {
	return strings.ToLower(word.ReplaceAllString(wordEnd.ReplaceAllString(method, wordsApart), wordsApart))
}

// titled gives what the code says that the actor wants, and otherwise the title given.
func titled(code, otherwise string) string {
	found := wanted.FindStringSubmatch(code)
	switch {
	case found == nil:
		return otherwise
	case found[1] == wantedTest:
		return wantedPrefix + found[2]
	}
	return found[2]
}

func (f *finder) cept(dst *tests.Table, path string) error {
	file, err := f.files.File(path)
	if err != nil {
		return err
	}
	base := strings.TrimSuffix(filepath.Base(path), suffixPHP)
	test := tests.Test{
		Name: base, File: path, Span: file.Tree.Program().Span(), Kind: tests.KindCall,
		Title: titled(file.Src, strings.TrimSuffix(base, strings.TrimSuffix(suffixCept, suffixPHP))),
	}
	commented(&test, file.Src, f.project.Version)
	dst.Tests = append(dst.Tests, test)
	return nil
}

func (f *finder) feature(dst *tests.Table, path string) error {
	file, err := features.Read(f.project, path)
	if err != nil {
		return err
	}
	class := strings.TrimSuffix(filepath.Base(path), gherkin.Extension)
	file.Find(dst, func(test *tests.Test, run gherkin.Run) {
		title := file.Scenarios[run.Scenario].Title
		if run.Row >= 0 {
			title += cellsMark + strings.Join(cells(file.Rows[run.Row].Span.Text(file.Src)), cellsJoin)
		}
		test.ID = tests.ID{Class: class, Name: title}
	})
	return nil
}

func cells(row string) []string {
	var out []string
	for cell := range gherkin.Cells(row) {
		out = append(out, cell)
	}
	return out
}
