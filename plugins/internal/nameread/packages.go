package nameread

import (
	"io/fs"
	"sync"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/naming"
)

const packagedGrain = 64

// Packages finds the files of the packages that may give names, by what they mention. All are read
// once, when the first of them is asked for: packages do not change meanwhile.
type Packages struct {
	fsys fs.FS
	may  map[naming.Kind]func(path, src string) bool
	read func() (map[naming.Kind][]string, error)
}

// PackagesOf gives those of a project, without the files in one directory.
func PackagesOf(p plugins.Project, without string) *Packages {
	var paths []string
	for _, path := range p.Sources {
		if _, shipped := hostfs.Within(without, path); !shipped && p.Autoload.Vendored(path) {
			paths = append(paths, path)
		}
	}
	of := &Packages{fsys: p.Host.FS, may: map[naming.Kind]func(path, src string) bool{}}
	of.read = sync.OnceValues(func() (map[naming.Kind][]string, error) { return of.scan(paths) })
	return of
}

func (p *Packages) scan(paths []string) (map[naming.Kind][]string, error) {
	kinds, errs := make([][]naming.Kind, len(paths)), make([]error, len(paths))
	parallel.For(len(paths), packagedGrain, func(int) func(int) {
		return func(i int) {
			src, err := hostfs.ReadString(p.fsys, paths[i])
			if err != nil {
				errs[i] = hostfs.ReadError(paths[i], err)
				return
			}
			for kind, may := range p.may {
				if may(paths[i], src) {
					kinds[i] = append(kinds[i], kind)
				}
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
	return read.Files(kind, true, sync.OnceValues(func() ([]string, error) {
		all, err := p.read()
		if err != nil {
			return nil, err
		}
		paths := all[kind]
		listed := map[string]struct{}{}
		for _, path := range paths {
			listed[hostfs.Key(path)] = struct{}{}
		}
		for i := 0; i < len(paths); i++ {
			says, err := read.saidIn(p.fsys, paths[i])
			if err != nil {
				return nil, err
			}
			for _, of := range says.Includes {
				if _, known := listed[hostfs.Key(of.Path)]; known {
					continue
				}
				if _, err := fs.Stat(p.fsys, hostfs.Name(of.Path)); err == nil {
					listed[hostfs.Key(of.Path)] = struct{}{}
					paths = append(paths, of.Path)
				}
			}
		}
		return paths, nil
	}))
}
