package consteval

import (
	"sync"

	"github.com/stubbedev/phpkit/names"
)

type opKind uint8

const (
	opConst opKind = iota
	opVariable
	opFile
	opDir
	opConstant
	opInterpolated
	opArray
	opLayout
	opDim
	opAssign
	opTaint
	opBinary
	opLogic
	opCoalesce
	opConcat
	opConvert
	opTernary
	opMatch
	opCall
	opDiscard
)

const noOp int32 = -1

type op struct {
	kind       opKind
	logic      logicOp
	whole      bool
	a, b, c, d int32
	text       string
	binary     func(left, right Value) Value
	convert    func(Value) Value
}

type entry struct {
	key, value, slot int32
	unpack           bool
}

type code struct {
	ops       []op
	kids      []int32
	entries   []entry
	values    []Value
	constants []names.Resolved
	keys      []byte
	stack     []int32
	pending   []entry
}

func (c *code) reset() {
	clear(c.ops)
	clear(c.values)
	clear(c.constants)
	c.ops, c.kids, c.entries, c.values, c.constants, c.keys = c.ops[:0], c.kids[:0], c.entries[:0], c.values[:0], c.constants[:0], c.keys[:0]
}

var scratchCode = sync.Pool{New: func() any { return new(code) }}

func (c *code) layoutArrays() {
	for i := range c.ops {
		if o := &c.ops[i]; o.kind == opArray {
			c.layout(o)
		}
	}
}

func (c *code) layout(o *op) {
	entries := c.entries[o.a : o.a+o.b]
	for _, e := range entries {
		if e.unpack || e.key != noOp && c.ops[e.key].kind != opConst {
			return
		}
	}
	b := NewArrayBuilder(len(entries))
	for i, e := range entries {
		if e.key == noOp {
			entries[i].slot = int32(b.nextSlot())
			continue
		}
		entries[i].slot = int32(b.slot(c.values[c.ops[e.key].a]))
	}
	c.values = append(c.values, b.Value())
	o.kind, o.c = opLayout, int32(len(c.values)-1)
}
