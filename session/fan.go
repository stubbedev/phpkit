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

// fans finds each fan of a project once. Files are read side by side.
type fans struct {
	codes *codeTable
	known sync.Map
}

func (f *fans) of(key fanKey, in Declarations) *fan {
	if known, ok := f.known.Load(key); ok {
		return known.(*fan)
	}
	made := key.fan(in, f.codes)
	known, _ := f.known.LoadOrStore(key, &made)
	return known.(*fan)
}

// renew finds the fans again, and gives those of which another one was made.
func (f *fans) renew(in Declarations) map[fanKey]struct{} {
	var keys []fanKey
	var known []*fan
	for key, held := range f.known.Range {
		keys, known = append(keys, key.(fanKey)), append(known, held.(*fan))
	}
	others := map[fanKey]struct{}{}
	parallel.Ordered(len(keys), func(i int) fan { return keys[i].fan(in, f.codes) }, func(i int, made fan) {
		if !made.same(known[i]) {
			f.known.Store(keys[i], &made)
			others[keys[i]] = struct{}{}
		}
	})
	return others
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
