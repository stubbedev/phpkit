package analyzer

import (
	"iter"
	"math/bits"
)

const (
	chunkBits = 3
	chunkSize = 1 << chunkBits
	chunkMask = chunkSize - 1
)

// variableChunk holds the variables of a run of numbers. Scopes share one until
// either writes to it.
type variableChunk struct {
	vars    [chunkSize]variable
	held    uint8
	settled bool
	owners  int32
}

type chunkPool struct{ spare []*variableChunk }

func (p *chunkPool) take() *variableChunk {
	n := len(p.spare)
	if n == 0 {
		return &variableChunk{owners: 1}
	}
	c := p.spare[n-1]
	p.spare = p.spare[:n-1]
	c.held, c.settled, c.owners = 0, false, 1
	return c
}

func (p *chunkPool) leave(c *variableChunk) {
	if c == nil {
		return
	}
	if c.owners--; c.owners == 0 {
		p.spare = append(p.spare, c)
	}
}

// variables are what a scope holds, each at the number its name has.
type variables struct {
	chunks []*variableChunk
	names  *nameTable
	pool   *chunkPool
	count  int
}

func (x *variables) holds(at int) bool {
	k := at >> chunkBits
	return at >= 0 && k < len(x.chunks) && x.chunks[k] != nil && x.chunks[k].held&(1<<(at&chunkMask)) != 0
}

func (x *variables) find(name string) int {
	if at := x.names.find(name); x.holds(at) {
		return at
	}
	return missing
}

func (x *variables) at(at int) *variable { return &x.chunks[at>>chunkBits].vars[at&chunkMask] }

func (x *variables) edit(at int) *variable { return &x.own(at >> chunkBits).vars[at&chunkMask] }

func (x *variables) own(k int) *variableChunk {
	c := x.chunks[k]
	if c.owners == 1 {
		c.settled = false
		return c
	}
	own := x.pool.take()
	own.vars, own.held = c.vars, c.held
	c.owners--
	x.chunks[k] = own
	return own
}

func (x *variables) put(v variable) int {
	at := x.names.number(v.name)
	k := at >> chunkBits
	for len(x.chunks) <= k {
		x.chunks = append(x.chunks, nil)
	}
	if x.chunks[k] == nil {
		x.chunks[k] = x.pool.take()
	}
	c, bit := x.own(k), uint8(1)<<(at&chunkMask)
	if c.held&bit == 0 {
		c.held |= bit
		x.count++
	}
	c.vars[at&chunkMask] = v
	return at
}

func (x *variables) putAll(vars []variable) {
	for _, v := range vars {
		x.put(v)
	}
}

func (x *variables) remove(at int) {
	x.own(at >> chunkBits).held &^= 1 << (at & chunkMask)
	x.count--
}

func (x *variables) drop(dropped func(v *variable) bool) {
	for i, v := range x.all() {
		if dropped(v) {
			x.remove(i)
		}
	}
}

func (x *variables) any(met func(v *variable) bool) bool {
	for _, v := range x.all() {
		if met(v) {
			return true
		}
	}
	return false
}

func (x *variables) index(met func(v *variable) bool) int {
	for i, v := range x.all() {
		if met(v) {
			return i
		}
	}
	return missing
}

func (x *variables) all() iter.Seq2[int, *variable] {
	return func(yield func(int, *variable) bool) {
		for k := range x.chunks {
			if !x.visit(k, yield) {
				return
			}
		}
	}
}

func (x *variables) within(k int) iter.Seq2[int, *variable] {
	return func(yield func(int, *variable) bool) { x.visit(k, yield) }
}

// towards gives the places of what x holds in order, or in reverse.
func (x *variables) towards(backwards bool) iter.Seq[int] {
	return func(yield func(int) bool) {
		places := len(x.chunks) << chunkBits
		for i := range places {
			if backwards {
				i = places - 1 - i
			}
			if x.holds(i) && !yield(i) {
				return
			}
		}
	}
}

func (x *variables) visit(k int, yield func(int, *variable) bool) bool {
	if x.chunks[k] == nil {
		return true
	}
	for left := x.chunks[k].held; left != 0; left &= left - 1 {
		off := bits.TrailingZeros8(left)
		if !yield(k<<chunkBits|off, &x.chunks[k].vars[off]) {
			return false
		}
	}
	return true
}

func (x *variables) chunk(k int) *variableChunk {
	if k < len(x.chunks) {
		return x.chunks[k]
	}
	return nil
}

// apart gives what x holds in the chunks it does not share with y.
func (x *variables) apart(y *variables) iter.Seq2[int, *variable] {
	return func(yield func(int, *variable) bool) {
		for k, c := range x.chunks {
			if c != y.chunk(k) && !x.visit(k, yield) {
				return
			}
		}
	}
}

// unsettle parts x from y where what they share does not join to itself.
func (x *variables) unsettle(y *variables) {
	for k, c := range x.chunks {
		if c == nil || c.settled || c != y.chunk(k) {
			continue
		}
		c.settled = true
		for _, v := range x.within(k) {
			c.settled = c.settled && v.settled()
		}
		if !c.settled {
			x.own(k)
		}
	}
}

func (x *variables) equal(y *variables) bool {
	if x.count != y.count {
		return false
	}
	for i, v := range x.apart(y) {
		if !y.holds(i) || *y.at(i) != *v {
			return false
		}
	}
	return true
}

func (x *variables) empty() {
	for _, c := range x.chunks {
		x.pool.leave(c)
	}
	x.chunks, x.count = x.chunks[:0], 0
}

func (x *variables) become(y *variables) {
	for _, c := range y.chunks {
		if c != nil {
			c.owners++
		}
	}
	x.empty()
	x.chunks, x.count, x.names = append(x.chunks, y.chunks...), y.count, y.names
}
