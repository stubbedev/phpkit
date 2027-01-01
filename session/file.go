package session

import (
	"fmt"
	"slices"
	"sync"
	"unsafe"
	"weak"

	memory "github.com/stubbedev/memory-go"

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
	asks analyzer.FileAsks
	body *body
}

// body is the text of a file, packed. The text itself, the tree and the names are those that somebody still has, and are
// read again when nobody does.
type body struct {
	packed packedText
	// broken are the lines of the text.
	broken packedLines
	// template tells that the file is in another language than PHP.
	template bool
	in       *templates

	reading sync.Mutex
	src     weak.Pointer[byte]
	tree    weak.Pointer[ast.File]
	names   weak.Pointer[names.Table]
}

func (t *templates) body(src string, template bool) *body {
	return &body{packed: pack(src), broken: packLines(src), template: template, in: t}
}

// text gives the source of the file.
func (b *body) text() string {
	b.reading.Lock()
	defer b.reading.Unlock()
	return b.unpacked()
}

// unpacked is text for who holds reading.
func (b *body) unpacked() string {
	if held, is := b.held(); is {
		return held
	}
	src := b.packed.text()
	b.src = weak.Make(unsafe.StringData(src)) //nolint:gosec // a text that is not empty has data
	return src
}

// held gives the text if somebody has it, or if it is empty, to who holds reading.
func (b *body) held() (string, bool) {
	if b.packed.length == 0 {
		return token.TextNone, true
	}
	held := b.src.Value()
	if held == nil {
		return token.TextNone, false
	}
	return unsafe.String(held, b.packed.length), true //nolint:gosec // it points to a text of that length
}

// into gives the text until the room is used for another one, which it is unpacked into if nobody has it.
func (b *body) into(room *[]byte) string {
	b.reading.Lock()
	held, is := b.held()
	b.reading.Unlock()
	if is {
		return held
	}
	length := int(b.packed.length)
	*room = slices.Grow((*room)[:0], length)[:length]
	b.packed.into(*room)
	return memory.BorrowString(*room)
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
