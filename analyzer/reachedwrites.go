package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
)

// writerKey names a method a class runs, and the one file whose bodies may be
// read to learn what it lends, if there is such a limit.
type writerKey struct {
	calleeKey
	in *codex.File
}

// writer is what a method and those it calls write. While the methods it calls
// are walked, lowest is the oldest method still walked that they reach.
type writer struct {
	ownWrites
	lends  bool
	lowest int
}

func (w *writer) walked() bool { return w.lowest == missing }

type writers struct {
	places  map[writerKey]int
	found   []writer
	walking []int
}

func (w *writers) reset() {
	clear(w.places)
	clear(w.found)
	w.found = w.found[:0]
}

func (w *ownWrites) join(x ownWrites) {
	if x.unknown {
		*w = ownWrites{unknown: true}
		return
	}
	w.escapes = w.escapes || x.escapes
	if len(w.properties) == 0 {
		w.properties = slices.Clip(x.properties)
		return
	}
	w.properties = addNames(w.properties, slices.Values(x.properties))
}

// callsWrite adds what calls to methods of a class come to write.
func (a *Analyzer) callsWrite(class codex.Class, calls []ownCall, in *codex.File, own *ownWrites) {
	for _, call := range calls {
		if own.unknown {
			return
		}
		if !walkable(class, call.look) {
			own.escapes = true
			continue
		}
		own.escapes = own.escapes || !call.exact && !runsExactly(declared{member: call.look.Member(), class: class})
		own.join(a.methodWriters.found[a.writerOf(class, call.look, in)].ownWrites)
	}
}

func walkable(class codex.Class, look codex.Lookup) bool {
	m := look.Member()
	return ownCode(class, look) && m.Flags()&symbols.Abstract == 0 && m.Origin() != codex.PseudoMethod
}

func (a *Analyzer) writerOf(class codex.Class, look codex.Lookup, in *codex.File) int {
	w, m := &a.methodWriters, look.Member()
	key := writerKey{class: class.Name(), member: m, in: in}
	if at, ok := w.places[key]; ok {
		if w.found[at].lends {
			a.readsTwin(class.Decl().File())
		}
		return at
	}
	at, depth := len(w.found), len(w.walking)
	w.places[key], w.found, w.walking = at, append(w.found, writer{}), append(w.walking, at)
	own := writer{lends: m.LendsProperties(), lowest: depth}
	own.bodyWrites(class, look, func(k codex.Class, method codex.Lookup) calleeWrites {
		if in != nil && method.Member().File() != in {
			return calleeWrites{unnamed: true}
		}
		return a.calleeWritesOf(k, method)
	})
	own.escapes = own.escapes || m.Body()&codex.RunsOutside != 0
	w.found[at] = own
	for name := range m.Calls() {
		if own.unknown {
			break
		}
		called, ok := class.Method(name)
		if !ok || !walkable(class, called) {
			own.escapes = true
			continue
		}
		own.escapes = own.escapes || !runsExactly(declared{member: called.Member(), class: class})
		next := &w.found[a.writerOf(class, called, in)]
		if !next.walked() {
			own.lowest = min(own.lowest, next.lowest)
		}
		own.lends = own.lends || next.lends
		own.join(next.ownWrites)
		w.found[at] = own
	}
	if own.lowest < depth {
		return at
	}
	own.lowest = missing
	for _, together := range w.walking[depth:] {
		w.found[together] = own
	}
	w.walking = w.walking[:depth]
	return at
}
