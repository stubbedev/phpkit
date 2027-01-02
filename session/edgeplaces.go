package session

import (
	"iter"
	"math"

	"github.com/stubbedev/phpkit/ast"
)

// edgePlace is a place in the code that a list of foundEdges is of, with the number of the code that edges lead to from there.
type edgePlace struct {
	list, to uint32
	at       ast.Span
}

// toFan stands for the code that fans lead to, which are many.
const toFan = math.MaxUint32

func (p edgePlace) ofFans() edgePlace {
	p.to = toFan
	return p
}

// edgePlaces finds the edges of each place, as code may have tens of thousands.
type edgePlaces struct {
	// last has one more than the number of the last entry of a place.
	last    map[edgePlace]uint32
	entries []edgeEntry
}

// edgeEntry is the place of an edge in its list, with one more than the number of the entry before it of the same place.
type edgeEntry struct{ edge, before uint32 }

func (p *edgePlaces) reset() {
	clear(p.last)
	p.entries = p.entries[:0]
}

// at gives where the edges of a place are in their list, the last one first.
func (p *edgePlaces) at(place edgePlace) iter.Seq[int] {
	return func(yield func(int) bool) {
		for next := p.last[place]; next != 0; next = p.entries[next-1].before {
			if !yield(int(p.entries[next-1].edge)) {
				return
			}
		}
	}
}

func (p *edgePlaces) add(place edgePlace, edge int) {
	p.entries = append(p.entries, edgeEntry{uint32(edge), p.last[place]})
	p.last[place] = uint32(len(p.entries))
}

func (p *edgePlaces) forget(place edgePlace) { delete(p.last, place) }

// placed gives the places with all edges that were found from some code, and the number of their list.
func (f *foundEdges) placed(of Symbol) (*edgePlaces, uint32) {
	list := f.from(of)
	number := uint32(f.at[of])
	for i, e := range list.edges[list.placed:] {
		switch e.end {
		case endCode:
			f.places.add(edgePlace{number, e.to, e.at}, list.placed+i)
		case endFan:
			f.places.add(edgePlace{number, toFan, e.at}, list.placed+i)
		}
	}
	list.placed = len(list.edges)
	return &f.places, number
}
