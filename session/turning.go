package session

import (
	"cmp"
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/token"
)

// inwardEdges are the edges of all files by what they lead to, and what a framework runs by itself.
type inwardEdges struct {
	itself map[uint32][]packedEdge
	// direct are the edges to each code, and fanned what it is of the fans that are used.
	direct grouped[edgeID]
	fanned grouped[fanMember]
	// fans are the uses of each fan.
	fans grouped[edgeID]
	// batched are the batches that each code is in, and batches the edges of each.
	batched grouped[uint32]
	batches grouped[edgeID]
	openEdges
	// since is what became of the edges after all of them were turned, or nil where nothing did.
	since *edgesSince
}

// openEdges are the uses of what is not all known. Those that may be of a member of one name are in named, by the name in
// lower case, and the others in unnamed, by their places in open.
type openEdges struct {
	open    []edgeID
	named   map[string][]uint32
	unnamed []openUses
}

// fanMember is a place among the members of the fan of a number.
type fanMember struct{ fan, at uint32 }

// openUses are the uses that say the same.
type openUses struct {
	use analyzer.Use
	in  []uint32
}

// edgesSince are the edges of the files that were read again since all were turned, and which of the others are gone.
type edgesSince struct {
	gone   []edgeRange
	direct map[uint32][]edgeID
	fans   map[uint32][]edgeID
	// fanned has the fans that nothing used before.
	fanned map[uint32][]fanMember
	// batched has the batches that nothing used before.
	batched map[uint32][]uint32
	batches map[uint32][]edgeID
	openEdges
}

// turned are the edges by what they lead to as they were when all of them were turned, so that not all have to be once
// some files are read again.
type turned struct {
	edges *inwardEdges
	count edgeID
	// gone are those of them that were of a file that was read again or is no longer there, and read the files that have
	// others since.
	gone []edgeRange
	read map[string]struct{}
	// itself tells that what a framework runs by itself may be something else.
	itself bool
}

const (
	// turnedPart is the part of all edges that may be other ones before all are turned again, and leastTurned how many
	// may be in any case.
	turnedPart  = 8
	leastTurned = 1 << 12
)

func (t *turned) few(count edgeID) bool {
	others := count - t.count
	for _, r := range t.gone {
		others += r.end - r.first
	}
	return t.edges != nil && others <= max(t.count/turnedPart, leastTurned)
}

// drop takes the edges of a file out of those of files or triggered.
func (g *graphEdges) drop(of map[string][]edgeRange, path string) {
	for _, r := range of[path] {
		if r.first < g.turned.count {
			g.turned.gone = append(g.turned.gone, r)
		}
	}
	delete(of, path)
}

// disown takes out what a framework runs by itself as a file says.
func (g *graphEdges) disown(path string) {
	if _, owns := g.own[path]; owns {
		g.turned.itself = true
		delete(g.own, path)
	}
}

// turn finds the edges by what they lead to, in the order of the files that are given.
func (g *graphEdges) turn(paths []string) *inwardEdges {
	in := &inwardEdges{
		itself: g.itselfOf(paths), direct: groups[edgeID](g.codes.len()), fanned: groups[fanMember](g.codes.len()), fans: groups[edgeID](len(g.fans.all)),
		batched: groups[uint32](g.codes.len()), batches: groups[edgeID](g.batches.len()), named: map[string][]uint32{},
	}
	waiting, inBatches := make([]bool, len(g.fans.all)), make([]bool, g.batches.len())
	for _, e := range g.edges.all() {
		switch e.end {
		case endCode:
			in.direct.count(e.to)
		case endBatch:
			in.batches.count(e.to)
			if inBatches[e.to] {
				continue
			}
			inBatches[e.to] = true
			for _, to := range g.batches.of(e.to) {
				in.batched.count(to)
			}
		case endFan:
			in.fans.count(e.to)
			if waiting[e.to] {
				continue
			}
			waiting[e.to] = true
			for _, to := range g.fans.all[e.to].members {
				in.fanned.count(to.code)
			}
		}
	}
	in.direct.arrange()
	in.fans.arrange()
	in.fanned.arrange()
	in.batched.arrange()
	in.batches.arrange()
	unnamed := map[analyzer.Use]int{}
	for _, path := range paths {
		for of := range g.ranges(path) {
			for id := of.first; id < of.end; id++ {
				switch e := g.edges.at(id); e.end {
				case endCode:
					in.direct.put(e.to, id)
				case endBatch:
					in.batches.put(e.to, id)
					if !inBatches[e.to] {
						continue
					}
					inBatches[e.to] = false
					for _, to := range g.batches.of(e.to) {
						in.batched.put(to, e.to)
					}
				case endFan:
					in.fans.put(e.to, id)
					if !waiting[e.to] {
						continue
					}
					waiting[e.to] = false
					for i, to := range g.fans.all[e.to].members {
						in.fanned.put(to.code, fanMember{e.to, uint32(i)})
					}
				case endOpen:
					in.opened(g.uses.all[e.to], id, unnamed)
				}
			}
		}
	}
	g.turned = turned{edges: in, count: g.edges.count, read: map[string]struct{}{}}
	return in
}

