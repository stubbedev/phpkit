package session

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/tests"
)

const errTests = "reading the tests of %s: %w"

// Tests lends use the tests in the analysed files, and in those that are not PHP, one table for each
// library of the project that runs tests, in the order the plugins were given. Use may ask the
// session more, but must not update it.
func (s *Session) Tests(use func(runner tests.Runner, found tests.Table)) error {
	analysed := s.sorted()
	return s.testsIn(use, func(finder tests.Finder) ([]string, error) {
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
		for _, path := range paths {
			first := len(found.Tests)
			if err := finder.Find(&found, path); err != nil {
				return fmt.Errorf(errTests, path, err)
			}
			for i := first; i < len(found.Tests); i++ {
				found.Tests[i].In = path
			}
		}
		use(runner, found)
	}
	return nil
}

// testFiles gives an analysed file as the session has it, and reads any other. It is only asked
// while the session is lent.
type testFiles struct{ session *Session }

func (f testFiles) File(path string) (tests.File, error) {
	if held, err := f.session.file(path); err == nil {
		return tests.File{Path: held.path, Src: held.input.Src, Tree: held.input.Tree, Names: held.input.Names}, nil
	}
	src, err := hostfs.ReadString(f.session.host, path)
	if err != nil {
		return tests.File{}, hostfs.ReadError(path, err)
	}
	read, err := f.session.templates.read(path, src, f.session.version)
	if err != nil {
		return tests.File{}, err
	}
	return tests.File{Path: path, Src: src, Tree: read.input.Tree, Names: read.input.Names}, nil
}
