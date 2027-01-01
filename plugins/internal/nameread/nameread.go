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

// Reading finds the names of a kind in a file of PHP.
type Reading func(f *phpfile.File, to *naming.Said)

// Code gives the names that code of the project has.
func (r Reading) Code(kind naming.Kind, in func(path, src string) bool) naming.Code {
	return naming.Code{Kind: kind, In: in, Read: r}
}

// Files gives those of files that are not analysed.
func (r Reading) Files(kind naming.Kind, packaged bool, list func() ([]string, error)) naming.Files {
	return r.Reader().Files(kind, packaged, list)
}

// Reader reads files as PHP.
func (r Reading) Reader() Reader {
	return func(path string, text naming.Text, to *naming.Said) error {
		return InPHP(path, text, func(f *phpfile.File) { r(f, to) })
	}
}

// Beside has the files know the classes that others declare, as Composer finds them.
func (r Reading) Beside(fsys fs.FS, autoload *composer.Autoload) Reader {
	return func(path string, text naming.Text, to *naming.Said) error {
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
type Reader func(path string, text naming.Text, to *naming.Said) error

// Files gives the names of files that are not analysed.
func (r Reader) Files(kind naming.Kind, packaged bool, list func() ([]string, error)) naming.Files {
	return naming.Files{Kind: kind, Packaged: packaged, List: list, Read: r}
}

func (r Reader) extent(path string, text naming.Text) (naming.Extent, error) {
	to := naming.Said{Add: func(string, ast.Span) {}}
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
