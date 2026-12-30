// Package codecoverage says of a file what php-code-coverage says of it, the library with which
// PHPUnit and Pest measure coverage: which lines are executable, which of them run together,
// which are dead and which are not to be counted.
package codecoverage

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
)

// Release is one of php-code-coverage with rules of its own. Those between two of them have the
// rules of the older one.
type Release uint8

const (
	Release12 Release = iota
	Release14
)

// Line is an executable line.
type Line struct {
	Number uint32
	// Group is the same for the lines that php-code-coverage takes to run together: when one
	// has run, all have.
	Group uint32
}

// File is what is said of a file. Lines count from 1 and are sorted.
type File struct {
	Executable []Line
	// Operators are the executable lines on which something decides what runs. Release12 has none.
	Operators []uint32
	// Dead are the executable lines that no run can reach. Release12 has none.
	Dead []uint32
	// Uncoverable are the lines of declarations that are never counted.
	Uncoverable []uint32
	// Ignored are those that an annotation or an attribute leaves out.
	Ignored []uint32
	// Deprecated are those of what is marked @deprecated, which a project may leave out too.
	Deprecated []uint32
	// Lines is how many the file has, and Comments how many of these have a comment.
	Lines, Comments int
}

type mark uint16

const (
	isOperator mark = 1 << iota
	isUnset
	isDead
	isComment
	isUncoverable
	isIgnored
	isDeprecated
	hasComment
	hasStart
	hasEnd
)

// line is what is known of a line: the comment on it, where the last node on it starts and where
// the first one ends.
type line struct {
	comment             ast.Span
	group               uint32
	rightmost, leftmost uint32
	marks               mark
}

type file struct {
	src     string
	release Release
	tree    *ast.File
	starts  ast.Lines
	tokens  []lexer.Token
	lines   []line
}

// Read gives what a release says of a file.
func Read(tree *ast.File, src string, release Release) File {
	f := &file{src: src, release: release, tree: tree, starts: ast.NewLines(src), tokens: tree.Tokens(nil, src)}
	f.lines = make([]line, len(f.starts)+1)
	(&executables{file: f}).find()
	if release != Release12 {
		f.findDead()
	}
	f.findIgnored(names.Resolve(tree, src))
	return f.said()
}

func (f *file) said() File {
	is := File{Lines: max(strings.Count(f.src, token.TextNewline), strings.Count(f.src, textReturn)) + 1}
	for number := 1; number < len(f.lines); number++ {
		at := &f.lines[number]
		if at.marks&isComment != 0 {
			is.Comments++
		}
		note := func(list []uint32, has bool) []uint32 {
			if has {
				return append(list, uint32(number))
			}
			return list
		}
		is.Uncoverable = note(is.Uncoverable, at.marks&isUncoverable != 0)
		is.Ignored = note(is.Ignored, at.marks&isIgnored != 0)
		is.Deprecated = note(is.Deprecated, at.marks&isDeprecated != 0)
		if at.group == 0 {
			continue
		}
		is.Executable = append(is.Executable, Line{Number: uint32(number), Group: at.group})
		is.Operators = note(is.Operators, at.marks&isOperator != 0 && f.release != Release12)
		is.Dead = note(is.Dead, at.marks&isDead != 0)
	}
	return is
}

func (f *file) lineAt(offset uint32) uint32 {
	at, _ := f.starts.Position(min(offset, uint32(len(f.src))))
	return uint32(at) + 1
}

func (f *file) startLine(span ast.Span) uint32 { return f.lineAt(span.Start) }

func (f *file) endLine(span ast.Span) uint32 { return f.lineAt(span.End) }

func (f *file) mark(from, to uint32, as mark) {
	for number := max(from, 1); number <= to; number++ {
		f.lines[number].marks |= as
	}
}
