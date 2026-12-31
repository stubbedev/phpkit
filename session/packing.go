package session

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"sync"

	memory "github.com/stubbedev/memory-go"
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
	r := unpackers.Get().(io.Reader)
	defer unpackers.Put(r)
	text := make([]byte, p.length)
	if err := r.(flate.Resetter).Reset(bytes.NewReader(p.data), nil); err != nil {
		panic(fmt.Errorf(errUnpacking, p.length, err))
	}
	if _, err := io.ReadFull(r, text); err != nil {
		panic(fmt.Errorf(errUnpacking, p.length, err))
	}
	return memory.BorrowString(text)
}
