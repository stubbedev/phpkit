package session

import (
	"iter"
	"slices"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/lexer"
)

// batches are the codes that one place leads to at once, each list of them once, as a framework runs the same for each use of
// a model and each object that it makes.
type batches struct {
	codes []uint32
	// ends tells where each batch ends in the codes.
	ends []uint32
	// known finds a batch by its sum. Of several with one sum it has one.
	known map[uint64]uint32
}

func (b *batches) len() int { return len(b.ends) }

func (b *batches) of(number uint32) []uint32 {
	from := uint32(0)
	if number > 0 {
		from = b.ends[number-1]
	}
	return b.codes[from:b.ends[number]]
}

func batchSum(codes []uint32) uint64 {
	return lexer.StampOf(memory.BorrowString(memory.BorrowBytes(codes))).Hash
}

func (b *batches) number(codes []uint32) uint32 {
	if b.known == nil {
		b.known = make(map[uint64]uint32, b.len())
		for i := range uint32(b.len()) {
			b.known[batchSum(b.of(i))] = i
		}
	}
	sum := batchSum(codes)
	if number, known := b.known[sum]; known && slices.Equal(b.of(number), codes) {
		return number
	}
	number := uint32(b.len())
	b.codes = append(b.codes, codes...)
	b.ends = append(b.ends, uint32(len(b.codes)))
	b.known[sum] = number
	return number
}

// batching puts edges that follow each other and differ only in the code that they lead to into one.
type batching struct {
	g     *graphEdges
	first packedEdge
	to    []uint32
}

func (b *batching) add(e packedEdge) {
	if len(b.to) > 0 {
		same := e
		same.to = b.first.to
		if same == b.first && e.end == endCode {
			b.to = append(b.to, e.to)
			return
		}
		b.end()
	}
	b.first, b.to = e, append(b.to, e.to)
}

func (b *batching) end() {
	if len(b.to) == 0 {
		return
	}
	if len(b.to) > 1 {
		b.first.end, b.first.to = endBatch, b.g.batches.number(b.to)
	}
	b.g.edges.add(b.first)
	b.to = b.to[:0]
}

// codesOf gives the code that an edge surely leads to, which is none for one of a fan or an open one.
func (g *graphEdges) codesOf(e packedEdge) iter.Seq[uint32] {
	return func(yield func(uint32) bool) {
		switch e.end {
		case endCode:
			yield(e.to)
		case endBatch:
			slices.Values(g.batches.of(e.to))(yield)
		}
	}
}
