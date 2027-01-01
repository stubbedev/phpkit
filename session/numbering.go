package session

import (
	"hash/maphash"
	"iter"
	"runtime"
	"slices"
	"sync"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/internal/namehash"
	"github.com/stubbedev/phpkit/internal/offheap"
)

const (
	firstSlots    = 16
	mostFilled    = 3
	mostFilledOf  = 4
	noNumber      = 0
	numbersBefore = 1
)

// numbered gives each of some values a number, in the order of their first use.
type numbered[T comparable] struct {
	all  []T
	seed maphash.Seed
	// hash takes the place of that of the seed where slots are stored, as it is the same in each process.
	hash func(T) uint64
	// slots find a value by its hash. They have one more than its number, so that an empty one has none.
	slots []uint32
	// lent tells that the slots are read where they are stored, and copied before they change.
	lent bool
}

// slot gives the slot that has a value, or else the one to put it in.
func (n *numbered[T]) slot(value T) *uint32 {
	mask := uint64(len(n.slots) - 1)
	for i := n.hashed(value) & mask; ; i = (i + 1) & mask {
		if held := n.slots[i]; held == noNumber || n.all[held-numbersBefore] == value {
			return &n.slots[i]
		}
	}
}

func (n *numbered[T]) hashed(value T) uint64 {
	if n.hash != nil {
		return n.hash(value)
	}
	return maphash.Comparable(n.seed, value)
}

func (n *numbered[T]) grow() {
	if n.slots == nil && n.hash == nil {
		n.seed = maphash.MakeSeed()
	}
	n.slots, n.lent = make([]uint32, max(firstSlots, 2*len(n.slots))), false
	n.place()
}

func (n *numbered[T]) place() {
	for i, value := range n.all {
		*n.slot(value) = uint32(i) + numbersBefore
	}
}

func (n *numbered[T]) number(value T) uint32 {
	if (len(n.all)+1)*mostFilledOf > len(n.slots)*mostFilled {
		n.grow()
	}
	slot := n.slot(value)
	if *slot == noNumber {
		if n.lent {
			n.slots, n.lent = slices.Clone(n.slots), false
			slot = n.slot(value)
		}
		n.all = append(n.all, value)
		*slot = uint32(len(n.all)-1) + numbersBefore
	}
	return *slot - numbersBefore
}

func (n *numbered[T]) numbers(values []T) []uint32 {
	all := make([]uint32, len(values))
	for i, value := range values {
		all[i] = n.number(value)
	}
	return all
}

func (n *numbered[T]) find(value T) (id uint32, known bool) {
	if len(n.all) == 0 {
		return 0, false
	}
	held := *n.slot(value)
	return held - numbersBefore, held != noNumber
}

// lend is restore with the slots that a hash gave them.
func (n *numbered[T]) lend(all []T, slots []uint32) { n.all, n.slots, n.lent = all, slots, true }

// restore takes values that have their places as numbers.
func (n *numbered[T]) restore(all []T) {
	n.all, n.seed = all, maphash.MakeSeed()
	size := firstSlots
	for len(all)*mostFilledOf > size*mostFilled {
		size *= 2
	}
	n.slots = make([]uint32, size)
	n.place()
}

func (n *numbered[T]) reset() {
	clear(n.slots)
	clear(n.all)
	n.all = n.all[:0]
}

// codeTable numbers code, with its names numbered in turn. Files that are read side by side may number code at once,
// but nothing is looked up meanwhile. The code is none within a Scope, which only a variable has.
type codeTable struct {
	numbering sync.Mutex
	names     numbered[string]
	codes     numbered[packedCode]
}

type packedCode struct {
	path, class, name uint32
	kind              SymbolKind
	_                 [3]byte
}

func (c packedCode) hash() uint64 {
	const half, kindBits = 32, 8
	return namehash.Mixed(namehash.Mixed(uint64(c.path)<<half|uint64(c.class)) ^ (uint64(c.name)<<kindBits | uint64(c.kind)))
}

// keep has the slots of the table be such that they can be stored.
func (t *codeTable) keep() {
	t.names.hash, t.codes.hash = func(name string) uint64 { return uint64(namehash.Of(0, name)) }, packedCode.hash
}

func (t *codeTable) number(code Code) uint32 {
	t.numbering.Lock()
	defer t.numbering.Unlock()
	return t.codes.number(packedCode{path: t.names.number(code.Path), class: t.names.number(code.Symbol.Class), name: t.names.number(code.Symbol.Name), kind: code.Symbol.Kind})
}

func (t *codeTable) find(code Code) (id uint32, known bool) {
	path, known := t.names.find(code.Path)
	if !known {
		return 0, false
	}
	class, known := t.names.find(code.Symbol.Class)
	if !known {
		return 0, false
	}
	name, known := t.names.find(code.Symbol.Name)
	if !known {
		return 0, false
	}
	return t.codes.find(packedCode{path: path, class: class, name: name, kind: code.Symbol.Kind})
}

func (t *codeTable) at(id uint32) Code {
	of := t.codes.all[id]
	return Code{Path: t.names.all[of.path], Symbol: Symbol{Kind: of.kind, Class: t.names.all[of.class], Name: t.names.all[of.name]}}
}

func (t *codeTable) path(id uint32) string { return t.names.all[t.file(id)] }

// file gives the number that the path of some code has among the names.
func (t *codeTable) file(id uint32) uint32 { return t.codes.all[id].path }

func (t *codeTable) len() int { return len(t.codes.all) }

// grouped holds values by the number that each is of, one group after the other. Count each value first, then
// arrange, and put them in the order that they are to have, and only then read them. They are in off-heap memory, which goes
// with the last copy, or in memory that is held elsewhere.
type grouped[T any] struct {
	first  []uint32
	all    []T
	places *memory.Owned[memory.Slice[uint32]]
	values *memory.Owned[memory.Slice[T]]
}

func groups[T any](count int) (g grouped[T]) {
	g.places = owned(memory.MakeSlice[uint32](&offheap.Allocator, count+2))
	g.first = g.places.Handle().Elems()
	return g
}

// owned has off-heap memory go with the last that refers to its owner.
func owned[T any](mem memory.Slice[T], err error) *memory.Owned[memory.Slice[T]] {
	if err != nil {
		panic(err)
	}
	return memory.Own(&offheap.Allocator, mem)
}

func (g *grouped[T]) count(of uint32) { g.first[of+2]++ }

func (g *grouped[T]) arrange() {
	total := uint32(0)
	for i, count := range g.first {
		total += count
		g.first[i] = total
	}
	g.values = owned(memory.MakeSliceUninit[T](&offheap.Allocator, int(total)))
	g.all = g.values.Handle().Elems()
}

func (g *grouped[T]) put(of uint32, value T) {
	g.all[g.first[of+1]] = value
	g.first[of+1]++
}

// of gives the group of a number, which has nothing where the number came after them.
func (g *grouped[T]) of(number uint32) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, value := range g.group(number) {
			if !yield(value) {
				break
			}
		}
		runtime.KeepAlive(g)
	}
}

// group is of for who holds on to the groups while it uses this.
func (g *grouped[T]) group(number uint32) []T {
	if int(number) >= g.len() {
		return nil
	}
	return g.all[g.first[number]:g.first[number+1]]
}

// len gives how many groups there are.
func (g *grouped[T]) len() int { return len(g.first) - 2 }
