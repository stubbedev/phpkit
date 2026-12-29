package parallel_test

import (
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/stubbedev/phpkit/internal/parallel"
)

const (
	errOrder   = "got %d with value %d, want %d"
	errCount   = "used %d of %d values"
	errCostly  = "began with %v, want the costliest %v"
	costliest  = 32
	costlyStep = 97
)

func slowSquare(i int) int {
	if i%costlyStep == 0 {
		time.Sleep(time.Millisecond)
	}
	return i * i
}

func TestOrdered(t *testing.T) {
	inOrder := func(t *testing.T, n int, produced func(use func(i, made int))) {
		next := 0
		produced(func(i, made int) {
			if i != next || made != i*i {
				t.Errorf(errOrder, i, made, next)
			}
			next++
		})
		if next != n {
			t.Errorf(errCount, next, n)
		}
	}
	for _, n := range []int{0, 1, 7, 5000} {
		inOrder(t, n, func(use func(i, made int)) { parallel.Ordered(n, slowSquare, use) })
		inOrder(t, n, func(use func(i, made int)) { parallel.OrderedByCost(costsOf(n), slowSquare, use) })
	}
}

func costsOf(n int) []int {
	costs := make([]int, n)
	for i := range costs {
		costs[i] = i % costlyStep
	}
	return costs
}

func TestOrderedByCostBeginsWithTheCostliest(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	costs := costsOf(costliest * costlyStep)
	var begun, want []int
	parallel.OrderedByCost(costs, func(i int) int {
		begun = append(begun, i)
		return i
	}, func(int, int) {})
	for i := range costliest {
		want = append(want, i*costlyStep+costlyStep-1)
	}
	if !slices.Equal(begun[:costliest], want) {
		t.Errorf(errCostly, begun[:costliest], want)
	}
}
