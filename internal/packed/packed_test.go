package packed

import (
	"slices"
	"testing"

	memory "github.com/stubbedev/memory-go"
)

const (
	packedText    = "abc"
	errCut        = "got %v %v %q"
	nameCut       = "cut"
	nameAt        = "at"
	errNoPanic    = "reading past the body did not panic"
	errReserve    = "Reserve(%d) gave length %d, capacity %d"
	reserveLength = 10
	errEmptied    = "emptying %d of %d records kept capacity %d"
)

type pair struct {
	a uint32
	b uint8
}

func TestCutReadsWhatWasCopied(t *testing.T) {
	pairs := []pair{{1, 2}, {3, 4}}
	words := []uint16{5, 6, 7}
	text := packedText
	block := Block(Size[pair](2) + Size[uint16](3) + len(text))
	at := copy(block, memory.BorrowBytes(pairs))
	at += copy(block[at:], memory.BorrowBytes(words))
	copy(block[at:], text)
	var gotPairs []pair
	var gotWords []uint16
	rest := Cut(&gotWords, Cut(&gotPairs, block, 2), 3)
	if !slices.Equal(gotPairs, pairs) || !slices.Equal(gotWords, words) || Text(rest) != text {
		t.Errorf(errCut, gotPairs, gotWords, Text(rest))
	}
}

func TestReadingPastABodyPanics(t *testing.T) {
	short := Block(Size[pair](2))[:Size[pair](1)]
	var dst []pair
	for name, read := range map[string]func(){
		nameCut: func() { Cut(&dst, short, 2) },
		nameAt:  func() { At[pair](short, 0, 2) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error(errNoPanic)
				}
			}()
			read()
		})
	}
}

func TestReserveGrowsAtLeastTwofold(t *testing.T) {
	s := make([]pair, reserveLength)
	for _, n := range []int{1, 2 * reserveLength} {
		got := Reserve(s, n)
		if len(got) != len(s) || cap(got) < len(s)+max(n, len(s)) {
			t.Errorf(errReserve, n, len(got), cap(got))
		}
	}
	if got := Reserve(s[:0], reserveLength); cap(got) != cap(s) {
		t.Errorf(errReserve, reserveLength, len(got), cap(got))
	}
}

func TestEmptiedDropsOnlyOversizedBuffers(t *testing.T) {
	large := alwaysKept
	for _, c := range [...]struct{ used, capacity, kept int }{
		{1, reserveLength, reserveLength},
		{large, large, large},
		{1, large, 0},
	} {
		if got := Emptied(make([]pair, c.used, c.capacity)); len(got) != 0 || cap(got) != c.kept {
			t.Errorf(errEmptied, c.used, c.capacity, cap(got))
		}
	}
}
