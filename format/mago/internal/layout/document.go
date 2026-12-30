// Package layout breaks what is to be printed into lines of a width. It works as the printer of mago
// 1.74.0 does, whose licence is in LICENSE.mago of the package mago.
package layout

import (
	"slices"

	"github.com/stubbedev/phpkit/token"
)

// Doc is a piece of what is printed, by its place in a Builder.
type Doc uint32

// The pieces that are the same for all.
const (
	Empty Doc = iota
	// Line is a space, or the end of a line in a group that breaks.
	Line
	// SoftLine is nothing, or the end of a line in a group that breaks.
	SoftLine
	HardLine
	// LiteralLine is the end of a line of which the next has no indent.
	LiteralLine
	Space
	// SoftSpace is a space unless one is there already.
	SoftSpace
	// BreakParent breaks the groups that it is in.
	BreakParent
	// SuffixBoundary puts what is held back by LineSuffix here, with a space after it.
	SuffixBoundary
	// SuffixBreak puts what is held back by LineSuffix here, on a line that ends.
	SuffixBreak
	TrimWhitespace
	TrimNewlines
	// DoNotTrim keeps the next trim from doing anything.
	DoNotTrim
	// CommaLine is a comma with a Line, CommaHardLine one with a HardLine.
	CommaLine
	CommaHardLine
	// BrokenLiteralLine is a LiteralLine that breaks the groups that it is in.
	BrokenLiteralLine
	comma
	numFixed
)

type kind uint8

const (
	kindText kind = iota
	kindSequence
	kindIndent
	kindIndentIfBreak
	kindGroup
	kindLine
	kindLineSuffix
	kindSuffixBoundary
	kindSuffixBreak
	kindIfBreak
	kindBreakParent
	kindAlign
	kindTrim
	kindDoNotTrim
	kindSpace
	kindColumn
)

// BreakMode tells when a group breaks.
type BreakMode uint8

const (
	// Auto breaks a group that does not fit on the line.
	Auto BreakMode = iota
	// Force breaks a group, and the groups that it is in.
	Force
	// Preserve breaks a group, and not those that it is in.
	Preserve
)

type flag uint8

const (
	hard flag = 1 << iota
	soft
	literal
	plain
	adjacent
	settled
)

// GroupID names a group, so that others can go by whether it breaks. The zero value names none.
type GroupID uint32

// record is a Doc. Its content is from first in the list of all contents. A group has its states behind
// its content, a text and an Align their text at the index text.
type record struct {
	kind         kind
	mode         BreakMode
	flags        flag
	index        uint8
	shift        uint8
	gutter       uint8
	first, count uint32
	states       uint32
	text         uint32
	id           GroupID
}

// AnchorIndex is the index of a Column that is not padded, and only has to be on the line of its row.
const AnchorIndex = 255

// Column is a point at which the lines of a table are aligned.
type Column struct {
	Table GroupID
	// Index is 0 at the start of a row, and counts its points from there.
	Index uint8
	// Shift is the width of the text between the point and the position to align.
	Shift uint8
	// Gutter is what is kept between the widest row and the aligned position.
	Gutter uint8
	// Adjacent aligns a row only with that on the line above it.
	Adjacent bool
}

// Group is what goes on one line when it fits.
type Group struct {
	Mode BreakMode
	ID   GroupID
	// States are the ways to print the group, of which the first that fits is taken, or else the last.
	States []Doc
}

const listChunk = 1 << 10

// Builder makes documents. Reset makes it ready for another one.
type Builder struct {
	records  []record
	contents []Doc
	texts    []string
	groups   GroupID
	lists    [][]Doc
	list     int
}

func NewBuilder() *Builder {
	b := &Builder{records: make([]record, 0, numFixed), texts: []string{token.TextNone, textComma}}
	b.records = append(b.records,
		record{kind: kindText, flags: plain},
		record{kind: kindLine},
		record{kind: kindLine, flags: soft},
		record{kind: kindLine, flags: hard},
		record{kind: kindLine, flags: hard | literal},
		record{kind: kindSpace},
		record{kind: kindSpace, flags: soft},
		record{kind: kindBreakParent},
		record{kind: kindSuffixBoundary},
		record{kind: kindSuffixBreak},
		record{kind: kindTrim},
		record{kind: kindTrim, flags: hard},
		record{kind: kindDoNotTrim},
	)
	b.Sequence(comma, Line)
	b.Sequence(comma, HardLine)
	b.Sequence(LiteralLine, BreakParent)
	b.records = append(b.records, record{kind: kindText, flags: plain, text: 1, count: 1})
	return b
}

