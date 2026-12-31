package session

import (
	"fmt"
	"sync"
	"weak"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

// file is an analysed file as the session has it.
type file struct {
	path string
	scan *codex.File
	asks *codex.Asks
	body *body
}

// body is the text of a file. The tree and the names are those that somebody still has, and are read again from the
// text when nobody does.
type body struct {
	src string
	// packed is the text of a file that was not read since its project was reopened. It has src once somebody asks.
	packed packedText
	// broken are the lines of the packed text.
	broken packedLines
	// template tells that the file is in another language than PHP.
	template bool
	in       *templates

	reading sync.Mutex
	tree    weak.Pointer[ast.File]
	names   weak.Pointer[names.Table]
}

// text gives the source of the file.
func (b *body) text() string {
	if len(b.packed.data) == 0 {
		return b.src
	}
	b.reading.Lock()
	defer b.reading.Unlock()
	return b.unpacked()
}

// unpacked is text for who holds reading.
func (b *body) unpacked() string {
	if len(b.packed.data) > 0 && b.src == token.TextNone {
		b.src = b.packed.text()
	}
	return b.src
}

// lines gives where those of the text begin, and leaves that packed.
func (b *body) lines() ast.Lines {
	if len(b.packed.data) == 0 {
		return ast.NewLines(b.src)
	}
	return b.broken.lines()
}

// packedLines are the lines for who stores them.
func (b *body) packedLines() packedLines {
	if len(b.packed.data) == 0 {
		return packLines(b.src)
	}
	return b.broken
}

// read gives the tree and the names, which are the same as those before.
func (f *file) read() (*ast.File, *names.Table) {
	b := f.body
	b.reading.Lock()
	defer b.reading.Unlock()
	tree, resolved, src := b.tree.Value(), b.names.Value(), b.unpacked()
	if tree == nil {
		var err error
		if tree, err = b.in.Parse(f.path, src, b.in.version); err != nil {
			panic(fmt.Errorf(errReadAgain, f.path, err))
		}
		b.tree = weak.Make(tree)
	}
	if resolved == nil {
		resolved = names.Resolve(tree, src)
		b.names = weak.Make(resolved)
	}
	return tree, resolved
}

func (f *file) input() analyzer.Input {
	tree, resolved := f.read()
	return analyzer.Input{Tree: tree, Src: f.body.text(), Names: resolved, Scan: f.scan, Asks: f.asks}
}

func (f *file) opened() *phpfile.File {
	tree, resolved := f.read()
	return phpfile.New(f.path, f.body.text(), tree, resolved)
}
