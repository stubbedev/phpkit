package analyzer

import "slices"

type loopTarget struct {
	breaks    int
	continues int
}

type jumps struct {
	returned int
	thrown   int
	from     int
}

const emptySet = 0

func (w *writeFlow) resolve() {
	base := uint32(0)
	for i := range w.names {
		w.names[i].base = base
		base += w.names[i].slots
	}
	w.markers = base
	w.width = (int(base) + len(w.writes) + wordBits - 1) / wordBits
	w.open()
	w.run(rootFlow, w.open(), jumps{returned: emptySet, thrown: emptySet})
}

func (w *writeFlow) open() int {
	at := len(w.sets)
	w.sets = slices.Grow(w.sets, w.width)[:at+w.width]
	clear(w.sets[at:])
	return at
}

func (w *writeFlow) set(at int) []uint64 { return w.sets[at : at+w.width] }

func (w *writeFlow) copy(from int) int {
	at := w.open()
	copy(w.set(at), w.set(from))
	return at
}

func (w *writeFlow) assignSet(to, from int) { copy(w.set(to), w.set(from)) }

func (w *writeFlow) join(to, from int) (grown bool) {
	dst, src := w.set(to), w.set(from)
	for i, word := range src {
		grown = grown || word&^dst[i] != 0
		dst[i] |= word
	}
	return grown
}

func (w *writeFlow) has(set int, bit uint32) bool {
	return w.sets[set+int(bit/wordBits)]&(1<<(bit%wordBits)) != 0
}

func (w *writeFlow) put(set int, bit uint32) { w.sets[set+int(bit/wordBits)] |= 1 << (bit % wordBits) }

func (w *writeFlow) drop(set int, bit uint32) {
	w.sets[set+int(bit/wordBits)] &^= 1 << (bit % wordBits)
}

func (w *writeFlow) run(id uint32, live int, to jumps) {
	mark, targets := len(w.sets), len(w.targets)
	defer func() { w.sets, w.targets = w.sets[:mark], w.targets[:targets] }()
	n := w.nodes[id]
	switch n.kind {
	case flowSequence, flowDefault:
		for child := n.last; child != 0; child = w.nodes[child].prev {
			w.run(child, live, to)
		}
	case flowChoice:
		w.choice(n, live, to)
	case flowLoop, flowRepeat:
		w.runLoop(n, live, to)
	case flowSwitch:
		w.runSwitch(n, live, to)
	case flowTry:
		w.runTry(n, live, to)
	case flowArrow:
		w.runArrow(n, live)
	case flowReturn:
		w.assignSet(live, to.returned)
		w.join(live, to.thrown)
	case flowBreak, flowContinue:
		w.runJump(n, live, to)
	case flowThrow, flowStop:
		w.assignSet(live, to.thrown)
	case flowDoubt:
		w.doubt(live)
	default:
		w.join(live, to.thrown)
		w.access(n, live)
		w.join(live, to.thrown)
	}
}

func (w *writeFlow) access(n flowNode, live int) {
	switch n.kind {
	case flowRead:
		w.observe(n.name, n.slot, live)
	case flowReadAll:
		for name := range w.names {
			w.names[name].read = true
			w.observe(uint32(name), slotWhole, live)
		}
	case flowDoubtName:
		w.put(live, w.names[n.name].base+slotDoubt)
	case flowDiscard:
		w.kill(n.name, live)
	case flowWrite:
		w.written(n.slot, live)
	}
}

func (w *writeFlow) observe(name, slot uint32, live int) {
	base := w.names[name].base
	w.put(live, base+slotContainer)
	if slot != slotWhole {
		w.put(live, base+slot)
		return
	}
	for s := slotUnknown; s < w.names[name].slots; s++ {
		w.put(live, base+s)
	}
}

func (w *writeFlow) kill(name uint32, live int) {
	base := w.names[name].base
	for s := range w.names[name].slots {
		w.drop(live, base+s)
	}
	for id := w.names[name].writes; id != 0; id = w.writes[id-1].next {
		w.drop(live, w.markers+id-1)
	}
}

func (w *writeFlow) written(id uint32, live int) {
	write := &w.writes[id]
	name := w.names[write.name]
	whole := write.slot == slotWhole
	switch {
	case whole:
		write.observed = write.observed || w.anySlot(name, slotContainer, live)
	case write.slot == slotUnknown:
		write.observed = write.observed || w.anySlot(name, slotUnknown, live)
	default:
		write.observed = write.observed || w.has(live, name.base+write.slot)
	}
	write.doubtful = write.doubtful || w.has(live, name.base+slotDoubt)
	for other := name.writes; other != 0; other = w.writes[other-1].next {
		replacing := w.writes[other-1]
		if other-1 != id && replacing.replaces && (replacing.slot == slotWhole || replacing.slot == write.slot) && w.has(live, w.markers+other-1) {
			write.overwritten = true
		}
	}
	if !write.replaces {
		return
	}
	if whole {
		w.kill(write.name, live)
	} else {
		w.drop(live, name.base+write.slot)
		for other := name.writes; other != 0; other = w.writes[other-1].next {
			if w.writes[other-1].slot == write.slot {
				w.drop(live, w.markers+other-1)
			}
		}
	}
	w.put(live, w.markers+id)
}

