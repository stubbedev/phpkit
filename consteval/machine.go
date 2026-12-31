package consteval

import "strings"

type machine struct {
	opts Options
	vars map[string]Value
	// built has the variables that get items one after the other, in place of vars until they are read.
	built map[string]*built
	// aliased has the variables that others may write as well, of which nothing is known any more.
	aliased   map[string]bool
	opaque    bool
	undecided bool
	argStack  []Value
	limit     int
}

func arrayLimit(src string) int { return maxWeight + len(src) }

func (m *machine) set(name string, v Value) {
	if m.vars == nil {
		m.vars = map[string]Value{}
	}
	if m.aliased[name] {
		v = UnknownValue()
	}
	m.vars[name] = v
	delete(m.built, name)
}

// built is an array that is not copied for each item that it gets.
type built struct {
	ArrayBuilder
	weight int
}

// settle has vars know all variables.
func (m *machine) settle() {
	for name := range m.built {
		m.variable(name)
	}
}

func (m *machine) taint() {
	clear(m.vars)
	clear(m.built)
	m.opaque = true
}

func (m *machine) variable(name string) Value {
	if b, ok := m.built[name]; ok {
		m.set(name, b.Value())
	}
	if v, ok := m.vars[name]; ok {
		return v
	}
	if m.opaque {
		return UnknownValue()
	}
	return Value{}
}

func (m *machine) eval(c *code, i int32) Value {
	o := &c.ops[i]
	switch o.kind {
	case opConst:
		return c.values[o.a]
	case opVariable:
		return m.variable(c.variables[o.a])
	case opFile:
		return m.opts.File
	case opDir:
		if dir, ok := dirname(m.opts.File, minDirnameLevels); ok {
			return dir
		}
	case opConstant:
		if m.opts.Constant == nil {
			break
		}
		if v, ok := m.opts.Constant(c.constants[o.a]); ok {
			return v
		}
	case opInterpolated:
		return m.interpolated(c, c.kids[o.a:o.a+o.b])
	case opArray:
		return m.array(c, c.entries[o.a:o.a+o.b])
	case opLayout:
		return m.layout(c, c.entries[o.a:o.a+o.b], c.values[o.c])
	case opDim:
		return m.dim(c, o.a, o.b)
	case opAssign:
		value := UnknownValue()
		if o.a != noOp {
			value = m.eval(c, o.a)
		}
		m.set(c.variables[o.b], value)
		return value
	case opAssignItem:
		return m.assignItem(c, c.variables[o.b], c.kids[o.c:o.c+o.d], o.a)
	case opAlias:
		if m.aliased == nil {
			m.aliased = map[string]bool{}
		}
		for _, name := range [...]string{c.variables[o.a], c.variables[o.b]} {
			m.aliased[name] = true
			m.set(name, UnknownValue())
		}
	case opTaint:
		m.taint()
	case opBinary:
		return binaryOps[o.apply](m.eval(c, o.a), m.eval(c, o.b))
	case opLogic:
		return m.logic(c, o.logic, o.a, o.b)
	case opCoalesce:
		if left := m.eval(c, o.a); left.kind != Null {
			return left
		}
		return m.eval(c, o.b)
	case opConcat:
		return concat(m.eval(c, o.a), m.eval(c, o.b))
	case opUnary:
		return unaryOps[o.apply](m.eval(c, o.a))
	case opCast:
		return casts[o.apply](m.eval(c, o.a))
	case opTernary:
		return m.ternary(c, o.a, o.b, o.c)
	case opMatch:
		return m.match(c, c.kids[o.a:], o.b, o.c)
	case opCall:
		return m.call(c, o)
	case opMember:
		return m.member(c, o)
	case opDiscard:
		for _, k := range c.kids[o.a : o.a+o.b] {
			m.eval(c, k)
		}
	}
	return UnknownValue()
}

func (m *machine) assignItem(c *code, name string, path []int32, value int32) Value {
	keys, certain := make([]Value, len(path)), true
	for i, key := range path {
		if key != noOp {
			keys[i] = m.eval(c, key)
			certain = certain && keys[i].kind != Unknown
		}
	}
	v := m.eval(c, value)
	if !certain {
		// Any item may be another now.
		m.set(name, UnknownValue())
		return v
	}
	b, ok := m.built[name]
	if !ok {
		held := m.variable(name)
		if held.kind != Null && held.kind != Array {
			m.set(name, UnknownValue())
			return v
		}
		b = &built{NewArrayBuilderFrom(held, m.opts.IndexRule), held.entryWeight()}
	}
	m.item(&b.ArrayBuilder, path, keys, v)
	m.undecided = m.undecided || b.undecided
	if b.weight += v.entryWeight() + len(path); b.weight > m.limit {
		m.set(name, UnknownValue())
		return v
	}
	if m.built == nil {
		m.built = map[string]*built{}
	}
	m.built[name] = b
	return v
}

