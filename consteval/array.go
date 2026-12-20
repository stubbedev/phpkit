package consteval

const scannedItems = 32

type arrayBuilder struct {
	items   []Item
	index   map[itemKey]int
	partial bool
	unknown bool
	next    int64
}

func newArrayBuilder(size int) arrayBuilder {
	return arrayBuilder{items: make([]Item, 0, size)}
}

func (b *arrayBuilder) certain() bool { return !b.partial && !b.unknown }

func (b *arrayBuilder) find(key Value) (int, bool) {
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

func (b *arrayBuilder) set(key, value Value) {
	if key.kind == Int && key.num >= b.next {
		b.next = key.num + 1
	}
	if i, ok := b.find(key); ok {
		b.items[i].Value = value
		return
	}
	b.items = append(b.items, Item{Key: key, Value: value})
	switch {
	case b.index != nil:
		b.index[key.key()] = len(b.items) - 1
	case len(b.items) > scannedItems:
		b.index = make(map[itemKey]int, cap(b.items))
		for i, item := range b.items {
			if item.Key.kind != Unknown {
				b.index[item.Key.key()] = i
			}
		}
	}
}

func (b *arrayBuilder) push(value Value) {
	if !b.certain() {
		b.pushUnknown(value)
		return
	}
	b.set(intValue(b.next), value)
}

func (b *arrayBuilder) pushUnknown(value Value) {
	b.items = append(b.items, Item{Key: Value{kind: Unknown}, Value: value})
	b.unknown = true
}

func (b *arrayBuilder) setEvaluated(key, value Value) {
	if key.kind == Unknown {
		b.pushUnknown(value)
		return
	}
	key = arrayKey(key)
	if key.kind != Int && key.kind != String {
		b.partial = true
		return
	}
	b.set(key, value)
}

func (b *arrayBuilder) merge(from Value) {
	b.partial = b.partial || from.partial
	for _, item := range from.items {
		switch {
		case item.Key.kind == Unknown || !b.certain():
			b.pushUnknown(item.Value)
		case item.Key.kind == Int:
			b.push(item.Value)
		default:
			b.set(item.Key, item.Value)
		}
	}
}

func (b *arrayBuilder) value() Value { return Value{kind: Array, partial: b.partial, items: b.items} }

func listValue(values ...Value) Value {
	b := newArrayBuilder(len(values))
	for _, v := range values {
		b.push(v)
	}
	return b.value()
}
