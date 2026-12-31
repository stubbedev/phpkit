package tests

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	separator  = "/"
	wildcard   = "*"
	anyDepth   = "**"
	hidden     = "."
	classStart = "["
	anyOne     = "?"
)

// Settings is what a project tells a runner. Every path in it is absolute.
type Settings struct {
	// File is where they are from, empty when the project has none.
	File string
	// Bootstrap is the script that runs before the tests.
	Bootstrap string
	Suites    []Suite
	// Source is the code of the project itself, which its coverage is about.
	Source Selection
	// Cache are the files and directories in which the runner keeps what came of the last run. No test
	// depends on them.
	Cache []string
}

// Suite is a part of the tests that has a name.
type Suite struct {
	Name string
	Selection
}

// Suite gives the first suite that has the file, which is the one that runs it.
func (s Settings) Suite(file string) (Suite, bool) {
	for _, suite := range s.Suites {
		if suite.Has(file) {
			return suite, true
		}
	}
	return Suite{}, false
}

// Selection is a choice of files.
type Selection struct {
	Include, Exclude []Pattern
}

// Has reports whether the file is one of those chosen.
func (s Selection) Has(file string) bool {
	_, in := s.By(file)
	return in
}

// By gives the first pattern that chooses the file.
func (s Selection) By(file string) (Pattern, bool) {
	for _, out := range s.Exclude {
		if out.Has(file) {
			return Pattern{}, false
		}
	}
	for _, in := range s.Include {
		if in.Has(file) {
			return in, true
		}
	}
	return Pattern{}, false
}

// Pattern are the files below a directory whose names start with Prefix and end with Suffix, or
// one file. In Path, * stands for a part of a name and ** for any number of directories.
type Pattern struct {
	Path           string
	Prefix, Suffix string
	// Groups are given to the tests in the files.
	Groups []string
}

// Has reports whether the file is one of the pattern. What is in a hidden directory is not,
// unless the path of the pattern leads into it.
func (p Pattern) Has(file string) bool {
	file = filepath.ToSlash(file)
	name := path.Base(file)
	if !strings.HasPrefix(name, p.Prefix) || !strings.HasSuffix(name, p.Suffix) {
		return false
	}
	at := strings.TrimRight(filepath.ToSlash(p.Path), separator)
	if !strings.ContainsAny(at, wildcard+anyOne+classStart) {
		below, ok := strings.CutPrefix(file, at)
		return ok && (below == token.TextNone || strings.HasPrefix(below, separator) && visible(strings.Split(below[len(separator):], separator)))
	}
	return matches(strings.Split(at, separator), strings.Split(file, separator))
}

func visible(parts []string) bool {
	for _, directory := range parts[:len(parts)-1] {
		if strings.HasPrefix(directory, hidden) {
			return false
		}
	}
	return true
}

func matches(pattern, file []string) bool {
	for i, want := range pattern {
		if want == anyDepth {
			for skipped := i; skipped <= len(file); skipped++ {
				if matches(pattern[i+1:], file[skipped:]) {
					return true
				}
			}
			return false
		}
		if i >= len(file) {
			return false
		}
		if fits, err := path.Match(want, file[i]); err != nil || !fits {
			return false
		}
	}
	return len(file) == len(pattern) || visible(file[len(pattern):])
}