func (g *graphEdges) itselfOf(paths []string) map[uint32][]packedEdge {
	itself := map[uint32][]packedEdge{}
	for _, path := range paths {
		for _, one := range g.own[path] {
			if !slices.Contains(itself[one.to], one) {
				itself[one.to] = append(itself[one.to], one)
			}
		}
	}
	return itself
}

// turnSince finds the edges by what they lead to from those that were turned and the files that were read since.
func (g *graphEdges) turnSince(paths []string) *inwardEdges {
	in, since := *g.turned.edges, &edgesSince{
		gone: joinedRanges(g.turned.gone), direct: map[uint32][]edgeID{}, fans: map[uint32][]edgeID{}, fanned: map[uint32][]fanMember{},
		batched: map[uint32][]uint32{}, batches: map[uint32][]edgeID{}, named: map[string][]uint32{},
	}
	if g.turned.itself {
		in.itself = g.itselfOf(paths)
	}
	in.since = since
	unnamed := map[analyzer.Use]int{}
	for _, path := range paths {
		if _, read := g.turned.read[path]; !read {
			continue
		}
		for of := range g.ranges(path) {
			for id := max(of.first, g.turned.count); id < of.end; id++ {
				switch e := g.edges.at(id); e.end {
				case endCode:
					since.direct[e.to] = append(since.direct[e.to], id)
				case endBatch:
					if len(since.batches[e.to]) == 0 && !some(in.batches.of(e.to)) {
						for _, to := range g.batches.of(e.to) {
							since.batched[to] = append(since.batched[to], e.to)
						}
					}
					since.batches[e.to] = append(since.batches[e.to], id)
				case endFan:
					if len(since.fans[e.to]) == 0 && !some(in.fans.of(e.to)) {
						for i, to := range g.fans.all[e.to].members {
							since.fanned[to.code] = append(since.fanned[to.code], fanMember{e.to, uint32(i)})
						}
					}
					since.fans[e.to] = append(since.fans[e.to], id)
				case endOpen:
					since.opened(g.uses.all[e.to], id, unnamed)
				}
			}
		}
	}
	return &in
}

// joinedRanges gives ranges in the order of their edges, with those that follow each other as one.
func joinedRanges(ranges []edgeRange) []edgeRange {
	ranges = slices.Clone(ranges)
	slices.SortFunc(ranges, func(x, y edgeRange) int { return cmp.Compare(x.first, y.first) })
	joined := ranges[:0]
	for _, r := range ranges {
		if last := len(joined) - 1; last >= 0 && joined[last].end == r.first {
			joined[last].end = r.end
			continue
		}
		joined = append(joined, r)
	}
	return joined
}

func (o *openEdges) opened(use analyzer.Use, id edgeID, unnamed map[analyzer.Use]int) {
	at := uint32(len(o.open))
	o.open = append(o.open, id)
	if name, ok := oneName(use); ok {
		o.named[name] = append(o.named[name], at)
		return
	}
	use.Closure, use.Leading = 0, 0
	i, known := unnamed[use]
	if !known {
		i, unnamed[use] = len(o.unnamed), len(o.unnamed)
		o.unnamed = append(o.unnamed, openUses{use: use})
	}
	o.unnamed[i].in = append(o.unnamed[i].in, at)
}

// oneName gives the name, in lower case, of the member that an unresolved use is of where that is known.
func oneName(use analyzer.Use) (string, bool) {
	switch use.Why {
	case analyzer.UnknownValue, analyzer.UnknownHeld, analyzer.UnknownName:
		return token.ToLowerASCII(use.Method), use.Method != token.TextNone
	}
	return token.TextNone, false
}

