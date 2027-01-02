package session

import (
	"slices"
	"testing"
)

const errBatch = "the batch %v has the number %d, want %d, and is %v"

// TestBatchesAreNumberedOnce numbers some again, also from a state, which has no sums of them.
func TestBatchesAreNumberedOnce(t *testing.T) {
	var all batches
	lists := [][]uint32{{1, 2}, {2, 1}, {1, 2, 3}}
	for range 2 {
		for want, codes := range lists {
			if number := all.number(codes); number != uint32(want) || !slices.Equal(all.of(number), codes) {
				t.Errorf(errBatch, codes, number, want, all.of(number))
			}
		}
		all = batches{codes: all.codes, ends: all.ends}
	}
	if all.len() != len(lists) {
		t.Errorf(errBatch, lists, all.len(), len(lists), all.codes)
	}
}