const (
	fixedTexts    = 2
	fixedContents = 6
)

// Reset forgets all documents but the fixed ones, and keeps the memory.
func (b *Builder) Reset() {
	clear(b.texts[fixedTexts:])
	b.records, b.contents, b.texts = b.records[:numFixed], b.contents[:fixedContents], b.texts[:fixedTexts]
	b.groups, b.list = 0, 0
	for i := range b.lists {
		b.lists[i] = b.lists[i][:0]
	}
}

// NextID gives a name for a group.
func (b *Builder) NextID() GroupID {
	b.groups++
	return b.groups
}

// List gives an empty list with room for some documents, which is good until Reset.
func (b *Builder) List(room int) []Doc {
	if room > listChunk {
		return make([]Doc, 0, room)
	}
	if b.list < len(b.lists) && len(b.lists[b.list])+room > listChunk {
		b.list++
	}
	if b.list == len(b.lists) {
		b.lists = append(b.lists, make([]Doc, 0, listChunk))
	}
	from := len(b.lists[b.list])
	b.lists[b.list] = b.lists[b.list][:from+room]
	return b.lists[b.list][from : from : from+room]
}

func (b *Builder) add(r record) Doc {
	b.records = append(b.records, r)
	return Doc(len(b.records) - 1)
}

func (b *Builder) with(r record, docs []Doc) Doc {
	r.first, r.count = uint32(len(b.contents)), uint32(len(docs))
	b.contents = append(b.contents, docs...)
	return b.add(r)
}

func (b *Builder) addText(text string) uint32 {
	b.texts = append(b.texts, text)
	return uint32(len(b.texts) - 1)
}

// Text is a text as it is, which may have several lines.
func (b *Builder) Text(text string) Doc {
	if text == token.TextNone {
		return Empty
	}
	r := record{kind: kindText, text: b.addText(text), count: uint32(len(text))}
	if isPlain(text) {
		r.flags = plain
	}
	return b.add(r)
}

// Sequence has documents one after another.
func (b *Builder) Sequence(docs ...Doc) Doc {
	return b.with(record{kind: kindSequence}, docs)
}

func (b *Builder) Indent(docs ...Doc) Doc {
	return b.with(record{kind: kindIndent}, docs)
}

// IndentIfBreak has an indent when the group with a name breaks.
func (b *Builder) IndentIfBreak(id GroupID, docs ...Doc) Doc {
	return b.with(record{kind: kindIndentIfBreak, id: id}, docs)
}

// Align starts each line after its first with a text in place of the indent.
func (b *Builder) Align(text string, docs ...Doc) Doc {
	return b.with(record{kind: kindAlign, text: b.addText(text)}, docs)
}

func (b *Builder) Group(docs ...Doc) Doc {
	return b.with(record{kind: kindGroup}, docs)
}

func (b *Builder) GroupOf(g Group, docs ...Doc) Doc {
	at := b.with(record{kind: kindGroup, mode: g.Mode, id: g.ID, states: uint32(len(g.States))}, docs)
	b.contents = append(b.contents, g.States...)
	return at
}

// LineSuffix holds documents back until the line ends.
func (b *Builder) LineSuffix(docs ...Doc) Doc {
	return b.with(record{kind: kindLineSuffix}, docs)
}

// IfBreak is one document when the group that it is in breaks, and another when not.
func (b *Builder) IfBreak(broken, flat Doc) Doc {
	return b.IfBreakOf(0, broken, flat)
}

// IfBreakOf goes by the group with a name.
func (b *Builder) IfBreakOf(id GroupID, broken, flat Doc) Doc {
	return b.with(record{kind: kindIfBreak, id: id}, []Doc{broken, flat})
}