func (o *openEdges) at(places []uint32) iter.Seq[edgeID] {
	return func(yield func(edgeID) bool) {
		for _, at := range places {
			if !yield(o.open[at]) {
				return
			}
		}
	}
}

func (s *edgesSince) isGone(id edgeID) bool {
	at, begins := slices.BinarySearchFunc(s.gone, id, func(r edgeRange, id edgeID) int { return cmp.Compare(r.first, id) })
	return begins || at > 0 && id < s.gone[at-1].end
}

// standing gives those of some edges that are not gone, and after them others.
func (in *inwardEdges) standing(turned iter.Seq[edgeID], others iter.Seq[edgeID]) iter.Seq[edgeID] {
	return func(yield func(edgeID) bool) {
		for id := range turned {
			if !in.since.isGone(id) && !yield(id) {
				return
			}
		}
		others(yield)
	}
}

// directly gives the edges that surely lead to the code of a number.
func (in *inwardEdges) directly(of uint32) iter.Seq[edgeID] {
	return func(yield func(edgeID) bool) {
		for id := range in.singly(of) {
			if !yield(id) {
				return
			}
		}
		for batch := range in.within(of) {
			for id := range in.batch(batch) {
				if !yield(id) {
					return
				}
			}
		}
	}
}

// singly gives the edges to the code of a number that lead to nothing else.
func (in *inwardEdges) singly(of uint32) iter.Seq[edgeID] {
	all := in.direct.of(of)
	if in.since == nil {
		return all
	}
	return in.standing(all, slices.Values(in.since.direct[of]))
}

// fan gives the uses of the fan of a number.
func (in *inwardEdges) fan(of uint32) iter.Seq[edgeID] {
	all := in.fans.of(of)
	if in.since == nil {
		return all
	}
	return in.standing(all, slices.Values(in.since.fans[of]))
}

// batch gives the edges of the batch of a number.
func (in *inwardEdges) batch(of uint32) iter.Seq[edgeID] {
	all := in.batches.of(of)
	if in.since == nil {
		return all
	}
	return in.standing(all, slices.Values(in.since.batches[of]))
}

// among gives where the code of a number is among the members of the fans that are or were used.
func (in *inwardEdges) among(of uint32) iter.Seq[fanMember] {
	if in.since == nil {
		return in.fanned.of(of)
	}
	return both(in.fanned.of(of), slices.Values(in.since.fanned[of]))
}

// within gives the batches with the code of a number that are or were used.
func (in *inwardEdges) within(of uint32) iter.Seq[uint32] {
	if in.since == nil {
		return in.batched.of(of)
	}
	return both(in.batched.of(of), slices.Values(in.since.batched[of]))
}

func both[T any](first, second iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for one := range first {
			if !yield(one) {
				return
			}
		}
		second(yield)
	}
}

func firstOf[T any](of iter.Seq[T]) (first T, is bool) {
	for first = range of {
		return first, true
	}
	return first, false
}

func some[T any](of iter.Seq[T]) bool {
	_, is := firstOf(of)
	return is
}

// used tells whether anything uses the code of a number.
func (in *inwardEdges) used(of uint32) bool {
	if len(in.itself[of]) > 0 || some(in.directly(of)) {
		return true
	}
	for one := range in.among(of) {
		if some(in.fan(one.fan)) {
			return true
		}
	}
	return false
}

// openOf gives the uses of what is not all known that may be of a member of a name.
func (in *inwardEdges) openOf(name string) iter.Seq[edgeID] {
	all := in.at(in.named[name])
	if in.since == nil {
		return all
	}
	return in.standing(all, in.since.at(in.since.named[name]))
}

// openTo gives the uses of what is not all known that are of no one name and that may be of what is
// asked for. Those that say the same are asked about once, with the first of them.
func (in *inwardEdges) openTo(may func(first edgeID, use analyzer.Use) bool) iter.Seq[edgeID] {
	of := func(o *openEdges) iter.Seq[edgeID] {
		return func(yield func(edgeID) bool) {
			for _, uses := range o.unnamed {
				if !may(o.open[uses.in[0]], uses.use) {
					continue
				}
				for id := range o.at(uses.in) {
					if !yield(id) {
						return
					}
				}
			}
		}
	}
	if in.since == nil {
		return of(&in.openEdges)
	}
	return in.standing(of(&in.openEdges), of(&in.since.openEdges))
}
