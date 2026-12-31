package session

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"io"
	"sync"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/ast"
)

// packedText is a text that takes less room, and the length that it had. An empty one has no data.
type packedText struct {
	data   []byte
	length uint32
}

var (
	packers = sync.Pool{New: func() any {
		w, err := flate.NewWriter(io.Discard, flate.BestSpeed)
		if err != nil {
			panic(err)
		}
		return w
	}}
	unpackers = sync.Pool{New: func() any { return flate.NewReader(bytes.NewReader(nil)) }}
)

func pack(text string) packedText {
	if len(text) == 0 {
		return packedText{}
	}
	var out bytes.Buffer
	w := packers.Get().(*flate.Writer)
	defer packers.Put(w)
	w.Reset(&out)
	// A Buffer takes all that is written.
	_, _ = io.WriteString(w, text)
	_ = w.Close()
	return packedText{bytes.Clone(out.Bytes()), uint32(len(text))}
}

// text gives what was packed. Its data is that of a state whose checksum is right, so it can only fail to unpack where
// what this process holds is broken.
func (p packedText) text() string {
	text := make([]byte, p.length)
	p.into(text)
	return memory.BorrowString(text)
}

// lastPart is what the last byte of a varint is below.
const lastPart = 0x80

// packedLines are how long each line of a text is but the last. None are known of a text of one line.
type packedLines []byte

func packLines(text string) packedLines {
	lines := ast.NewLines(text)
	packed := make(packedLines, 0, len(lines))
	for i, start := range lines[1:] {
		packed = binary.AppendUvarint(packed, uint64(start-lines[i]))
	}
	return packed
}

func (p packedLines) lines() ast.Lines {
	count := 1
	for _, part := range p {
		if part < lastPart {
			count++
		}
	}
	lines := make(ast.Lines, 1, count)
	for at := uint32(0); len(p) > 0; {
		length, n := binary.Uvarint(p)
		at, p = at+uint32(length), p[n:]
		lines = append(lines, at)
	}
	return lines
}

func (p packedText) into(text []byte) {
	r := unpackers.Get().(io.Reader)
	defer unpackers.Put(r)
	if err := r.(flate.Resetter).Reset(bytes.NewReader(p.data), nil); err != nil {
		panic(fmt.Errorf(errUnpacking, p.length, err))
	}
	if _, err := io.ReadFull(r, text); err != nil {
		panic(fmt.Errorf(errUnpacking, p.length, err))
	}
}
