package session

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const errTests = "reading the tests of %s: %w"

// Tests lends use the tests in the analysed files, and in those that are not PHP, one table for each
// library of the project that runs tests, in the order the plugins were given. Use may ask the
// session more, but must not update it.
func (s *Session) Tests(use func(runner tests.Runner, found tests.Table)) error {
	return s.testsIn(use, func(finder tests.Finder) ([]string, error) {
		analysed := s.sorted()
		lister, ok := finder.(tests.Lister)
		if !ok {
			return analysed, nil
		}
		own, err := lister.Paths()
		return slices.Concat(analysed, own), err
	})
}

// TestsIn is Tests for one file, and reads no other but those that say something of its tests. A
// runner that finds none there is given with an empty table.
func (s *Session) TestsIn(path string, use func(runner tests.Runner, found tests.Table)) error {
	return s.testsIn(use, func(tests.Finder) ([]string, error) {
		if held, err := s.file(path); err == nil {
			return []string{held.path}, nil
		}
		return []string{filepath.Clean(path)}, nil
	})
}

func (s *Session) testsIn(use func(runner tests.Runner, found tests.Table), in func(tests.Finder) ([]string, error)) error {
	s.gate.lend()
	defer s.gate.returned()
	for _, runner := range s.runners {
		finder, err := runner.Open(s.codebase, testFiles{s})
		if err != nil {
			return err
		}
		paths, err := in(finder)
		if err != nil {
			return err
		}
		var found tests.Table
		if err := findIn(finder, &found, paths); err != nil {
			return err
		}
		use(runner, found)
	}
	return nil
}

// findIn adds the tests of some files in their order, and stops at the first that cannot be read.
func findIn(finder tests.Finder, found *tests.Table, paths []string) error {
	add := func(path string, find func(dst *tests.Table) error) error {
		first := len(found.Tests)
		if err := find(found); err != nil {
			return fmt.Errorf(errTests, path, err)
		}
		for i := first; i < len(found.Tests); i++ {
			found.Tests[i].In = path
		}
		return nil
	}
	reader, ok := finder.(tests.Reader)
	if !ok {
		for _, path := range paths {
			if err := add(path, func(dst *tests.Table) error { return finder.Find(dst, path) }); err != nil {
				return err
			}
		}
		return nil
	}
	var failed error
	parallel.Ordered(len(paths), func(i int) func(dst *tests.Table) error {
		find, err := reader.Read(paths[i])
		if err != nil {
			return func(*tests.Table) error { return err }
		}
		return find
	}, func(i int, find func(dst *tests.Table) error) {
		if failed == nil {
			failed = add(paths[i], find)
		}
	})
	return failed
}

// testFiles gives an analysed file as the session has it, and reads any other. It is only asked
// while the session is lent.
type testFiles struct{ session *Session }

func (f testFiles) File(path string) (tests.File, error) {
	if held, err := f.session.file(path); err == nil {
		tree, resolved := held.read()
		return tests.File{Path: held.path, Src: held.body.text(), Tree: tree, Names: resolved}, nil
	}
	src, err := f.Text(path)
	if err != nil {
		return tests.File{}, err
	}
	read, err := f.session.templates.read(path, src)
	if err != nil {
		return tests.File{}, err
	}
	return tests.File{Path: path, Src: src, Tree: read.Tree, Names: read.Names}, nil
}

func (f testFiles) Text(path string) (string, error) {
	if held, err := f.session.file(path); err == nil {
		return held.body.text(), nil
	}
	src, err := hostfs.ReadString(f.session.host, path)
	if err != nil {
		return token.TextNone, hostfs.ReadError(path, err)
	}
	return src, nil
}
