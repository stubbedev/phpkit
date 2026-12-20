package consteval

type arrayBuilder struct {
	items   []Item
	at      map[itemKey]int
	partial bool
	unknown bool
	next    int64
}

func newArrayBuilder(size int) arrayBuilder {
	return arrayBuilder{items: make([]Item, 0, size), at: make(map[itemKey]int, size)}
}

func (b *arrayBuilder) certain() bool { return !b.partial && !b.unknown }

func (b *arrayBuilder) set(key, value Value) {
	if key.kind == Int && key.num >= b.next {
		b.next = key.num + 1
	}
	k := key.key()
	if i, ok := b.at[k]; ok {
		b.items[i].Value = value
		return
	}
	b.at[k] = len(b.items)
	b.items = append(b.items, Item{Key: key, Value: value})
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
