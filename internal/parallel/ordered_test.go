package parallel_test

import (
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stubbedev/phpkit/internal/parallel"
)

const (
	errOrder   = "got %d with value %d, want %d"
	errCount   = "used %d of %d values"
	errCostly  = "began with %v, want the costliest %v"
	errPanic   = "panicked with %v, want %v with the stack of %s"
	costliest  = 32
	costlyStep = 97
	panicsAt   = 4000
	panicItems = 10000
	// panicWorkers is fixed for a machine with one core to have several goroutines as well.
	panicWorkers = 4
	panicFrame   = "parallel_test.breaks"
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

// breaks panics for one value with that value.
func breaks(i int) {
	if i == panicsAt {
		panic(i)
	}
}

// TestPanicsReachTheCaller has something panic in a worker while others wait for room.
func TestPanicsReachTheCaller(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(panicWorkers))
	makes := func(i int) int { breaks(i); return i }
	uses := func(i, _ int) { breaks(i) }
	for _, run := range []func(){
		func() { parallel.For(panicItems, 1, func(int) func(int) { return breaks }) },
		func() { parallel.Ordered(panicItems, makes, func(int, int) {}) },
		func() { parallel.Ordered(panicItems, slowSquare, uses) },
		func() { parallel.OrderedByCost(costsOf(panicItems), makes, func(int, int) {}) },
		func() {
			parallel.For(costlyStep, 1, func(int) func(int) {
				return func(int) { parallel.For(panicItems, 1, func(int) func(int) { return breaks }) }
			})
		},
	} {
		err := panicOf(run)
		var p *parallel.Panic
		if !errors.As(err, &p) || p.Value != panicsAt || !strings.Contains(p.Error(), panicFrame) {
			t.Errorf(errPanic, err, panicsAt, panicFrame)
		}
	}
}

func panicOf(run func()) (err error) {
	defer func() { err, _ = recover().(error) }()
	run()
	return nil
}
