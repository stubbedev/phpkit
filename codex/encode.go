package codex

import (
	"fmt"
	"io"
	"reflect"
	"sync"
	"unsafe"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/cache"
	"github.com/stubbedev/phpkit/internal/packed"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	encodingMagic  = "phpcdx\x00\x01"
	encodingFormat = 25
	encodingName   = "codex file"
	// HeadSize is how many bytes an encoded file begins with that are no record of it.
	HeadSize          = int(unsafe.Sizeof(header{}))
	headerSummed      = int(unsafe.Offsetof(header{}.sum))
	errEncoding       = "writing a codex file of %d classes: %w"
	errDecodingHeader = "reading a codex file header: %w"
	errDecodingBody   = "reading %d bytes of a codex file: %w"
	errDecodingPath   = "reading a codex file of %s scanned at another path: %w"
)

var (
	ErrStale   = cache.ErrStale
	ErrCorrupt = cache.ErrCorrupt
)

var fileFormat = cache.Format{Name: encodingName, Magic: encodingMagic, Number: encodingFormat, Schema: sync.OnceValue(func() uint64 {
	return cache.Schema(func(w io.Writer) {
		sep := cache.FieldSep
		fmt.Fprint(w, encodingFormat, sep, HeadSize)
		cache.Layout(w, reflect.TypeFor[header](), reflect.TypeFor[classRecord](), reflect.TypeFor[memberRecord](), reflect.TypeFor[paramRecord](),
			reflect.TypeFor[templateRecord](), reflect.TypeFor[inheritRecord](), reflect.TypeFor[aliasRecord](), reflect.TypeFor[functionAliasRecord](),
			reflect.TypeFor[adaptationRecord](), reflect.TypeFor[attributeRecord](), reflect.TypeFor[assertRecord](), reflect.TypeFor[constantRecord](), reflect.TypeFor[signatureRecord](),
			reflect.TypeFor[issueRecord](), reflect.TypeFor[bodyRecord](), reflect.TypeFor[handedRecord](), reflect.TypeFor[text](), reflect.TypeFor[list](), reflect.TypeFor[ast.Span]())
		types.PackedSchema(w)
		fmt.Fprint(w, sep, Impure, sep, AllMethodsImpure, sep, OnlyCalled, sep, ReadsArguments, sep, givesItsObject, sep, PseudoMethod, sep, AssertsIfFalse, sep, InheritSealed, sep, uint32(handedStored),
			sep, symbols.Enum, sep, symbols.Case, sep, symbols.Private, sep, symbols.Optional)
	})
})}

type layout struct {
	classes     uint32
	members     uint32
	params      uint32
	templates   uint32
	inherits    uint32
	aliases     uint32
	adaptations uint32
	attributes  uint32
	asserts     uint32
	functions   uint32
	constants   uint32
	issues      uint32
	names       uint32
	handed      uint32
	ids         uint32
	signatures  uint32
	bodies      uint32
	bodyNames   uint32
	text        uint32
	strictTypes uint32
	fnAliases   uint32
	unsetNames  uint32
	movedNames  uint32
	usedTraits  uint32
	_           uint32
	scope       fileScope
	arena       types.Packed
}

type header struct {
	cache.Header
	layout
	path uint64
	body uint32
	sum  uint32
}

func (h *header) bytes() []byte { return memory.BorrowValueBytes(h) }

func (h *header) checksum() uint32 {
	return cache.Checksum(h.bytes()[:headerSummed])
}

func (h *header) intact() bool { return h.sum == h.checksum() }

func layoutOf(r *records, text int, arena *types.Arena) layout {
	return layout{
		classes:     uint32(len(r.classes)),
		members:     uint32(len(r.members)),
		params:      uint32(len(r.params)),
		templates:   uint32(len(r.templates)),
		inherits:    uint32(len(r.inherits)),
		aliases:     uint32(len(r.aliases)),
		adaptations: uint32(len(r.adaptations)),
		attributes:  uint32(len(r.attributes)),
		asserts:     uint32(len(r.asserts)),
		functions:   uint32(len(r.functions)),
		constants:   uint32(len(r.constants)),
		issues:      uint32(len(r.issues)),
		names:       uint32(len(r.names)),
		handed:      uint32(len(r.handed)),
		ids:         uint32(len(r.ids)),
		signatures:  uint32(len(r.signatures)),
		bodies:      uint32(len(r.bodies)),
		bodyNames:   uint32(len(r.bodyNames)),
		text:        uint32(text),
		strictTypes: strictTypesWord(r.strictTypes),
		fnAliases:   uint32(len(r.fnAliases)),
		unsetNames:  r.unsetNames,
		movedNames:  r.movedNames,
		usedTraits:  usedTraits(r.classes),
		scope:       r.scope,
		arena:       arena.Packed(),
	}
}

