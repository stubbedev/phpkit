package mago

import (
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	currentDir   = "./"
	wildcard     = "*"
	suffixAll    = "/**/*"
	suffixDepth  = "/**"
	suffixDirect = "/*"
)

var dirSuffixes = []string{suffixAll, suffixDepth, suffixDirect}

// Files tells which files of a project mago formats when it is given none. It goes by whole paths, as the
// patterns of mago do.
type Files struct {
	root, workspace string
	extensions      []string
	in              []string
	inLike          []*regexp.Regexp
	exclude         []string
	excludeLike     []*regexp.Regexp
	// pruneLike has the directories that are not looked into.
	pruneLike []*regexp.Regexp
}

// Files gives the files that the configuration is for.
func (c Config) Files() (*Files, error) {
	f := &Files{root: filepath.ToSlash(c.Root), extensions: c.Source.Extensions}
	f.workspace = from(f.root, filepath.ToSlash(c.Source.Workspace))
	for _, p := range c.Source.Paths {
		f.in = append(f.in, from(f.workspace, p))
		if !strings.ContainsAny(p, metacharacters) || strings.HasSuffix(p, token.TextPathSeparator) {
			continue
		}
		re, err := pathRegex(from(f.workspace, p))
		if err != nil {
			return nil, err
		}
		f.inLike = append(f.inLike, re)
	}
	for _, p := range slices.Concat(c.Source.Excludes, c.Excludes, c.Source.Includes) {
		if err := f.excludes(p, c.Source.Glob); err != nil {
			return nil, err
		}
	}
	return f, nil
}

func (f *Files) excludes(pattern string, options Glob) error {
	if !strings.Contains(pattern, wildcard) {
		f.exclude = append(f.exclude, from(f.workspace, pattern))
		return nil
	}
	if rest, ok := strings.CutPrefix(pattern, currentDir); ok {
		pattern = strings.TrimSuffix(f.workspace, token.TextPathSeparator) + token.TextPathSeparator + rest
	}
	re, err := excludeRegex(pattern, options)
	if err != nil {
		return err
	}
	f.excludeLike = append(f.excludeLike, re)
	for _, suffix := range dirSuffixes {
		dir, ok := strings.CutSuffix(pattern, suffix)
		if !ok {
			continue
		}
		if dir != token.TextNone && dir != wildcard && dir != anyDepth {
			re, err = excludeRegex(dir, options)
			f.pruneLike = append(f.pruneLike, re)
		}
		return err
	}
	return nil
}

// Has tells whether mago formats a file, whose path is that in the project, with slashes.
func (f *Files) Has(file string) bool {
	file = from(f.root, file)
	if slices.ContainsFunc(f.exclude, func(p string) bool { return file == p || isBelow(p, file) }) ||
		matches(f.excludeLike, file, f.relative(file)) {
		return false
	}
	if slices.Contains(f.in, file) {
		return true
	}
	if !f.hasExtension(path.Base(file)) {
		return false
	}
	return matches(f.inLike, file) || slices.ContainsFunc(f.in, func(dir string) bool {
		return isBelow(dir, file) && !f.isPruned(dir, file)
	})
}

func (f *Files) hasExtension(name string) bool {
	dot := strings.LastIndexByte(name, token.CharDot)
	return dot > 0 && slices.Contains(f.extensions, name[dot+1:])
}

// isPruned tells whether a directory between one that is looked into and a file is not looked into.
func (f *Files) isPruned(in, file string) bool {
	if len(f.pruneLike) == 0 {
		return false
	}
	for dir := path.Dir(file); dir != in; dir = path.Dir(dir) {
		if matches(f.pruneLike, dir, f.relative(dir)) {
			return true
		}
	}
	return false
}

func (f *Files) relative(file string) string {
	if !isBelow(f.workspace, file) {
		return file
	}
	return strings.TrimPrefix(file[len(f.workspace):], token.TextPathSeparator)
}

func isBelow(dir, file string) bool {
	rest, ok := strings.CutPrefix(file, dir)
	return ok && rest != token.TextNone && (rest[0] == token.CharSlash || strings.HasSuffix(dir, token.TextPathSeparator))
}

// from gives a path as seen from a directory.
func from(dir, p string) string {
	if path.IsAbs(p) || filepath.IsAbs(p) {
		return path.Clean(p)
	}
	return path.Join(dir, p)
}
