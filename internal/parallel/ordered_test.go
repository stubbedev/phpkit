package parallel_test

import (
	"testing"
	"time"

	"github.com/stubbedev/phpkit/internal/parallel"
)

const (
	errOrder = "got %d with value %d, want %d"
	errCount = "used %d of %d values"
)

func TestOrdered(t *testing.T) {
	for _, n := range []int{0, 1, 7, 5000} {
		next := 0
		parallel.Ordered(n, func(i int) int {
			if i%97 == 0 {
				time.Sleep(time.Millisecond)
			}
			return i * i
		}, func(i, made int) {
			if i != next || made != i*i {
				t.Errorf(errOrder, i, made, next)
			}
			next++
		})
		if next != n {
			t.Errorf(errCount, next, n)
		}
	}
}