func usedTraits(classes []classRecord) (n uint32) {
	for i := range classes {
		n += classes[i].traits.count
	}
	return n
}

func strictTypesWord(strict bool) uint32 {
	if strict {
		return 1
	}
	return 0
}

func (l layout) size() int {
	return packed.Size[classRecord](l.classes) + packed.Size[memberRecord](l.members) + packed.Size[paramRecord](l.params) +
		packed.Size[templateRecord](l.templates) + packed.Size[inheritRecord](l.inherits) + packed.Size[aliasRecord](l.aliases) +
		packed.Size[adaptationRecord](l.adaptations) + packed.Size[attributeRecord](l.attributes) + packed.Size[assertRecord](l.asserts) + packed.Size[memberRecord](l.functions) +
		packed.Size[constantRecord](l.constants) + packed.Size[issueRecord](l.issues) + packed.Size[text](l.names) + packed.Size[handedRecord](l.handed) +
		packed.Size[types.ID](l.ids) + packed.Size[signatureRecord](l.signatures) + packed.Size[bodyRecord](l.bodies) + packed.Size[bodyName](l.bodyNames) + packed.Size[functionAliasRecord](l.fnAliases) + l.arena.WordSize() + int(l.text) + int(l.arena.Text)
}

func pack(r *records, text []byte, arena *types.Arena, body []byte) {
	nodes, lists, arenaText := arena.Sections()
	at := 0
	for _, s := range [...][]byte{
		memory.BorrowBytes(r.classes), memory.BorrowBytes(r.members), memory.BorrowBytes(r.params), memory.BorrowBytes(r.functions),
		memory.BorrowBytes(r.signatures), memory.BorrowBytes(r.bodies), memory.BorrowBytes(r.templates),
		memory.BorrowBytes(r.inherits), memory.BorrowBytes(r.aliases), memory.BorrowBytes(r.adaptations), memory.BorrowBytes(r.attributes), memory.BorrowBytes(r.asserts),
		memory.BorrowBytes(r.constants), memory.BorrowBytes(r.issues), memory.BorrowBytes(r.names), memory.BorrowBytes(r.handed),
		memory.BorrowBytes(r.ids), memory.BorrowBytes(r.bodyNames), memory.BorrowBytes(r.fnAliases), nodes, lists, text, arenaText,
	} {
		at += copy(body[at:], s)
	}
}

func unpacked(l layout, body []byte, path string, version token.Version, mode lexer.Mode) *File {
	f := new(File)
	f.unpack(l, body, path, version, mode)
	return f
}

func (f *File) unpack(l layout, body []byte, path string, version token.Version, mode lexer.Mode) {
	*f = File{body: body, path: path, version: version, mode: mode}
	f.strictTypes, f.unsetNames, f.movedNames, f.usedTraits, f.scope = l.strictTypes != 0, l.unsetNames, l.movedNames, l.usedTraits, l.scope
	rest := packed.Cut(&f.classes, body, l.classes)
	rest = packed.Cut(&f.members, rest, l.members)
	rest = packed.Cut(&f.params, rest, l.params)
	rest = packed.Cut(&f.functions, rest, l.functions)
	rest = packed.Cut(&f.signatures, rest, l.signatures)
	rest = packed.Cut(&f.bodies, rest, l.bodies)
	at := uint32(len(body) - len(rest))
	f.sections = sections{
		templates:   sectionAt[templateRecord](&at, l.templates),
		inherits:    sectionAt[inheritRecord](&at, l.inherits),
		aliases:     sectionAt[aliasRecord](&at, l.aliases),
		adaptations: sectionAt[adaptationRecord](&at, l.adaptations),
		attributes:  sectionAt[attributeRecord](&at, l.attributes),
		asserts:     sectionAt[assertRecord](&at, l.asserts),
		constants:   sectionAt[constantRecord](&at, l.constants),
		issues:      sectionAt[issueRecord](&at, l.issues),
		names:       sectionAt[text](&at, l.names),
		handed:      sectionAt[handedRecord](&at, l.handed),
		ids:         sectionAt[types.ID](&at, l.ids),
		bodyNames:   sectionAt[bodyName](&at, l.bodyNames),
		fnAliases:   sectionAt[functionAliasRecord](&at, l.fnAliases),
	}
	rest = body[at:]
	text := rest[l.arena.WordSize():]
	f.arena.Unpack(l.arena, rest, text[l.text:])
	f.text = packed.Text(text[:l.text])
}

