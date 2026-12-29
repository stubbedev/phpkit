package session

import "sync"

// gate lets many readers in or one writer. A writer that waits holds up new readers, but not
// those that join, nor any while there is one that lends: they may be within a reader, who
// would wait for them for ever.
type gate struct {
	mu      sync.Mutex
	moved   sync.Cond
	readers int
	lending int
	waiting int
	writing bool
}

func newGate() *gate {
	g := &gate{}
	g.moved.L = &g.mu
	return g
}

func (g *gate) read() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for g.writing || g.waiting > 0 && g.lending == 0 {
		g.moved.Wait()
	}
	g.readers++
}

// lend is read for one that runs code which may read again.
func (g *gate) lend() {
	g.read()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lending++
}

func (g *gate) returned() {
	g.mu.Lock()
	g.lending--
	g.mu.Unlock()
	g.leave()
}

func (g *gate) join() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for g.writing {
		g.moved.Wait()
	}
	g.readers++
}

func (g *gate) leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.readers--; g.readers == 0 {
		g.moved.Broadcast()
	}
}

func (g *gate) write() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.waiting++
	for g.writing || g.readers > 0 {
		g.moved.Wait()
	}
	g.waiting--
	g.writing = true
}

func (g *gate) written() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.writing = false
	g.moved.Broadcast()
}