func (b *Builder) Column(c Column) Doc {
	r := record{kind: kindColumn, id: c.Table, index: c.Index, shift: c.Shift, gutter: c.Gutter}
	if c.Adjacent {
		r.flags = adjacent
	}
	return b.add(r)
}

// Join has a document between each two others.
func (b *Builder) Join(separator Doc, docs ...Doc) Doc {
	joined := b.List(2 * len(docs))
	for i, d := range docs {
		if i > 0 {
			joined = append(joined, separator)
		}
		joined = append(joined, d)
	}
	return b.Sequence(joined...)
}

// Clone gives a document that is laid out by itself. The same one may not be printed twice, for whether
// its groups break is kept in them.
func (b *Builder) Clone(d Doc) Doc {
	r := b.records[d]
	n := r.count + r.states
	if d < numFixed || r.kind == kindText || n == 0 {
		return d
	}
	docs := slices.Clone(b.contents[r.first : r.first+n])
	for i, c := range docs {
		docs[i] = b.Clone(c)
	}
	r.first = uint32(len(b.contents))
	r.flags &^= settled
	b.contents = append(b.contents, docs...)
	return b.add(r)
}

func (b *Builder) content(d Doc) []Doc {
	r := &b.records[d]
	if r.kind == kindText {
		return nil
	}
	return b.contents[r.first : r.first+r.count]
}

func (b *Builder) states(d Doc) []Doc {
	r := &b.records[d]
	return b.contents[r.first+r.count : r.first+r.count+r.states]
}

// AsText gives the text of a document that is nothing else.
func (b *Builder) AsText(d Doc) (string, bool) {
	r := &b.records[d]
	return b.texts[r.text], r.kind == kindText
}

// IsGroup tells whether a document is a group.
func (b *Builder) IsGroup(d Doc) bool {
	return b.records[d].kind == kindGroup
}

// IsSequence tells whether a document is a sequence.
func (b *Builder) IsSequence(d Doc) bool {
	return b.records[d].kind == kindSequence
}

// IsIndent tells whether a document is an indent, be it one that goes by a group.
func (b *Builder) IsIndent(d Doc) bool {
	k := b.records[d].kind
	return k == kindIndent || k == kindIndentIfBreak
}

// Contents gives the documents that a sequence, an indent or a group has.
func (b *Builder) Contents(d Doc) []Doc {
	return b.content(d)
}

// CanBreak tells whether a document, or one that it has itself, is the end of a line.
func (b *Builder) CanBreak(d Doc) bool {
	if b.records[d].kind == kindLine {
		return true
	}
	switch b.records[d].kind {
	case kindSequence, kindLineSuffix, kindIndent, kindIndentIfBreak, kindGroup, kindIfBreak:
		return slices.ContainsFunc(b.content(d), func(c Doc) bool { return b.records[c].kind == kindLine })
	default:
		return false
	}
}

// Width gives how many columns a document takes on one line, of which the end of a line in it is one.
func (b *Builder) Width(d Doc) int {
	switch r := &b.records[d]; r.kind {
	case kindText:
		return Width(b.texts[r.text])
	case kindLine:
		return 1
	case kindIfBreak:
		choices := b.content(d)
		return max(b.Width(choices[0]), b.Width(choices[1]))
	case kindSequence, kindGroup, kindIndent, kindIndentIfBreak:
		width := 0
		for _, c := range b.content(d) {
			width += b.Width(c)
		}
		return width
	default:
		return 0
	}
}

// WillBreak tells whether a document has the end of a line however it is laid out.
func (b *Builder) WillBreak(d Doc) bool {
	switch r := &b.records[d]; r.kind {
	case kindBreakParent:
		return true
	case kindLine:
		return r.flags&hard != 0
	case kindGroup:
		return r.mode == Force || slices.ContainsFunc(b.content(d), b.WillBreak)
	case kindIfBreak, kindSequence, kindIndent, kindLineSuffix, kindIndentIfBreak, kindAlign:
		return slices.ContainsFunc(b.content(d), b.WillBreak)
	default:
		return false
	}
}