// EncodedSize is how many bytes Encode writes.
func (f *File) EncodedSize() int { return HeadSize + f.BodySize() }

// BodySize is how many bytes EncodeBody writes.
func (f *File) BodySize() int { return len(f.body) }

// Encode writes the file for Decode, stamped with the source it was made from.
func (f *File) Encode(w io.Writer, src lexer.Stamp) error {
	h := f.header(src)
	h.body = cache.Checksum(f.body)
	if err := f.encodeHead(w, h); err != nil {
		return err
	}
	return f.EncodeBody(w)
}

func (f *File) header(src lexer.Stamp) header {
	records := f.records()
	return header{
		Header: fileFormat.Header(cache.Source{Stamp: src, Version: f.version, Mode: f.mode}),
		layout: layoutOf(&records, len(f.text), &f.arena),
		path:   lexer.StampOf(f.path).Hash,
	}
}

func (f *File) encodeHead(w io.Writer, h header) error {
	h.sum = h.checksum()
	if _, err := w.Write(h.bytes()); err != nil {
		return fmt.Errorf(errEncoding, len(f.classes), err)
	}
	return nil
}

// EncodeHead writes the HeadSize bytes that DecodeTrusted looks at, apart from the rest, which EncodeBody writes. The heads of
// many files can so be next to each other.
func (f *File) EncodeHead(w io.Writer) error { return f.encodeHead(w, f.header(lexer.Stamp{})) }

// EncodeBody writes the records and the texts of the file.
func (f *File) EncodeBody(w io.Writer) error {
	if _, err := w.Write(f.body); err != nil {
		return fmt.Errorf(errEncoding, len(f.classes), err)
	}
	return nil
}

// Decode reads what File.Encode wrote, and fails when it was made from another source or
// version.
func Decode(r io.Reader, path string, src lexer.Stamp, version token.Version, mode lexer.Mode) (*File, error) {
	var h header
	if err := cache.ReadFull(r, h.bytes()); err != nil {
		return nil, fmt.Errorf(errDecodingHeader, err)
	}
	if err := h.check(path, src, version, mode); err != nil {
		return nil, err
	}
	body := packed.Block(h.size())
	if err := cache.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf(errDecodingBody, len(body), err)
	}
	return h.file(body, path)
}

// DecodeBorrowed decodes like Decode and reads the records in place instead of
// copying them. The file and everything taken from it, its strings included,
// refer to data, which has to start at a multiple of 4 bytes and may be read-only.
// It must not change or be unmapped while any of that is in use.
func DecodeBorrowed(data []byte, path string, src lexer.Stamp, version token.Version, mode lexer.Mode) (*File, error) {
	var h header
	if copy(h.bytes(), data) < HeadSize {
		return nil, fmt.Errorf(errDecodingHeader, ErrCorrupt)
	}
	body, err := h.lent(data[HeadSize:], path, src, version, mode)
	if err != nil {
		return nil, err
	}
	return h.file(body, path)
}

// DecodeTrusted decodes into f like DecodeBorrowed what EncodeHead and EncodeBody wrote, and leaves it to the caller to know that
// this is as it was written: only the head is looked at, where it is, so that it has to start at a multiple of 8 bytes. It
// takes no memory.
func (f *File) DecodeTrusted(head, body []byte, path string, version token.Version, mode lexer.Mode) error {
	h, err := cache.LentHeader[header](head)
	if err != nil {
		return fmt.Errorf(errDecodingHeader, err)
	}
	if body, err = h.lent(body, path, lexer.Stamp{}, version, mode); err != nil {
		return err
	}
	f.unpack(h.layout, body, path, h.Version(), h.Mode())
	return nil
}

func (h *header) lent(data []byte, path string, src lexer.Stamp, version token.Version, mode lexer.Mode) ([]byte, error) {
	if err := h.check(path, src, version, mode); err != nil {
		return nil, err
	}
	body, err := cache.Lent(data, h.size())
	if err != nil {
		return nil, fmt.Errorf(errDecodingBody, h.size(), err)
	}
	return body, nil
}

func (h *header) check(path string, src lexer.Stamp, version token.Version, mode lexer.Mode) error {
	if err := h.Check(fileFormat, cache.Source{Stamp: src, Version: version, Mode: mode}, h.intact); err != nil {
		return err
	}
	if h.path != lexer.StampOf(path).Hash {
		return fmt.Errorf(errDecodingPath, path, ErrStale)
	}
	return nil
}

func (h *header) file(body []byte, path string) (*File, error) {
	if cache.Checksum(body) != h.body {
		return nil, cache.ErrBodyChecksum
	}
	return unpacked(h.layout, body, path, h.Version(), h.Mode()), nil
}
