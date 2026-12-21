package consteval

import "slices"

const (
	scannedItems = 32
	noSlot       = -1
)

type ArrayBuilder struct {
	items   []Item
	index   map[itemKey]int
	partial bool
	unknown bool
	next    int64
}

func NewArrayBuilder(size int) ArrayBuilder {
	return ArrayBuilder{items: make([]Item, 0, size)}
}

func NewArrayBuilderFrom(v Value) ArrayBuilder {
	if v.kind == Null {
		return NewArrayBuilder(0)
	}
	if v.kind != Array {
		return ArrayBuilder{partial: true}
	}
	b := ArrayBuilder{items: slices.Clone(v.items), partial: v.partial}
	for _, item := range v.items {
		switch item.Key.kind {
		case Unknown:
			b.unknown = true
		case Int:
			b.next = max(b.next, item.Key.num+1)
		}
	}
	if len(b.items) > scannedItems {
		b.indexItems()
	}
	return b
}

func (b *ArrayBuilder) certain() bool { return !b.partial && !b.unknown }

func (b *ArrayBuilder) find(key Value) (int, bool) {
	if b.index != nil {
		i, ok := b.index[key.key()]
		return i, ok
	}
	for i := range b.items {
		if sameKey(b.items[i].Key, key) {
			return i, true
		}
	}
	return 0, false
}

func (b *ArrayBuilder) place(key Value) int {
	if key.kind == Int && key.num >= b.next {
		b.next = key.num + 1
	}
	if i, ok := b.find(key); ok {
		return i
	}
	b.items = append(b.items, Item{Key: key})
	switch {
	case b.index != nil:
		b.index[key.key()] = len(b.items) - 1
	case len(b.items) > scannedItems:
		b.indexItems()
	}
	return len(b.items) - 1
}

func (b *ArrayBuilder) indexItems() {
	b.index = make(map[itemKey]int, cap(b.items))
	for i, item := range b.items {
		if item.Key.kind != Unknown {
			b.index[item.Key.key()] = i
		}
	}
}

func (b *ArrayBuilder) set(key, value Value) { b.items[b.place(key)].Value = value }

func (b *ArrayBuilder) placeUnknown() int {
	b.items = append(b.items, Item{Key: Value{kind: Unknown}})
	b.unknown = true
	return len(b.items) - 1
}

func (b *ArrayBuilder) nextSlot() int {
	if !b.certain() {
		return b.placeUnknown()
	}
	return b.place(IntValue(b.next))
}

func (b *ArrayBuilder) slot(key Value) int {
	if key.kind == Unknown {
		return b.placeUnknown()
	}
	key = arrayKey(key)
	if key.kind != Int && key.kind != String {
		b.partial = true
		return noSlot
	}
	return b.place(key)
}

func (b *ArrayBuilder) Push(value Value) { b.items[b.nextSlot()].Value = value }

func (b *ArrayBuilder) pushUnknown(value Value) { b.items[b.placeUnknown()].Value = value }

func (b *ArrayBuilder) Set(key, value Value) {
	if i := b.slot(key); i != noSlot {
		b.items[i].Value = value
	}
}

func (b *ArrayBuilder) Merge(from Value) {
	if from.kind != Array {
		b.partial = true
		return
	}
	b.partial = b.partial || from.partial
	for _, item := range from.items {
		switch item.Key.kind {
		case Unknown:
			b.pushUnknown(item.Value)
		case Int:
			b.Push(item.Value)
		default:
			b.set(item.Key, item.Value)
		}
	}
}

func (b *ArrayBuilder) Value() Value { return Value{kind: Array, partial: b.partial, items: b.items} }

func listValue(values ...Value) Value {
	b := NewArrayBuilder(len(values))
	for _, v := range values {
		b.Push(v)
	}
	return b.Value()
}
