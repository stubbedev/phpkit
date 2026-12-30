package paths

import (
	"cmp"
	"encoding/binary"
	"math/big"
	"slices"
)

// maxPlaces is how many places are told apart by what is known of the variables.
const maxPlaces = 1 << 16

// search goes through a graph by outcomes. Where these leave open at which node control is, or in
// which state, it is at all of them at once, so that each path comes up once.
type search struct {
	graph  graph
	states *states
	places []place
	ids    map[string]uint32
	key    []byte
	start  uint32
}

// spot is a node with the state that it is reached in.
type spot struct{ node, state uint32 }

// place is where the outcomes of a path lead to.
type place struct {
	spots   []spot
	ways    []way
	ends    [numEnds]bool
	drawn   bool
	counted bool
	paths   [numEnds]*big.Int
}

type way struct{ outcome, to uint32 }

func newSearch(of graph, states *states) *search {
	s := &search{graph: of, states: states, ids: map[string]uint32{}}
	starts := make([]spot, len(of.starts))
	for i, n := range of.starts {
		starts[i] = spot{node: n}
	}
	if begins := &starts[len(starts)-1]; states != nil {
		begins.state = states.begin(of.nodes[begins.node].tested)
	}
	s.start = s.place(starts)
	return s
}

func (s *search) place(at []spot) uint32 {
	slices.SortFunc(at, func(x, y spot) int { return cmp.Or(cmp.Compare(x.node, y.node), cmp.Compare(x.state, y.state)) })
	at = slices.Compact(at)
	s.key = s.key[:0]
	for _, one := range at {
		s.key = binary.LittleEndian.AppendUint32(s.key, one.node)
		s.key = binary.LittleEndian.AppendUint32(s.key, one.state)
	}
	if id, known := s.ids[string(s.key)]; known {
		return id
	}
	id := uint32(len(s.places))
	if s.states != nil && id >= maxPlaces {
		s.states.full = true
	}
	s.ids[string(s.key)] = id
	s.places = append(s.places, place{spots: at})
	return id
}

// draw finds the ways that go on from a place.
func (s *search) draw(id uint32) *place {
	if at := &s.places[id]; at.drawn {
		return at
	}
	var ends [numEnds]bool
	var after []uint32
	reached := map[uint32][]spot{}
	open := slices.Clone(s.places[id].spots)
	seen := map[spot]bool{}
	for _, one := range open {
		seen[one] = true
	}
	for len(open) > 0 {
		at := open[len(open)-1]
		open = open[:len(open)-1]
		switch s.graph.nodes[at.node].kind {
		case returns:
			ends[Returned] = true
			continue
		case leaves:
			ends[Left] = true
			continue
		case goesOn:
		}
		for _, e := range s.graph.of(at.node) {
			after = append(after[:0], at.state)
			if s.states != nil {
				after = s.states.take(after[:0], at.state, e.fact, s.graph.nodes[e.to].tested)
			}
			for _, state := range after {
				to := spot{node: e.to, state: state}
				switch {
				case e.outcome != 0:
					reached[e.outcome-1] = append(reached[e.outcome-1], to)
				case !seen[to]:
					seen[to] = true
					open = append(open, to)
				}
			}
		}
	}
	ways := make([]way, 0, len(reached))
	for outcome := range reached {
		ways = append(ways, way{outcome: outcome})
	}
	slices.SortFunc(ways, func(x, y way) int { return cmp.Compare(x.outcome, y.outcome) })
	for i := range ways {
		ways[i].to = s.place(reached[ways[i].outcome])
	}
	at := &s.places[id]
	at.ends, at.ways, at.drawn = ends, ways, true
	return at
}

func (s *search) count() Count {
	paths := s.paths(s.start)
	return Count{Returned: new(big.Int).Set(paths[Returned]), Left: new(big.Int).Set(paths[Left]), Exact: s.states == nil || !s.states.full}
}

func (s *search) paths(id uint32) [numEnds]*big.Int {
	at := s.draw(id)
	if at.counted {
		return at.paths
	}
	var found [numEnds]*big.Int
	for end, is := range at.ends {
		found[end] = new(big.Int)
		if is {
			found[end].SetInt64(1)
		}
	}
	for _, on := range at.ways {
		further := s.paths(on.to)
		for end := range found {
			found[end].Add(found[end], further[end])
		}
	}
	at = &s.places[id]
	at.paths, at.counted = found, true
	return found
}

func (s *search) none(id uint32) bool {
	for _, n := range s.paths(id) {
		if n.Sign() != 0 {
			return false
		}
	}
	return true
}

func (s *search) each(yield func(Path) bool) {
	var outcomes []uint32
	var from func(id uint32) bool
	from = func(id uint32) bool {
		at := s.draw(id)
		ends, ways := at.ends, at.ways
		for end, is := range ends {
			if is && !yield(Path{Outcomes: outcomes, End: End(end)}) {
				return false
			}
		}
		for _, on := range ways {
			if s.none(on.to) {
				continue
			}
			outcomes = append(outcomes, on.outcome)
			if !from(on.to) {
				return false
			}
			outcomes = outcomes[:len(outcomes)-1]
		}
		return true
	}
	from(s.start)
}

func (s *search) takes(outcomes []uint32) bool {
	at := s.start
	for _, outcome := range outcomes {
		ways := s.draw(at).ways
		i := slices.IndexFunc(ways, func(w way) bool { return w.outcome == outcome })
		if i < 0 {
			return false
		}
		at = ways[i].to
	}
	return s.draw(at).ends != [numEnds]bool{}
}
