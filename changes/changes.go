// Package changes tells what a change of a project's files does to what they declare.
//
// Of compares two versions of files and gives the members that differ: classes, methods,
// properties, constants, functions and the code of a file outside of these. A member is another when
// its code, a type in its docblock or what a name in it stands for is another. White space, comments,
// a trailing comma and imports that name the same are no change.
//
// ParseDiff reads a unified diff, whose files give the text from before the change by that from
// after it. Configured compares the files that are no PHP by what they have frameworks run. Affected goes on from the members that changed to those that take from them, in a
// session.
package changes

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

// File is one file in both versions. One that was added has no Before, and one that was removed
// no After.
type File struct{ Before, After *plugins.Source }

// Pair gives the files that differ between two versions of a project, by their paths.
func Pair(before, after []plugins.Source) []File {
	now := make(map[string]*plugins.Source, len(after))
	for i := range after {
		now[after[i].Path] = &after[i]
	}
	var files []File
	for i := range before {
		was := &before[i]
		is := now[was.Path]
		delete(now, was.Path)
		if is == nil || is.Src != was.Src {
			files = append(files, File{Before: was, After: is})
		}
	}
	for i := range after {
		if is := &after[i]; now[is.Path] == is {
			files = append(files, File{After: is})
		}
	}
	return files
}

// Parts are what of a member is another.
type Parts uint8

const (
	// Signature is all that a member declares: its modifiers, parameters, types, attributes and
	// docblock, what a class is built on, and the whole of a property without hooks, a constant or
	// an enum case.
	Signature Parts = 1 << iota
	// Body is of the code of a function, a method, the hooks of a property or a file.
	Body
	// Name is of a member that was given another name.
	Name
	// Place is of a member that lies in another file or class.
	Place
)

const (
	textSignature = "signature"
	textBody      = "body"
	textName      = "name"
	textPlace     = "place"
	partSeparator = ", "
)

var partTexts = [...]string{textSignature, textBody, textName, textPlace}

func (p Parts) String() string {
	var texts []string
	for i, text := range partTexts {
		if p&(1<<i) != 0 {
			texts = append(texts, text)
		}
	}
	return strings.Join(texts, partSeparator)
}

// Member is a member in one version, with its place there. The code of a file outside of what it
// declares has no Symbol and the place of the whole file.
type Member struct {
	session.Code
	Span ast.Span
}

// Change is a member that differs. One that was added has no Before and one that was removed no
// After; Parts tells what is another where there are both.
type Change struct {
	Before, After Member
	Parts         Parts
}

func (c Change) Added() bool   { return c.Before == Member{} }
func (c Change) Removed() bool { return c.After == Member{} }

// Now gives the member as it is after the change, or as it was where it was removed.
func (c Change) Now() Member {
	if c.Removed() {
		return c.Before
	}
	return c.After
}

// phpExtensions end the names of files that are PHP whatever their text begins with.
var phpExtensions = [...]string{token.TextSourceExtension, phtmlExtension, includedExtension}

const (
	phtmlExtension    = ".phtml"
	includedExtension = ".inc"
)

const errCompare = "comparing the versions of %s: %w"

// hasCode tells whether a file is one of PHP or of a template language, by its name, or by what its text begins with. One that
// only has PHP somewhere, as a manual or a cache does, is none.
func (f File) hasCode(in plugins.Templates) bool {
	for _, of := range [...]*plugins.Source{f.Before, f.After} {
		if of != nil && (in.Of(of.Path) != nil || slices.Contains(phpExtensions[:], filepath.Ext(of.Path)) || beginsAsPHP(of.Src)) {
			return true
		}
	}
	return false
}

func beginsAsPHP(src string) bool {
	if strings.HasPrefix(src, token.TextShebang) {
		_, src, _ = strings.Cut(src, token.TextNewline)
	}
	return token.HasPrefixFold(src, token.TextOpenTag) || strings.HasPrefix(src, token.TextOpenTagWithEcho)
}

// Of gives the members that differ between the versions of files of PHP or of a template language of
// the project, sorted by where they are now. A member that was removed and one that was added are the
// same with another name or place where nothing else in the files is as alike. Other files are left to
// Configured.
func Of(files []File, in plugins.Templates, version token.Version) ([]Change, error) {
	type side struct {
		pieces []piece
		err    error
	}
	files = slices.DeleteFunc(slices.Clone(files), func(f File) bool { return !f.hasCode(in) })
	read := make([][2]side, len(files))
	parallel.For(len(files), 1, func(int) func(int) {
		return func(i int) {
			for at, of := range [...]*plugins.Source{files[i].Before, files[i].After} {
				if of != nil {
					read[i][at].pieces, read[i][at].err = piecesOf(*of, in, version)
				}
			}
		}
	})
	var m matching
	for i, sides := range read {
		for at, side := range sides {
			if side.err != nil {
				path := files[i].Before
				if at > 0 {
					path = files[i].After
				}
				return nil, fmt.Errorf(errCompare, path.Path, side.err)
			}
		}
		was, is := sides[0].pieces, sides[1].pieces
		if files[i].Before != nil && files[i].After != nil {
			m.pair(&was[0], &is[0])
		}
		m.before, m.after = appendPieces(m.before, was), appendPieces(m.after, is)
	}
	m.match()
	slices.SortFunc(m.changes, func(x, y Change) int { return x.Now().compare(y.Now()) })
	return m.changes, nil
}

func appendPieces(to []*piece, more []piece) []*piece {
	for i := range more {
		to = append(to, &more[i])
	}
	return to
}

func (m Member) compare(other Member) int {
	return cmp.Or(cmp.Compare(m.Path, other.Path), cmp.Compare(m.Span.Start, other.Span.Start), cmp.Compare(m.Symbol.Kind, other.Symbol.Kind), cmp.Compare(m.Symbol.Name, other.Symbol.Name))
}
