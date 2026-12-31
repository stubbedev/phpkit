package session_test

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/session"
)

const (
	arrangedLists  = 12
	arrangedRounds = 6
	mostAdded      = 60_000
	mostInRange    = 30_000
	fewInRange     = 40
	msgArranged    = "round %d of %d: %d edges are not those that the ranges have"
	msgNumbered    = "round %d of %d: range %d has other numbers than its edges"
)

// TestEdgesStayInTheirRanges puts the edges of a list in another order again and again, in ranges that are long enough to
// be shared and such that are copied, and adds more in between.
func TestEdgesStayInTheirRanges(t *testing.T) {
	for seed := range uint64(arrangedLists) {
		rnd := rand.New(rand.NewPCG(seed, seed))
		var edges session.Edges
		var want []uint32
		added := uint32(0)
		for round := range arrangedRounds {
			more := rnd.IntN(mostAdded)
			edges.Add(more)
			for range more {
				want = append(want, added)
				added++
			}
			var ranges []session.EdgeRange
			for from := uint32(0); from < edges.Len(); {
				most := mostInRange
				if rnd.IntN(2) == 0 {
					most = fewInRange
				}
				end := min(from+uint32(rnd.IntN(most)), edges.Len())
				if rnd.IntN(4) > 0 {
					ranges = append(ranges, session.EdgeRange{First: from, End: end})
				}
				from = max(end, from+1)
			}
			if rnd.IntN(3) == 0 {
				rnd.Shuffle(len(ranges), func(i, j int) { ranges[i], ranges[j] = ranges[j], ranges[i] })
			}
			var kept []uint32
			for i, now := range edges.Arrange(ranges) {
				if int(now.First) != len(kept) || now.End-now.First != ranges[i].End-ranges[i].First {
					t.Fatalf(msgNumbered, round, seed, i)
				}
				kept = append(kept, want[ranges[i].First:ranges[i].End]...)
			}
			want = kept
			runtime.GC()
			byNumber, all := edges.Kept()
			if !slices.Equal(byNumber, want) || !slices.Equal(all, want) {
				t.Fatalf(msgArranged, round, seed, len(want))
			}
		}
	}
}
