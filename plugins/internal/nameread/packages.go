package nameread

import (
	"errors"
	"sync"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/naming"
)

const packagedGrain = 64

// Packaged are the names of a kind that files of packages give.
type Packaged struct {
	Kind naming.Kind
	Read Reading
	// May tells by what a file mentions whether it may give some. It follows from the file alone.
	May func(path, src string) bool
}

// InPackages gives the files of the packages of a project that may give names and what these include, but for the files in one
// directory. It looks for them at once and keeps what it finds in a file by the name of who asks, so that none is looked
// into again before it changes.
func InPackages(p plugins.Project, by, without string, of ...Packaged) ([]naming.Files, error) {
	var paths []string
	for _, path := range p.Sources {
		if _, shipped := hostfs.Within(without, path); !shipped && p.Autoload.Vendored(path) {
			paths = append(paths, path)
		}
	}
	may, err := mayGive(hostfs.NewReader(p.Host.FS), by, paths, of)
	if err != nil {
		return nil, err
	}
	files := make([]naming.Files, len(of))
	for i, one := range of {
		reader := one.Read.Beside(p.Host.FS, p.Autoload)
		files[i] = reader.Files(one.Kind, true, sync.OnceValues(func() ([]string, error) { return reader.Including(p.Host.FS, may[i]) }))
	}
	return files, nil
}

// mayGive gives for each of some names the files that may give them. What is kept of a file are the places of those.
func mayGive(files *hostfs.Reader, by string, paths []string, of []Packaged) ([][]string, error) {
	gives, errs := make([][]byte, len(paths)), make([]error, len(paths))
	var unknown []int
	for i, path := range paths {
		known := false
		if gives[i], known = files.Known(path, by); !known && !files.Passed(path) {
			unknown = append(unknown, i)
		}
	}
	parallel.For(len(unknown), packagedGrain, func(w int) func(int) {
		own := files
		if w > 0 {
			own = files.Clone()
		}
		return func(at int) {
			i := unknown[at]
			if _, err := own.Pick(paths[i], func(src []byte) bool {
				for n, one := range of {
					if one.May(paths[i], memory.BorrowString(src)) {
						gives[i] = append(gives[i], byte(n))
					}
				}
				return len(gives[i]) > 0
			}); err != nil {
				errs[i] = hostfs.ReadError(paths[i], err)
			}
		}
	})
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	may := make([][]string, len(of))
	for i, path := range paths {
		files.Found(path, by, gives[i])
		if len(gives[i]) == 0 {
			continue
		}
		files.Took(path)
		for _, n := range gives[i] {
			may[n] = append(may[n], path)
		}
	}
	return may, nil
}
