package phpspec

import (
	"errors"
	"io/fs"
	"iter"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/choosing"
	"github.com/stubbedev/phpkit/internal/features"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	commandRun = "run"
	// PHPSpec takes more than one place since 9.0, with commas between them.
	placesMajor = 9
	placesMinor = 0
	placeJoin   = ","
)

// Only gives the lines of scenarios and of methods, and the hashes of other examples. Up to
// release 8 a line is all that tells the methods of a class apart, also those it inherits from
// other files. Only fails with ErrInexact for a method without a line of its own, and for the
// class that takes methods from a trait.
func (r Runner) Only(chosen []tests.Choice) ([]tests.Command, error) {
	files := choosing.Files(r.project, chosen)
	many := choosing.Since(r.project, packagePHPSpec, placesMajor, placesMinor)
	for i := range files {
		if many && strings.Contains(files[i].Path, placeJoin) {
			return nil, choosing.Inexact(files[i].Path, tests.ID{})
		}
		if err := r.lines(&files[i]); err != nil {
			return nil, err
		}
	}
	places := choosing.Places(files, func(path, name string) string {
		if hashed.MatchString(name) {
			return path + hashMark + name
		}
		return features.AtLine(path, name)
	})
	if !many {
		return choosing.Each(name, []string{commandRun}, places), nil
	}
	return choosing.Joined(name, []string{commandRun}, places, placeJoin), nil
}

func (r Runner) All() (run tests.Command, besides []string) {
	return tests.Command{Binary: name, Args: []string{commandRun}}, nil
}

// lines puts a line in place of the name of each method that is chosen of a file.
func (r Runner) lines(file *choosing.File) error {
	var found []example
	for i, id := range file.IDs {
		if id.Name == token.TextNone || features.Is(file.Path) || hashed.MatchString(id.Name) {
			continue
		}
		if found == nil {
			var err error
			if found, err = r.examplesOf(id.Class, r.absolute(file.Path)); errors.Is(err, tests.ErrInexact) {
				return choosing.Inexact(file.Path, id)
			} else if err != nil {
				return err
			}
		}
		line, ok := lineOf(found, id.Name)
		if !ok {
			return choosing.Inexact(file.Path, id)
		}
		file.IDs[i].Name = strconv.Itoa(line)
	}
	return nil
}

// example is a method with the lines that it is on.
type example struct {
	name        string
	first, last int
}

func lineOf(found []example, name string) (int, bool) {
	for _, wanted := range found {
		if !strings.EqualFold(wanted.name, name) {
			continue
		}
		for line := wanted.first; line <= wanted.last; line++ {
			on := 0
			for _, other := range found {
				if other.first <= line && line <= other.last {
					on++
				}
			}
			if on == 1 {
				return line, true
			}
		}
	}
	return 0, false
}

// examplesOf gives the examples of the class in a file, and those that it inherits.
func (r Runner) examplesOf(class, path string) ([]example, error) {
	var found []example
	named, seen := map[string]bool{}, map[string]bool{}
	k, src, err := r.classIn(class, path)
	for {
		if err != nil {
			return nil, err
		}
		if k.NumTraits() > 0 {
			return nil, tests.ErrInexact
		}
		lines := ast.NewLines(src)
		for m := range k.Members() {
			key := strings.ToLower(m.Name())
			if m.Kind() != symbols.Method || named[key] {
				continue
			}
			named[key] = true
			if m.Visibility() == symbols.Public && exampleNamed.MatchString(m.Name()) {
				first, _ := lines.Position(m.NameSpan().Start)
				last, _ := lines.Position(m.Span().End - 1)
				found = append(found, example{name: m.Name(), first: first + 1, last: last + 1})
			}
		}
		if k.NumExtends() == 0 {
			return nil, tests.ErrInexact
		}
		above := k.ExtendsAt(0)
		if strings.EqualFold(above, classBehavior) {
			return found, nil
		}
		key := strings.ToLower(above)
		if seen[key] {
			return nil, tests.ErrInexact
		}
		seen[key] = true
		k, src, err = r.classNamed(above)
	}
}

// classNamed looks for a class where Composer would, and then in the sources with its name.
func (r Runner) classNamed(class string) (symbols.ClassSymbol, string, error) {
	base := class[strings.LastIndex(class, token.TextNamespaceSeparator)+1:] + suffixPHP
	named := func(yield func(string) bool) {
		for _, path := range r.project.Sources {
			if filepath.Base(path) == base && !yield(path) {
				return
			}
		}
	}
	for _, paths := range [...]iter.Seq[string]{r.project.Autoload.Candidates(class), named} {
		for path := range paths {
			if k, src, err := r.classIn(class, path); err == nil {
				return k, src, nil
			} else if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, tests.ErrInexact) {
				return k, src, err
			}
		}
	}
	return symbols.ClassSymbol{}, token.TextNone, tests.ErrInexact
}

func (r Runner) classIn(class, path string) (symbols.ClassSymbol, string, error) {
	src, err := hostfs.ReadString(r.project.Host.FS, path)
	if err != nil {
		return symbols.ClassSymbol{}, token.TextNone, hostfs.ReadError(path, err)
	}
	tree, err := parser.Parse(src, r.project.Version)
	if err != nil {
		return symbols.ClassSymbol{}, token.TextNone, hostfs.ReadError(path, err)
	}
	for k := range symbols.BuildFor(r.project.Version, tree, src, names.Resolve(tree, src)).Classes() {
		if strings.EqualFold(k.Name(), class) {
			return k, src, nil
		}
	}
	return symbols.ClassSymbol{}, token.TextNone, tests.ErrInexact
}
