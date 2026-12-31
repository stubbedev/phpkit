// Package choosing turns chosen tests into the arguments of commands, for the runners that take the
// paths of files and a regular expression of PCRE for the names.
package choosing

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/internal/features"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	// limit is how many bytes the arguments of a command have. Windows takes 32767 characters in
	// all, and PCRE compiles a letter to two bytes, of which it takes 65535.
	limit       = 24000
	optionMark  = "-"
	optionHere  = "./"
	optionName  = "--filter"
	filterStart = "{^(?:"
	filterEnd   = ")$}sD"
	either      = "|"
	nul         = "\x00"
	nulWritten  = `\x00`
	versionMark = "v"
	errChoice   = "choosing class %q, name %q and data %q in %s: %w"
	// versionParts are the major and minor version, and the rest.
	versionParts = 3
)

// File is what is chosen of a file. Without IDs it is all of it.
type File struct {
	Path string
	IDs  []tests.ID
}

// Files gathers the choices by file, with the paths as they are from the project. What is
// chosen twice is there once.
func Files(p plugins.Project, chosen []tests.Choice) []File {
	var out []File
	at := map[string]int{}
	for _, c := range chosen {
		path := features.Relative(p, filepath.Clean(c.File()))
		if strings.HasPrefix(path, optionMark) {
			path = optionHere + path
		}
		i, seen := at[path]
		if !seen {
			i = len(out)
			at[path] = i
			out = append(out, File{Path: path})
		}
		f := &out[i]
		if c.ID() == (tests.ID{}) {
			f.IDs = nil
			continue
		}
		if whole := seen && f.IDs == nil; !whole && !slices.Contains(f.IDs, c.ID()) {
			f.IDs = append(f.IDs, c.ID())
		}
	}
	return out
}

// Inexact tells which choice cannot be run without other tests.
func Inexact(path string, id tests.ID) error {
	return fmt.Errorf(errChoice, id.Class, id.Name, id.Data, path, tests.ErrInexact)
}

// Quote writes a text for a regular expression.
func Quote(text string) string {
	return strings.ReplaceAll(regexp.QuoteMeta(text), nul, nulWritten)
}

// Split gives commands that have the arguments between them, each after the first ones.
func Split(binary string, first, args []string) []tests.Command {
	var out []tests.Command
	size := limit
	for _, arg := range args {
		if size+len(arg) >= limit {
			out = append(out, tests.Command{Binary: binary, Args: slices.Clone(first)})
			size = 0
		}
		last := &out[len(out)-1]
		last.Args = append(last.Args, arg)
		size += len(arg) + 1
	}
	return out
}

// Joined is Split for a runner that takes all of them in one argument.
func Joined(binary string, first, args []string, join string) []tests.Command {
	out := Split(binary, nil, args)
	for i := range out {
		out[i].Args = append(slices.Clone(first), strings.Join(out[i].Args, join))
	}
	return out
}

// Each gives a command for every argument.
func Each(binary string, first, args []string) []tests.Command {
	out := make([]tests.Command, len(args))
	for i, arg := range args {
		out[i] = tests.Command{Binary: binary, Args: append(slices.Clone(first), arg)}
	}
	return out
}

// Named gives commands for a runner that has one filter for the names of all tests in the files it
// is given. Pattern writes what matches the name of a test, or of those of a class, and gives false
// for one that the filter cannot tell from others. A runner that takes one file at a time is not
// together.
func Named(binary string, first []string, files []File, together bool, pattern func(tests.ID) (string, bool)) ([]tests.Command, error) {
	var out []tests.Command
	var all, paths, patterns []string
	size := 0
	flush := func() {
		if len(paths) > 0 {
			args := append(slices.Clone(first), optionName, filterStart+strings.Join(patterns, either)+filterEnd)
			out = append(out, tests.Command{Binary: binary, Args: append(args, paths...)})
		}
		paths, patterns, size = nil, nil, 0
	}
	for _, f := range files {
		if f.IDs == nil {
			all = append(all, f.Path)
			continue
		}
		if !together {
			flush()
		}
		for _, id := range f.IDs {
			written, ok := pattern(id)
			if !ok || len(written) > limit {
				return nil, Inexact(f.Path, id)
			}
			if size+len(written)+len(f.Path) > limit {
				flush()
			}
			if len(paths) == 0 || paths[len(paths)-1] != f.Path {
				paths = append(paths, f.Path)
				size += len(f.Path) + 1
			}
			patterns = append(patterns, written)
			size += len(written) + len(either)
		}
	}
	flush()
	if together {
		return append(out, Split(binary, first, all)...), nil
	}
	return append(out, Each(binary, first, all)...), nil
}

// Places gives what a runner takes that knows a test by its file and something behind it. A test
// without a name is all of its file.
func Places(files []File, write func(path, name string) string) []string {
	var out []string
	for _, f := range files {
		if f.IDs == nil || slices.ContainsFunc(f.IDs, func(id tests.ID) bool { return id.Name == token.TextNone }) {
			out = append(out, f.Path)
			continue
		}
		for _, id := range f.IDs {
			out = append(out, write(f.Path, id.Name))
		}
	}
	return out
}

// Since tells whether the release of a package that is installed is one or later. It is not when the
// package is unknown or no release, as dev-main.
func Since(p plugins.Project, name string, major, minor int) bool {
	at := slices.IndexFunc(p.Packages, func(installed composer.Package) bool { return installed.Name == name })
	if at < 0 {
		return false
	}
	parts := strings.SplitN(strings.TrimPrefix(p.Packages[at].Version, versionMark), token.VersionSeparator, versionParts)
	if len(parts) < versionParts {
		return false
	}
	hasMajor, errMajor := strconv.Atoi(parts[0])
	hasMinor, errMinor := strconv.Atoi(parts[1])
	return errMajor == nil && errMinor == nil && (hasMajor > major || hasMajor == major && hasMinor >= minor)
}
