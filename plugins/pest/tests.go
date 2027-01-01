package pest

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/declaring"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

type finder struct {
	cb           *codex.Codebase
	files        tests.Files
	dir          string
	version      token.Version
	shared       []use
	sharedUnread []tests.Unread
	// datasets are those of the files that are for nothing else, read when a test asks for one.
	datasets []dataset
	loaded   bool
}

func (f *finder) read(path string) (declared, error) {
	file, err := f.files.File(path)
	if err != nil {
		return declared{}, err
	}
	s := script{Script: declaring.New(f.cb, file)}
	s.Run(f.version, s.expression)
	for i := range s.datasets {
		s.datasets[i].scope = f.scope(path)
	}
	return s.declared, nil
}

func (f *finder) Find(dst *tests.Table, path string) error {
	add, err := f.Read(path)
	if err != nil {
		return err
	}
	return add(dst)
}

func (f *finder) Read(path string) (func(dst *tests.Table) error, error) {
	text, err := f.files.Text(path)
	if err != nil {
		return nil, err
	}
	if !declares(text) {
		return addNothing, nil
	}
	found, err := f.read(path)
	if err != nil {
		return nil, err
	}
	if len(found.tests)+len(found.unread) == 0 {
		return addNothing, nil
	}
	return func(dst *tests.Table) error { return f.add(dst, path, found) }, nil
}

func addNothing(*tests.Table) error { return nil }

func (f *finder) add(dst *tests.Table, path string, found declared) error {
	dst.Unread = append(dst.Unread, found.unread...)
	relative, err := filepath.Rel(f.dir, path)
	if err != nil {
		return err
	}
	class, ok := ClassName(relative)
	if !ok || len(found.tests) == 0 {
		return nil
	}
	base, groups, hooks := f.applied(dst, path, found.uses)
	for _, hook := range slices.Concat(hooks, found.hooks) {
		hook.Class = class
		dst.Hooks = append(dst.Hooks, hook)
	}
	for _, test := range found.tests {
		test.Class, test.Filter.Class, test.Base, test.Targets = class, strings.TrimPrefix(class, classPrefix), base, found.targets
		for i := range test.Needs {
			test.Needs[i].Class = class
		}
		for _, group := range groups {
			if !slices.Contains(test.Groups, group) {
				test.Groups = append(test.Groups, group)
			}
		}
		for i := range test.Data {
			if test.Data[i].Kind != tests.DataShared {
				continue
			}
			if test.Data[i].Place, err = f.sharedData(test.Data[i].Name, path, found.datasets); err != nil {
				return err
			}
		}
		dst.Tests = append(dst.Tests, test)
	}
	return nil
}

// applied gives what tests/Pest.php and the file itself say of the tests in the file.
func (f *finder) applied(dst *tests.Table, path string, own []use) (base string, groups []string, hooks []tests.Hook) {
	for _, u := range slices.Concat(f.shared, own) {
		if !slices.ContainsFunc(u.targets, func(p tests.Pattern) bool { return p.Has(path) }) {
			continue
		}
		for _, class := range u.classes {
			if k, ok := f.cb.Class(class); ok && k.Decl().Kind() == symbols.Class && base == token.TextNone {
				base = k.Name()
			}
		}
		groups = append(groups, u.groups...)
		hooks = append(hooks, u.hooks...)
	}
	for _, unread := range f.sharedUnread {
		if unread.Part == tests.PartBase {
			dst.Unread = append(dst.Unread, unread)
		}
	}
	f.sharedUnread = nil
	if base == token.TextNone {
		base = phpunit.ClassTestCase
	}
	return base, groups, hooks
}

// sharedData finds a dataset by its name: the one declared nearest to the file.
func (f *finder) sharedData(name, path string, own []dataset) (tests.Place, error) {
	if !f.loaded {
		f.loaded = true
		for file := range f.cb.Files() {
			if !f.declaresDatasets(file.Path()) {
				continue
			}
			read, err := f.read(file.Path())
			if err != nil {
				return tests.Place{}, err
			}
			f.datasets = append(f.datasets, read.datasets...)
		}
	}
	var nearest dataset
	for _, d := range slices.Concat(f.datasets, own) {
		if d.name == name && d.serves(path) && len(d.scope) >= len(nearest.scope) {
			nearest = d
		}
	}
	return nearest.Place, nil
}

// inTests gives the directories from the one of the tests to a file.
func (f *finder) inTests(path string) ([]string, bool) {
	relative, ok := strings.CutPrefix(path, filepath.Join(f.dir, testsDirectory)+string(filepath.Separator))
	if !ok {
		return nil, false
	}
	parts := strings.Split(relative, string(filepath.Separator))
	return parts[:len(parts)-1], true
}

func (f *finder) declaresDatasets(path string) bool {
	directories, ok := f.inTests(path)
	if !ok {
		return false
	}
	return filepath.Base(path) == fileDatasets || slices.Contains(directories, dirDatasets) || path == filepath.Join(f.dir, testsDirectory, fileConfig)
}

// scope gives the start of the paths of the files that a dataset in a file is for.
func (f *finder) scope(path string) string {
	directories, ok := f.inTests(path)
	if !ok || !f.declaresDatasets(path) {
		return path
	}
	if at := slices.Index(directories, dirDatasets); at >= 0 {
		return filepath.Join(append([]string{f.dir, testsDirectory}, directories[:at]...)...)
	}
	return filepath.Dir(path)
}
