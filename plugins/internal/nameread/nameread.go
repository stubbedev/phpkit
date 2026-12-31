// Package nameread helps plugins to read the names that files give: as far as the code tells them, with
// what it leaves open.
package nameread

import (
	"io/fs"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const separator = token.TextCurrentDir

// Written is a name as far as the code tells it: all of it, or how it begins and ends.
type Written struct {
	naming.Pattern
	Computed bool
}

// Whole is a name that is known.
func Whole(text string) Written {
	return Written{Begins: text}
}

// Then gives the name with another one behind it.
func (w Written) Then(next Written) Written {
	switch {
	case !w.Computed:
		next.Begins = w.Begins + next.Begins
		return next
	case !next.Computed:
		w.Ends += next.Begins
	default:
		w.Ends = next.Ends
	}
	return w
}

// In reads what an expression says of a name.
func In(f *phpfile.File, x ast.Expr) Written {
	if text, ok := f.Text(x); ok {
		return Whole(text)
	}
	if joined, ok := ast.As[ast.Binary](x); ok && joined.Op() == token.Dot {
		return In(f, joined.Left()).Then(In(f, joined.Right()))
	}
	return Written{Computed: true}
}

// Said collects the names that a file gives and what else it says of them.
type Said struct {
	Add    naming.Add
	Extent naming.Extent
}

// Name adds a name, or what is known of one that is computed.
func (s *Said) Name(w Written, at ast.Span) {
	if w.Computed {
		s.Open(w.Pattern)
		return
	}
	s.Add(w.Begins, at)
}

// Open tells of names that there may be besides.
func (s *Said) Open(p naming.Pattern) {
	if !slices.Contains(s.Extent.Open, p) {
		s.Extent.Open = append(s.Extent.Open, p)
	}
}

// Above opens what is below a name.
func (s *Said) Above(w Written) {
	if !w.Computed {
		w.Begins += separator
	}
	s.Open(naming.Pattern{Begins: w.Begins})
}

// Include has the names of another file, or of those in a directory, below a prefix.
func (s *Said) Include(path string, prefix Written) {
	if prefix.Computed {
		s.Open(naming.Pattern{Begins: prefix.Begins})
		return
	}
	s.Extent.Includes = append(s.Extent.Includes, naming.Inclusion{Path: path, Prefix: prefix.Begins})
}

// Reading finds the names of a kind in a file of PHP.
type Reading func(f *phpfile.File, to *Said)

func (r Reading) names(f *phpfile.File, add naming.Add) { r(f, &Said{Add: add}) }

func (r Reading) says(f *phpfile.File) naming.Extent {
	to := Said{Add: func(string, ast.Span) {}}
	r(f, &to)
	return to.Extent
}

// Code gives the names that code of the project has.
func (r Reading) Code(kind naming.Kind, in func(path, src string) bool) naming.Code {
	return naming.Code{Kind: kind, In: in, Read: r.names, Extent: r.says}
}

// Files gives those of files that are not analysed.
func (r Reading) Files(kind naming.Kind, packaged bool, list func() ([]string, error)) naming.Files {
	return naming.Files{Kind: kind, Packaged: packaged, List: list, Read: func(path string, text naming.Text, add naming.Add) error {
		return InPHP(path, text, func(f *phpfile.File) { r.names(f, add) })
	}, Extent: r.extent}
}

func (r Reading) extent(path string, text naming.Text) (says naming.Extent, err error) {
	err = InPHP(path, text, func(f *phpfile.File) { says = r.says(f) })
	return says, err
}

func (r Reading) saidIn(fsys fs.FS, path string) (naming.Extent, error) {
	return r.extent(path, func() (string, error) { return hostfs.ReadString(fsys, path) })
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
