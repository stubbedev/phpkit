package embedphp

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	sizeTrailer = 4
	copyBuffer  = 32 << 10
	errShort    = "reading %s: %d bytes are no gzip stream"
	errOpenTag  = "reading %s: it does not start with %s"
)

func Read(fsys fs.FS, names ...string) (string, error) {
	files := make([][]byte, len(names))
	size := 0
	for i, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return token.TextNone, hostfs.ReadError(name, err)
		}
		if len(data) < sizeTrailer {
			return token.TextNone, fmt.Errorf(errShort, name, len(data))
		}
		files[i] = data
		size += int(binary.LittleEndian.Uint32(data[len(data)-sizeTrailer:]))
	}
	var out strings.Builder
	out.Grow(size)
	var r gzip.Reader
	buf := make([]byte, copyBuffer)
	for i, data := range files {
		if err := r.Reset(bytes.NewReader(data)); err != nil {
			return token.TextNone, hostfs.ReadError(names[i], err)
		}
		if i > 0 {
			var tag [len(token.TextOpenTag)]byte
			if _, err := io.ReadFull(&r, tag[:]); err != nil {
				return token.TextNone, hostfs.ReadError(names[i], err)
			}
			if string(tag[:]) != token.TextOpenTag {
				return token.TextNone, fmt.Errorf(errOpenTag, names[i], token.TextOpenTag)
			}
		}
		if _, err := io.CopyBuffer(&out, &r, buf); err != nil {
			return token.TextNone, hostfs.ReadError(names[i], err)
		}
	}
	return out.String(), nil
}
