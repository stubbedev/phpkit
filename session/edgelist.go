package session

import (
	"iter"
	"runtime"
	"slices"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/internal/offheap"
)

// edgeList holds edges by their number in runs, so that it grows without being copied and shares what another list or a
// stored state has.
type edgeList struct {
	runs []edgeRun
	// pages are the runs that the first edge of each page is in.
	pages []uint32
	count edgeID
	// spare is what is left of the block of the last run that was added to, once another one follows it.
	spare edgeRun
	// open tells whether the last run may be added to.
	open bool
}

// edgeRun are edges that follow each other in a block of off-heap memory, which goes with the last run that has it, or in
// memory that is held elsewhere.
type edgeRun struct {
	first edgeID
	edges []packedEdge
	block *memory.Owned[memory.Slice[packedEdge]]
}

const (
	edgesPerPage     = 1 << 12
	leastEdgesInRun  = 1 << 6
	mostEdgesInBlock = 1 << 14
	// sharedEdges is how many edges have to follow each other for a list to share them. Fewer are copied, as a block goes
	// only as a whole.
	sharedEdges = mostEdgesInBlock / 2
)

func (l *edgeList) runOf(id edgeID) *edgeRun {
	in := l.pages[id/edgesPerPage]
	for int(in)+1 < len(l.runs) && l.runs[in+1].first <= id {
		in++
	}
	return &l.runs[in]
}

func (l *edgeList) at(id edgeID) packedEdge {
	run := l.runOf(id)
	e := run.edges[id-run.first]
	runtime.KeepAlive(run.block)
	return e
}

func (l *edgeList) add(e packedEdge) {
	if l.open && len(l.runs[len(l.runs)-1].edges) == cap(l.runs[len(l.runs)-1].edges) {
		l.open = false
	}
	if !l.open {
		if cap(l.spare.edges) == 0 {
			l.spare = newBlock(int(min(max(l.count, leastEdgesInRun), mostEdgesInBlock)))
		}
		l.spare.first = l.count
		l.runs, l.spare, l.open = append(l.runs, l.spare), edgeRun{}, true
	}
	run := &l.runs[len(l.runs)-1]
	run.edges = append(run.edges, e)
	l.count++
	l.page()
}

func newBlock(edges int) edgeRun {
	mem, err := memory.MakeSliceUninit[packedEdge](&offheap.Allocator, edges)
	if err != nil {
		panic(err)
	}
	return edgeRun{edges: mem.Elems()[:0], block: memory.Own(&offheap.Allocator, mem)}
}

// page notes the last run as that of the pages that begin in it.
func (l *edgeList) page() {
	for edgeID(len(l.pages))*edgesPerPage < l.count {
		l.pages = append(l.pages, uint32(len(l.runs)-1))
	}
}

// share adds edges that another list has as well.
func (l *edgeList) share(run edgeRun) {
	if len(run.edges) == 0 {
		return
	}
	if l.open {
		last := &l.runs[len(l.runs)-1]
		l.spare = edgeRun{edges: last.edges[len(last.edges):], block: last.block}
		last.edges, l.open = slices.Clip(last.edges), false
	}
	run.first = l.count
	run.edges = slices.Clip(run.edges)
	l.runs, l.count = append(l.runs, run), l.count+edgeID(len(run.edges))
	l.page()
}

// parts gives the edges by the run that they are in, of those between two numbers.
func (l *edgeList) parts(first, end edgeID) iter.Seq[edgeRun] {
	return func(yield func(edgeRun) bool) {
		for first < end {
			run := *l.runOf(first)
			from, to := first-run.first, min(end-run.first, edgeID(len(run.edges)))
			first = run.first + to
			run.edges = run.edges[from:to]
			if !yield(run) {
				return
			}
			runtime.KeepAlive(run.block)
		}
	}
}

func (l *edgeList) all() iter.Seq2[edgeID, packedEdge] {
	return func(yield func(edgeID, packedEdge) bool) {
		for _, run := range l.runs {
			for i, e := range run.edges {
				if !yield(run.first+edgeID(i), e) {
					return
				}
			}
			runtime.KeepAlive(run.block)
		}
	}
}

// arranging puts the edges of a list in another order, in which many stay behind each other.
type arranging struct {
	from       *edgeList
	to         edgeList
	first, end edgeID
}

func newArranging(from *edgeList) *arranging { return &arranging{from: from} }

// take has some edges follow those before, and gives their numbers.
func (a *arranging) take(r edgeRange) edgeRange {
	if r.first != a.end {
		a.put()
		a.first, a.end = r.first, r.first
	}
	count := r.end - r.first
	r.first = a.to.count + a.end - a.first
	a.end += count
	r.end = r.first + count
	return r
}

func (a *arranging) put() {
	shares := a.end-a.first >= sharedEdges
	for part := range a.from.parts(a.first, a.end) {
		if shares {
			a.to.share(part)
			continue
		}
		for _, e := range part.edges {
			a.to.add(e)
		}
	}
}

func (a *arranging) done() edgeList {
	a.put()
	return a.to
}
