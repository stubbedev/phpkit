package naming

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

const separator = token.TextCurrentDir

// Said collects the names that a file gives and what else it says of them.
type Said struct {
	Add    Add
	Extent Extent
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
func (s *Said) Open(p Pattern) {
	if !slices.Contains(s.Extent.Open, p) {
		s.Extent.Open = append(s.Extent.Open, p)
	}
}

// Above opens what is below a name.
func (s *Said) Above(w Written) {
	if !w.Computed {
		w.Begins += separator
	}
	s.Open(Pattern{Begins: w.Begins})
}

// Include has the names of another file, or of those in a directory, below a prefix.
func (s *Said) Include(path string, prefix Written) {
	if prefix.Computed {
		s.Open(Pattern{Begins: prefix.Begins})
		return
	}
	s.Extent.Includes = append(s.Extent.Includes, Inclusion{Path: path, Prefix: prefix.Begins})
}