// item gives an item a value, that of a list of keys being in an array within the array.
func (m *machine) item(b *ArrayBuilder, path []int32, keys []Value, v Value) {
	if len(path) > 1 {
		held := Value{}
		if path[0] != noOp {
			held = b.held(keys[0])
		}
		switch held.kind {
		case Null, Array:
			inner := NewArrayBuilderFrom(held, m.opts.IndexRule)
			m.item(&inner, path[1:], keys[1:], v)
			m.undecided = m.undecided || inner.undecided
			v = inner.Value()
		default:
			v = UnknownValue()
		}
	}
	if path[0] == noOp {
		b.Push(v)
		return
	}
	b.Set(keys[0], v)
}

func (m *machine) interpolated(c *code, parts []int32) Value {
	var b strings.Builder
	for _, part := range parts {
		text, ok := m.eval(c, part).StringCast()
		if !ok {
			return UnknownValue()
		}
		if b.Len()+len(text) > maxText {
			return UnknownValue()
		}
		b.WriteString(text)
	}
	return StringValue(b.String())
}

func (m *machine) array(c *code, entries []entry) Value {
	b := NewArrayBuilder(len(entries), m.opts.IndexRule)
	weight := 0
	for _, e := range entries {
		value := m.eval(c, e.value)
		if weight += value.entryWeight(); weight > m.limit {
			return UnknownValue()
		}
		switch {
		case e.unpack:
			b.Merge(value)
		case e.key == noOp:
			b.Push(value)
		default:
			b.Set(m.eval(c, e.key), value)
		}
	}
	m.undecided = m.undecided || b.undecided
	return b.Value()
}

func (m *machine) layout(c *code, entries []entry, template Value) Value {
	items := make([]Item, len(template.items))
	for _, e := range entries {
		value := m.eval(c, e.value)
		if e.slot != noSlot {
			items[e.slot] = Item{Key: template.items[e.slot].Key, Value: value}
		}
	}
	if v := arrayValue(items, template.partial); int(v.weight) <= m.limit {
		return v
	}
	return UnknownValue()
}

func (m *machine) dim(c *code, array, dim int32) Value {
	container := m.eval(c, array)
	switch container.kind {
	case Null:
		return Value{}
	case Array:
		key := arrayKey(m.eval(c, dim))
		if key.kind != Int && key.kind != String {
			return UnknownValue()
		}
		if v, ok := container.item(key); ok {
			return v
		}
		if container.Complete() {
			return Value{}
		}
	}
	return UnknownValue()
}

func (m *machine) logic(c *code, op logicOp, left, right int32) Value {
	l, leftKnown := m.eval(c, left).BoolCast()
	if leftKnown && op.decidedBy(l) {
		return BoolValue(l)
	}
	r, rightKnown := m.eval(c, right).BoolCast()
	switch {
	case !rightKnown:
		return UnknownValue()
	case op.decidedBy(r):
		return BoolValue(r)
	case !leftKnown:
		return UnknownValue()
	case op == logicXor:
		return BoolValue(l != r)
	}
	return BoolValue(l)
}

func (m *machine) ternary(c *code, cond, then, otherwise int32) Value {
	condition := m.eval(c, cond)
	whenTrue := func() Value {
		if then == noOp {
			return condition
		}
		return m.eval(c, then)
	}
	truth, known := condition.BoolCast()
	switch {
	case known && truth:
		return whenTrue()
	case known:
		return m.eval(c, otherwise)
	}
	t, f := whenTrue(), m.eval(c, otherwise)
	if same, sure := identical(t, f); sure && same {
		return t
	}
	return UnknownValue()
}

func (m *machine) match(c *code, kids []int32, arms, fallback int32) Value {
	subject := m.eval(c, kids[0])
	at := 1
	for range arms {
		conds := int(kids[at])
		body := kids[at+conds+1]
		for _, cond := range kids[at+1 : at+conds+1] {
			same, known := identical(subject, m.eval(c, cond))
			if !known {
				return UnknownValue()
			}
			if same {
				return m.eval(c, body)
			}
		}
		at += conds + 2
	}
	if fallback == noOp {
		return UnknownValue()
	}
	return m.eval(c, fallback)
}

func (m *machine) call(c *code, o *op) Value {
	fn, ok := m.opts.Functions[string(c.keys[o.c:o.d])]
	if !ok {
		return UnknownValue()
	}
	return m.callWith(c, o, fn)
}

func (m *machine) callWith(c *code, o *op, fn Function) Value {
	return m.withArgs(c, o, func(args []Value) Value {
		if !fn.accepts(len(args)) {
			return UnknownValue()
		}
		return fn.Call(args)
	})
}

func (m *machine) withArgs(c *code, o *op, call func(args []Value) Value) Value {
	if m.argStack == nil {
		m.argStack = make([]Value, 0, argStackSize)
	}
	mark, weight := len(m.argStack), 0
	for _, arg := range c.kids[o.a : o.a+o.b] {
		value := m.eval(c, arg)
		m.argStack, weight = append(m.argStack, value), weight+int(value.weight)
	}
	result := UnknownValue()
	if o.whole && weight <= m.limit {
		result = call(m.argStack[mark:])
	}
	clear(m.argStack[mark:])
	m.argStack = m.argStack[:mark]
	return result
}
