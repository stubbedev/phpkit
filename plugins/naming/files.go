package naming

import (
	"io/fs"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	envExport  = "export "
	envComment = "#"
	envAssign  = "="
)

// Listing gives the files with one of some extensions below a directory, of which there are none
// if it is not there.
func Listing(fsys fs.FS, dir string, extensions ...string) func() ([]string, error) {
	return func() (found []string, err error) {
		if !hostfs.IsDir(fsys, dir) {
			return nil, nil
		}
		err = hostfs.Walk(fsys, dir, func(path string, isDir bool) bool {
			for _, extension := range extensions {
				if !isDir && strings.HasSuffix(path, extension) {
					found = append(found, strings.Clone(path))
					break
				}
			}
			return true
		})
		return found, err
	}
}

// Variables adds the variables that a .env file sets.
func Variables(_ string, text Text, to *Said) error {
	src, err := text()
	if err != nil {
		return err
	}
	at := uint32(0)
	for line := range strings.Lines(src) {
		key, _, sets := strings.Cut(line, envAssign)
		name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(key), envExport))
		if sets && name != token.TextNone && !strings.HasPrefix(name, envComment) {
			start := at + uint32(strings.Index(line, name))
			to.Add(name, ast.Span{Start: start, End: start + uint32(len(name))})
		}
		at += uint32(len(line))
	}
	return nil
}
