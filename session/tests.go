package session

import (
	"fmt"
	"slices"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/tests"
)

const errTests = "reading the tests of %s: %w"

// Tests lends use the tests in the analysed files, and in those that are not PHP, one table for each library of the project that
// runs tests, in the order the plugins were given. Use may ask the session more, but must not
// update it.
func (s *Session) Tests(use func(runner tests.Runner, found tests.Table)) error {
	s.gate.lend()
	defer s.gate.returned()
	analysed := s.sorted()
	for _, runner := range s.runners {
		finder, err := runner.Open(s.codebase, testFiles{s})
		if err != nil {
			return err
		}
		paths := analysed
		if lister, ok := finder.(tests.Lister); ok {
			own, err := lister.Paths()
			if err != nil {
				return err
			}
			paths = slices.Concat(analysed, own)
		}
		var found tests.Table
		for _, path := range paths {
			if err := finder.Find(&found, path); err != nil {
				return fmt.Errorf(errTests, path, err)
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
