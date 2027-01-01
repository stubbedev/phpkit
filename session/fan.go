package session

import (
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// fan is the members that a use may be of where it may be of many: those that override one, or
// all methods of a name. The uses that may be of the same ones share a fan, as a project can have
// as many uses of a name as it has classes with it.
type fan struct {
	members []member
	// all tells whether these are all, as codex.Codebase.Subtypes does.
	all bool
}

// member is what a fan leads to, how surely, and what a framework takes it for, if one leads there.
type member struct {
	code      uint32
	kind      calling.Kind
	certainty Certainty
	_         [2]byte
}

func (f *fan) has(code uint32) bool {
	return slices.ContainsFunc(f.members, func(m member) bool { return m.code == code })
}

// fanKey tells what a fan is of: the members that override that of a Class, or without one the
// methods of the Name. Called adds what __call runs in place of a method that a class lacks.
type fanKey struct {
	class, name string
	kind        symbols.MemberKind
	called      bool
}

// packedFanKey is a fanKey with its texts by their numbers among the names of the code.
type packedFanKey struct {
	class, name uint32
	kind        symbols.MemberKind
	called      bool
	_           [2]byte
}

// fans finds each fan of a project once, and numbers what they are of. Files are read side by side.
type fans struct {
	codes *codeTable
	lock  sync.RWMutex
	keys  numbered[packedFanKey]
	// known are the fans by the number of their keys.
	known []*fan
}

func (f *fans) of(key fanKey, in Declarations) (number uint32, held *fan) {
	packed := f.codes.packKey(key)
	f.lock.RLock()
	number, known := f.keys.find(packed)
	if known {
		held = f.known[number]
	}
	f.lock.RUnlock()
	if known {
		return number, held
	}
	made := key.fan(in, f.codes)
	f.lock.Lock()
	defer f.lock.Unlock()
	if number = f.keys.number(packed); int(number) == len(f.known) {
		f.known = append(f.known, &made)
	}
	return number, f.known[number]
}

func (t *codeTable) packKey(key fanKey) packedFanKey {
	t.numbering.Lock()
	defer t.numbering.Unlock()
	return packedFanKey{class: t.names.number(key.class), name: t.names.number(key.name), kind: key.kind, called: key.called}
}

func (t *codeTable) unpackKey(key packedFanKey) fanKey {
	t.numbering.Lock()
	defer t.numbering.Unlock()
	return fanKey{class: t.names.all[key.class], name: t.names.all[key.name], kind: key.kind, called: key.called}
}

// renew finds the fans again that may be others since a change, or all where nothing is told of it, and tells by their numbers
// of which another one was made.
func (f *fans) renew(in Declarations, since *codex.Changed) (others []bool) {
	others = make([]bool, len(f.known))
	var again []int
	for i := range f.known {
		if since == nil || f.codes.unpackKey(f.keys.all[i]).changes(since) {
			again = append(again, i)
		}
	}
	parallel.Ordered(len(again), func(i int) fan { return f.codes.unpackKey(f.keys.all[again[i]]).fan(in, f.codes) }, func(i int, made fan) {
		if at := again[i]; !made.same(f.known[at]) {
			f.known[at], others[at] = &made, true
		}
	})
	return others
}

// changes tells whether the fan may be another one.
func (k fanKey) changes(since *codex.Changed) bool {
	if k.class != token.TextNone {
		return since.Overriding(k.class, k.kind, k.name)
	}
	return since.Having(k.name) || k.called && since.Having(token.TextCall)
}

func (f *fan) same(other *fan) bool {
	return f.all == other.all && slices.Equal(f.members, other.members)
}

func (k fanKey) fan(in Declarations, codes *codeTable) (made fan) {
	seen := map[uint32]struct{}{}
	add := func(look codex.Lookup) {
		code := codes.number(codeOfMember(look.Declaring(), look.Member()))
		if _, twice := seen[code]; !twice {
			seen[code] = struct{}{}
			made.members = append(made.members, member{code: code})
		}
	}
	if k.class != token.TextNone {
		overrides, all := in.Overrides(k.class, k.kind, k.name)
		for _, look := range overrides {
			add(look)
		}
		made.all = all
		return made
	}
	classes, all := in.Having(k.name)
	if k.called {
		others, _ := in.Having(token.TextCall)
		classes = slices.Concat(classes, others)
	}
	for _, class := range classes {
		look, ok := class.Method(k.name)
		if !ok && k.called {
			look, ok = class.Method(token.TextCall)
		}
		if ok {
			add(look)
		}
	}
	made.all = all
	return made
}
