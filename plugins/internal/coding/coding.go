// Package coding writes what plugins find in the files of a project, to keep it or to tell whether it is still the same.
package coding

import (
	"bytes"

	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/internal/packed"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/types"
)

// Sum is the phpfile.Sum of a file by all that was found in it, and nothing is how a file is written in which nothing was.
func Sum(found, nothing func(*codec.Codec)) uint64 {
	coded := written(found)
	if bytes.Equal(coded, written(nothing)) {
		return 0
	}
	return phpfile.SumOf(packed.Text(coded))
}

// Tell writes texts that say together what was found.
func Tell(c *codec.Codec, texts ...string) { codec.Texts(c, &texts) }

// Told gives the phpfile.Sum of a file by what was written of it in the order of its code, for who adds that to what other
// files have at once. It has to be a new Writer for each file.
func Told(c *codec.Codec) phpfile.Sum {
	return func() uint64 {
		if len(c.Data()) == 0 {
			return 0
		}
		return phpfile.SumOf(packed.Text(c.Data()))
	}
}

func written(code func(*codec.Codec)) []byte {
	c := codec.Writer()
	code(c)
	return c.Data()
}

// Type codes a type by its place in the arena, where no type has the first.
func Type(c *codec.Codec, arena *types.Arena, t *types.Type) {
	var id types.ID
	if !t.IsNil() {
		id = t.ID()
	}
	if codec.Number(c, &id); id != 0 {
		*t = arena.Type(id)
	}
}

// Arena codes the arena of the types that follow, as none if it is empty.
func Arena(c *codec.Codec, arena *types.Arena) *types.Arena {
	holds := arena != nil && !arena.Empty()
	if c.Flag(&holds); !holds {
		return arena
	}
	var p types.Packed
	var nodes, lists, text []byte
	if arena != nil {
		p = arena.Packed()
		nodes, lists, text = arena.Sections()
	}
	for _, n := range [...]*uint32{&p.Nodes, &p.Lists, &p.Text} {
		codec.Number(c, n)
	}
	if arena != nil {
		c.Raw(nodes)
		c.Raw(lists)
		c.Raw(text)
		return arena
	}
	words, ok := c.Take(p.WordSize())
	if !ok {
		return nil
	}
	text, ok = c.Take(int(p.Text))
	if !ok {
		return nil
	}
	read := &types.Arena{}
	block := packed.Block(len(words))
	copy(block, words)
	read.Unpack(p, block, text)
	return read
}
