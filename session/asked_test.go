package session_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/session"
)

const (
	askedFiles      = 300
	askedRounds     = 4000
	askedPerRound   = 12
	askedSeed       = 7
	askedFew        = 1 << 10
	errAskedBy      = "round %d: of file %d asked %v, want %v"
	errAskedLen     = "round %d: %d asks count, want %d"
	errAskedHeld    = "round %d: %d entries for %d asks"
	askedHeldFactor = 3
)

// TestAsksCountUntilTheyAreForgotten compares the store with a plain set of pairs while files ask and are forgotten.
func TestAsksCountUntilTheyAreForgotten(t *testing.T) {
	random := rand.New(rand.NewPCG(askedSeed, askedSeed))
	stored, want := session.NewAsked(), map[[2]uint32]struct{}{}
	largest := 0
	for round := range askedRounds {
		for range askedPerRound {
			of, by := random.Uint32N(askedFiles), random.Uint32N(askedFiles)
			stored.Add(of, by)
			if of != by {
				want[[2]uint32{of, by}] = struct{}{}
			}
		}
		// One file is edited all the time, as in an editor, and now and then many change.
		files := map[uint32]struct{}{0: {}}
		if round%askedPerRound == 0 {
			for range random.IntN(askedFiles) {
				files[random.Uint32N(askedFiles)] = struct{}{}
			}
		}
		stored.Forget(files)
		for pair := range want {
			if _, gone := files[pair[1]]; gone {
				delete(want, pair)
			}
		}
		largest = max(largest, len(want))
		of := random.Uint32N(askedFiles)
		var by []uint32
		for pair := range want {
			if pair[0] == of {
				by = append(by, pair[1])
			}
		}
		slices.Sort(by)
		if got := stored.By(of); !slices.Equal(got, by) {
			t.Fatalf(errAskedBy, round, of, got, by)
		}
		if got := stored.Len(); got != len(want) {
			t.Fatalf(errAskedLen, round, got, len(want))
		}
		if held := stored.Held(); held > askedHeldFactor*(largest+askedFiles)+askedFew {
			t.Fatalf(errAskedHeld, round, held, len(want))
		}
	}
}
