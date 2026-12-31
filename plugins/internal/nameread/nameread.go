// Package nameread helps plugins to read the names that files give: as far as the code tells them, with
// what it leaves open.
package nameread

import (
	"errors"
	"io/fs"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const separator = token.TextCurrentDir

// Written is a name as far as the code tells it: all of it, or how it begins and ends.
type Written struct {
	naming.Pattern
	Computed bool
	// Class tells that a computed one is the name of a class.
	Class bool
}

// Whole is a name that is known.
func Whole(text string) Written {
	return Written{Begins: text}
}

// Then gives the name with another one behind it.
func (w Written) Then(next Written) Written {
	w.Class, next.Class = false, false
	switch {
	case !w.Computed:
		next.Begins = w.Begins + next.Begins
		return next
	case !next.Computed:
		w.Ends += next.Begins
	default:
		w.Ends = next.Ends
	}
	return w
}

// Said collects the names that a file gives and what else it says of them.
type Said struct {
	Add    naming.Add
	Extent naming.Extent
}

// Name adds a name, or what is known of one that is computed. The names of classes are of no kind.
func (s *Said) Name(w Written, at ast.Span) {
	if w.Class {
		return
	}
	if w.Computed {
		s.Open(w.Pattern)
		return
	}
	s.Add(w.Begins, at)
}

// Names adds each name that an expression may be.
func (s *Said) Names(all []Written, at ast.Span) {
	for _, w := range all {
		s.Name(w, at)
	}
}

// Open tells of names that there may be besides.
func (s *Said) Open(p naming.Pattern) {
	if !slices.Contains(s.Extent.Open, p) {
		s.Extent.Open = append(s.Extent.Open, p)
	}
}

// Above opens what is below a name.
func (s *Said) Above(w Written) {
	if !w.Computed {
		w.Begins += separator
	}
	s.Open(naming.Pattern{Begins: w.Begins})
}

// Include has the names of another file, or of those in a directory, below a prefix.
func (s *Said) Include(path string, prefix Written) {
	if prefix.Computed {
		s.Open(naming.Pattern{Begins: prefix.Begins})
		return
	}
	s.Extent.Includes = append(s.Extent.Includes, naming.Inclusion{Path: path, Prefix: prefix.Begins})
}

// Reading finds the names of a kind in a file of PHP.
type Reading func(f *phpfile.File, to *Said)

func (r Reading) names(f *phpfile.File, add naming.Add) { r(f, &Said{Add: add}) }

func (r Reading) says(f *phpfile.File) naming.Extent {
	to := Said{Add: func(string, ast.Span) {}}
	r(f, &to)
	return to.Extent
}

// Code gives the names that code of the project has.
func (r Reading) Code(kind naming.Kind, in func(path, src string) bool) naming.Code {
	return naming.Code{Kind: kind, In: in, Read: r.names, Extent: r.says}
}

// Files gives those of files that are not analysed.
func (r Reading) Files(kind naming.Kind, packaged bool, list func() ([]string, error)) naming.Files {
	return r.Reader().Files(kind, packaged, list)
}

// Reader reads files as PHP.
func (r Reading) Reader() Reader {
	return func(path string, text naming.Text, to *Said) error {
		return InPHP(path, text, func(f *phpfile.File) { r(f, to) })
	}
}

// Beside has the files know the classes that others declare, as Composer finds them.
func (r Reading) Beside(fsys fs.FS, autoload *composer.Autoload) Reader {
	return func(path string, text naming.Text, to *Said) error {
		opened := map[string]*phpfile.File{}
		var errs []error
		err := InPHP(path, text, func(f *phpfile.File) {
			r(f.Beside(func(class string) (*phpfile.File, bool) {
				key := token.ToLowerASCII(class)
				of, known := opened[key]
				if !known {
					if other, err := phpfile.OpenClass(fsys, autoload, class); err == nil {
						of = other
					} else if !errors.Is(err, fs.ErrNotExist) {
						errs = append(errs, err)
					}
					opened[key] = of
				}
				return of, of != nil
			}), to)
		})
		for _, of := range opened {
			if of != nil {
				errs = append(errs, of.Close())
			}
		}
		return errors.Join(append(errs, err)...)
	}
}

// Reader finds the names of a kind in a file of any language.
type Reader func(path string, text naming.Text, to *Said) error

// Files gives the names of files that are not analysed.
func (r Reader) Files(kind naming.Kind, packaged bool, list func() ([]string, error)) naming.Files {
	return naming.Files{Kind: kind, Packaged: packaged, List: list, Read: func(path string, text naming.Text, add naming.Add) error {
		return r(path, text, &Said{Add: add})
	}, Extent: r.extent}
}

func (r Reader) extent(path string, text naming.Text) (naming.Extent, error) {
	to := Said{Add: func(string, ast.Span) {}}
	err := r(path, text, &to)
	return to.Extent, err
}

// Including gives some files and those that they include, each once.
func (r Reader) Including(fsys fs.FS, paths []string) ([]string, error) {
	paths = slices.Clone(paths)
	listed := map[string]struct{}{}
	for _, path := range paths {
		listed[hostfs.Key(path)] = struct{}{}
	}
	for i := 0; i < len(paths); i++ {
		says, err := r.extent(paths[i], func() (string, error) { return hostfs.ReadString(fsys, paths[i]) })
		if err != nil {
			return nil, err
		}
		for _, of := range says.Includes {
			if _, known := listed[hostfs.Key(of.Path)]; known {
				continue
			}
			if info, err := fs.Stat(fsys, hostfs.Name(of.Path)); err == nil && !info.IsDir() {
				listed[hostfs.Key(of.Path)] = struct{}{}
				paths = append(paths, of.Path)
			}
		}
	}
	return paths, nil
}

// Mentions tells whether a source has one of some texts.
func Mentions(src string, texts []string) bool {
	return slices.ContainsFunc(texts, func(text string) bool { return strings.Contains(src, text) })
}

// InPHP reads the text of a file as PHP.
func InPHP(path string, text naming.Text, use func(*phpfile.File)) error {
	src, err := text()
	if err != nil {
		return err
	}
	return phpfile.Inspect(path, src, use)
}
