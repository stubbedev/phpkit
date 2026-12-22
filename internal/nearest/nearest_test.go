package nearest_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/nearest"
)

const (
	size      = 1000
	errIndex  = "looking for %d from %d: got %d, want %d"
	errProbes = "looking up %d positions in order took %d probes"
)

func TestIndex(t *testing.T) {
	for _, c := range [...]struct{ sought, near, want int }{
		{0, 0, 0}, {5, 5, 5}, {5, 9, 5}, {size - 1, 0, size - 1}, {0, size, 0}, {size, 5, -1}, {3, size + 1, 3},
	} {
		if got := nearest.Index(size, c.near, func(at int) bool { return at == c.sought }); got != c.want {
			t.Errorf(errIndex, c.sought, c.near, got, c.want)
		}
	}
}

func TestIndexInOrderIsLinear(t *testing.T) {
	probes, next := 0, 0
	for sought := range size {
		next = nearest.Index(size, next, func(at int) bool {
			probes++
			return at == sought
		}) + 1
	}
	if probes != size {
		t.Errorf(errProbes, size, probes)
	}
}
