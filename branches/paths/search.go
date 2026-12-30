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
	start  uint32
	// The rest are kept for the next place that is drawn.
	key     []byte
	open    []spot
	seen    map[spot]struct{}
	after   []uint32
	reached []arrival
	at      []spot
}

// arrival is a spot that an outcome leads to.
type arrival struct {
	outcome uint32
	spot
}

// spot is a node with the state that it is reached in.
type spot struct{ node, state uint32 }

func (s spot) compare(other spot) int {
	return cmp.Or(cmp.Compare(s.node, other.node), cmp.Compare(s.state, other.state))
}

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
	s := &search{graph: of, states: states, ids: map[string]uint32{}, seen: map[spot]struct{}{}}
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

// place gives the number of the place that is at some spots.
func (s *search) place(at []spot) uint32 {
	slices.SortFunc(at, spot.compare)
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
	s.places = append(s.places, place{spots: slices.Clone(at)})
	return id
}

// draw finds the ways that go on from a place.
func (s *search) draw(id uint32) *place {
	if at := &s.places[id]; at.drawn {
		return at
	}
	var ends [numEnds]bool
	clear(s.seen)
	s.open, s.reached = append(s.open[:0], s.places[id].spots...), s.reached[:0]
	for _, one := range s.open {
		s.seen[one] = struct{}{}
	}
	for len(s.open) > 0 {
		at := s.open[len(s.open)-1]
		s.open = s.open[:len(s.open)-1]
		switch s.graph.nodes[at.node].kind {
		case returns:
			ends[Returned] = true
		case leaves:
			ends[Left] = true
		case goesOn:
			for _, e := range s.graph.of(at.node) {
				s.follow(at, e)
			}
		}
	}
	ways := s.arrive()
	at := &s.places[id]
	at.ends, at.ways, at.drawn = ends, ways, true
	return at
}

func (s *search) follow(at spot, e edge) {
	s.after = append(s.after[:0], at.state)
	if s.states != nil {
		s.after = s.states.take(s.after[:0], at.state, e.fact, s.graph.nodes[e.to].tested)
	}
	for _, state := range s.after {
		to := spot{node: e.to, state: state}
		if e.outcome != 0 {
			s.reached = append(s.reached, arrival{outcome: e.outcome - 1, spot: to})
		} else if _, seen := s.seen[to]; !seen {
			s.seen[to] = struct{}{}
			s.open = append(s.open, to)
		}
	}
}

// arrive makes a way of each outcome that was reached.
func (s *search) arrive() []way {
	slices.SortStableFunc(s.reached, func(x, y arrival) int { return cmp.Compare(x.outcome, y.outcome) })
	var ways []way
	for from := 0; from < len(s.reached); {
		outcome := s.reached[from].outcome
		s.at = s.at[:0]
		for ; from < len(s.reached) && s.reached[from].outcome == outcome; from++ {
			s.at = append(s.at, s.reached[from].spot)
		}
		ways = append(ways, way{outcome: outcome, to: s.place(s.at)})
	}
	return ways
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
