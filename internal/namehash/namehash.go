// Package namehash hashes names in a way that is the same in every process, so that a table of them can be stored.
package namehash

import (
	"encoding/binary"

	"github.com/stubbedev/phpkit/token"
)

const (
	// Factor spreads the bits of a number over those of its product with it.
	Factor        = 0x9e3779b97f4a7c15
	fold          = 32
	wordBytes     = 8
	byteBits      = 8
	anyCaseOfByte = token.CharLowerA - token.CharUpperA
	anyCase       = anyCaseOfByte * (1<<(wordBytes*byteBits) - 1) / (1<<byteBits - 1)
)

// Of hashes a name eight bytes at a time, of which the last may be read twice. Names that
// differ in case have the same hash, and so have some others that differ in a bit of what is no
// letter.
func Of(seed uint32, name string) uint32 {
	h := (uint64(seed)<<fold | uint64(len(name))) * Factor
	n := len(name)
	switch {
	case n > wordBytes:
		for at := 0; at < n-wordBytes; at += wordBytes {
			h = Mixed(h ^ (binary.LittleEndian.Uint64([]byte(name[at:at+wordBytes])) | anyCase))
		}
		h ^= binary.LittleEndian.Uint64([]byte(name[n-wordBytes:])) | anyCase
	case n >= wordBytes/2:
		first, last := binary.LittleEndian.Uint32([]byte(name[:wordBytes/2])), binary.LittleEndian.Uint32([]byte(name[n-wordBytes/2:]))
		h ^= uint64(first)<<fold | uint64(last) | anyCase
	case n > 0:
		h ^= uint64(name[0])<<(2*byteBits) | uint64(name[n/2])<<byteBits | uint64(name[n-1]) | anyCase
	}
	return uint32(Mixed(h) >> fold)
}

// Mixed spreads the bits of a number over all of it.
func Mixed(h uint64) uint64 {
	h *= Factor
	return h ^ h>>fold
}
