package nameread

import (
	"io/fs"
	"sync"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/naming"
)

const packagedGrain = 64

// Packages finds the files of the packages that may give names, by what they mention. All are read
// once, when the first of them is asked for: packages do not change meanwhile.
type Packages struct {
	fsys     fs.FS
	autoload *composer.Autoload
	may      map[naming.Kind]func(path, src string) bool
	read     func() (map[naming.Kind][]string, error)
}

// PackagesOf gives those of a project, without the files in one directory.
func PackagesOf(p plugins.Project, without string) *Packages {
	var paths []string
	for _, path := range p.Sources {
		if _, shipped := hostfs.Within(without, path); !shipped && p.Autoload.Vendored(path) {
			paths = append(paths, path)
		}
	}
	of := &Packages{fsys: p.Host.FS, autoload: p.Autoload, may: map[naming.Kind]func(path, src string) bool{}}
	of.read = sync.OnceValues(func() (map[naming.Kind][]string, error) { return of.scan(paths) })
	return of
}

func (p *Packages) scan(paths []string) (map[naming.Kind][]string, error) {
	kinds, errs := make([][]naming.Kind, len(paths)), make([]error, len(paths))
	files := hostfs.NewReader(p.fsys)
	parallel.For(len(paths), packagedGrain, func(w int) func(int) {
		r := files
		if w > 0 {
			r = files.Clone()
		}
		return func(i int) {
			if _, err := r.Pick(paths[i], func(src []byte) bool {
				for kind, may := range p.may {
					if may(paths[i], memory.BorrowString(src)) {
						kinds[i] = append(kinds[i], kind)
					}
				}
				return len(kinds[i]) > 0
			}); err != nil {
				errs[i] = hostfs.ReadError(paths[i], err)
			}
			if len(kinds[i]) > 0 {
				r.Took(paths[i])
			}
		}
	})
	found := map[naming.Kind][]string{}
	for i, path := range paths {
		if errs[i] != nil {
			return nil, errs[i]
		}
		for _, kind := range kinds[i] {
			found[kind] = append(found[kind], path)
		}
	}
	return found, nil
}

// Files gives those with names of a kind, of the packages that may have some, and what these include.
func (p *Packages) Files(kind naming.Kind, read Reading, may func(path, src string) bool) naming.Files {
	p.may[kind] = may
	reader := read.Beside(p.fsys, p.autoload)
	return reader.Files(kind, true, sync.OnceValues(func() ([]string, error) {
		all, err := p.read()
		if err != nil {
			return nil, err
		}
		return reader.Including(p.fsys, all[kind])
	}))
}
