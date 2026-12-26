package parallel

import (
	"runtime"
	"sync"
)

const aheadPerCore = 64

// Ordered produces n values on all cores and hands them to use one at a time, by
// index. Producing runs at most a few values per core ahead of use.
func Ordered[T any](n int, produce func(i int) T, use func(i int, made T)) {
	o := newOrdered[T](aheadPerCore * runtime.GOMAXPROCS(0))
	For(n, 1, func(int) func(int) {
		return func(i int) {
			o.await(i)
			o.deliver(i, produce(i), use)
		}
	})
}

type slot[T any] struct {
	made  T
	ready bool
}

type ordered[T any] struct {
	mu         sync.Mutex
	moved      *sync.Cond
	ahead      []slot[T]
	next       int
	delivering bool
}

func newOrdered[T any](ahead int) *ordered[T] {
	o := &ordered[T]{ahead: make([]slot[T], ahead)}
	o.moved = sync.NewCond(&o.mu)
	return o
}

func (o *ordered[T]) await(i int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for i >= o.next+len(o.ahead) {
		o.moved.Wait()
	}
}

func (o *ordered[T]) deliver(i int, made T, use func(i int, made T)) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ahead[i%len(o.ahead)] = slot[T]{made: made, ready: true}
	if o.delivering {
		return
	}
	o.delivering = true
	for {
		held := &o.ahead[o.next%len(o.ahead)]
		if !held.ready {
			break
		}
		due := held.made
		*held = slot[T]{}
		o.mu.Unlock()
		use(o.next, due)
		o.mu.Lock()
		o.next++
		o.moved.Broadcast()
	}
	o.delivering = false
}
