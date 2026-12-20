package composer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const maxSymlinks = 40

func physicalPath(fsys fs.FS, base, p string) (string, error) {
	resolved := base
	if root, rest, ok := rootOf(p, base); ok {
		resolved, p = root, rest
	}
	pending := splitPath(p)
	for links := 0; len(pending) > 0; {
		name := pending[0]
		pending = pending[1:]
		switch name {
		case token.TextCurrentDir:
			continue
		case token.TextParentDir:
			resolved = filepath.Dir(resolved)
			continue
		}
		next := filepath.Join(resolved, name)
		info, err := fs.Lstat(fsys, hostfs.Name(next))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return unresolved(next, pending), nil
		case err != nil:
			return token.TextNone, fmt.Errorf(errResolving, next, err)
		case info.Mode()&fs.ModeSymlink == 0 && !info.IsDir() && len(pending) > 0:
			return unresolved(next, pending), nil
		case info.Mode()&fs.ModeSymlink == 0:
			resolved = next
			continue
		}
		if links++; links > maxSymlinks {
			return unresolved(next, pending), nil
		}
		target, err := fs.ReadLink(fsys, hostfs.Name(next))
		if err != nil {
			return token.TextNone, fmt.Errorf(errResolving, next, err)
		}
		if root, rest, ok := rootOf(target, resolved); ok {
			resolved, target = root, rest
		}
		pending = append(splitPath(target), pending...)
	}
	return resolved, nil
}

func unresolved(prefix string, rest []string) string {
	return filepath.Join(append([]string{prefix}, rest...)...)
}

func rootOf(p, ref string) (string, string, bool) {
	volume := filepath.VolumeName(p)
	rest := p[len(volume):]
	if rest == token.TextNone || !os.IsPathSeparator(rest[0]) {
		return token.TextNone, p, false
	}
	if volume == token.TextNone {
		volume = filepath.VolumeName(ref)
	}
	return volume + string(filepath.Separator), rest, true
}

func splitPath(p string) []string { return strings.FieldsFunc(p, isSeparator) }

func isSeparator(r rune) bool { return r < utf8.RuneSelf && os.IsPathSeparator(uint8(r)) }