func (w *writeFlow) anySlot(name writtenName, from uint32, live int) bool {
	for s := from; s < name.slots; s++ {
		if w.has(live, name.base+s) {
			return true
		}
	}
	return false
}

func (w *writeFlow) doubt(live int) {
	for i, write := range w.writes {
		if marker := w.markers + uint32(i); w.has(live, marker) {
			w.drop(live, marker)
			w.put(live, w.names[write.name].base+slotDoubt)
		}
	}
}

func (w *writeFlow) choice(n flowNode, live int, to jumps) {
	next, joined := w.copy(live), w.open()
	for child := n.last; child != 0; child = w.nodes[child].prev {
		w.assignSet(live, next)
		w.run(child, live, to)
		w.join(joined, live)
	}
	w.assignSet(live, joined)
}

func (w *writeFlow) runLoop(n flowNode, live int, to jumps) {
	update := n.last
	body := w.nodes[update].prev
	cond := w.nodes[body].prev
	next, head, step := w.copy(live), w.open(), w.open()
	w.targets = append(w.targets, loopTarget{breaks: next, continues: step})
	for grown := true; grown; {
		w.assignSet(step, head)
		w.run(update, step, to)
		w.assignSet(live, step)
		w.run(body, live, to)
		if n.kind == flowRepeat {
			grown = w.repeats(head, live, next)
			continue
		}
		w.join(live, next)
		w.run(cond, live, to)
		grown = w.join(head, live)
	}
	if n.kind == flowLoop {
		w.assignSet(live, head)
	}
}

func (w *writeFlow) repeats(head, body, next int) bool {
	grown := w.join(head, body)
	return w.join(head, next) || grown
}

func (w *writeFlow) runSwitch(n flowNode, live int, to jumps) {
	next, unmatched := w.copy(live), w.copy(live)
	entries := len(w.sets)
	w.targets = append(w.targets, loopTarget{breaks: next, continues: next})
	subject := n.last
	for w.nodes[subject].prev != 0 {
		body := subject
		cond := w.nodes[body].prev
		w.run(body, live, to)
		w.copy(live)
		if w.nodes[cond].kind == flowDefault {
			w.assignSet(unmatched, live)
		}
		subject = w.nodes[cond].prev
	}
	entry := entries
	for body := n.last; body != subject; {
		cond := w.nodes[body].prev
		if w.nodes[cond].kind != flowDefault {
			w.join(unmatched, entry)
			w.run(cond, unmatched, to)
		}
		entry += w.width
		body = w.nodes[cond].prev
	}
	w.run(subject, unmatched, to)
	w.assignSet(live, unmatched)
}

func (w *writeFlow) runTry(n flowNode, live int, to jumps) {
	finally := n.last
	after := func(set int) int {
		at := w.copy(set)
		w.run(finally, at, to)
		return at
	}
	count := len(w.targets)
	inner := jumps{returned: after(to.returned), thrown: after(to.thrown), from: count}
	w.run(finally, live, to)
	normal := w.copy(live)
	destination := len(w.sets)
	for _, outer := range w.targets[to.from:count] {
		after(outer.breaks)
		after(outer.continues)
	}
	for range count - to.from {
		w.targets = append(w.targets, loopTarget{breaks: destination, continues: destination + w.width})
		destination += 2 * w.width
	}
	caught := inner
	caught.thrown = w.copy(inner.thrown)
	child := w.nodes[finally].prev
	for ; w.nodes[child].prev != 0; child = w.nodes[child].prev {
		w.assignSet(live, normal)
		w.run(child, live, inner)
		w.join(caught.thrown, live)
	}
	w.doubt(caught.thrown)
	w.assignSet(live, normal)
	w.join(live, caught.thrown)
	w.run(child, live, caught)
	w.join(live, caught.thrown)
}

func (w *writeFlow) runArrow(n flowNode, live int) {
	inner := w.open()
	param := n.last
	for ; w.nodes[param].prev != 0; param = w.nodes[param].prev {
		if output := w.nodes[param]; output.kind == flowRead {
			w.access(output, inner)
		}
	}
	outputs := w.copy(inner)
	w.run(param, inner, jumps{returned: outputs, thrown: emptySet, from: len(w.targets)})
	for param := n.last; w.nodes[param].prev != 0; param = w.nodes[param].prev {
		w.kill(w.nodes[param].name, inner)
	}
	for i, write := range w.writes {
		w.drop(inner, w.markers+uint32(i))
		w.drop(inner, w.names[write.name].base+slotDoubt)
	}
	w.join(live, inner)
}

func (w *writeFlow) runJump(n flowNode, live int, to jumps) {
	target := emptySet
	if at := len(w.targets) - int(n.slot); at >= to.from {
		target = w.targets[at].breaks
		if n.kind == flowContinue {
			target = w.targets[at].continues
		}
	}
	w.assignSet(live, target)
	w.join(live, to.thrown)
}
