package parallel

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
)

const textPanic = "%v\n\n%s"

// Panic is what a goroutine panicked with, as the one that waits for it panics with it again.
type Panic struct {
	Value any
	// Stack is that of the goroutine that panicked first.
	Stack []byte
}

func (p *Panic) Error() string { return fmt.Sprintf(textPanic, p.Value, p.Stack) }

// Recovered makes a Panic of what recover gave, in the deferred function that called it. One that comes from another
// goroutine stays as it is.
func Recovered(value any) *Panic {
	if p, carried := value.(*Panic); carried {
		return p
	}
	return &Panic{Value: value, Stack: debug.Stack()}
}

// For has workers on all cores do n pieces of work. When one panics the others stop after the piece that they are at,
// and For panics with a Panic in the goroutine that called it.
func For(n, grain int, worker func(w int) func(i int)) {
	workers := min(runtime.GOMAXPROCS(0), (n+grain-1)/grain)
	if workers <= 1 {
		if n > 0 {
			do := worker(0)
			for i := range n {
				do(i)
			}
		}
		return
	}
	var next atomic.Int64
	var failed atomic.Pointer[Panic]
	var group sync.WaitGroup
	for w := range workers {
		group.Go(func() {
			defer func() {
				if value := recover(); value != nil {
					failed.CompareAndSwap(nil, Recovered(value))
					next.Store(int64(n))
				}
			}()
			do := worker(w)
			for i := next.Add(1) - 1; i < int64(n); i = next.Add(1) - 1 {
				do(int(i))
			}
		})
	}
	group.Wait()
	if p := failed.Load(); p != nil {
		panic(p)
	}
}
