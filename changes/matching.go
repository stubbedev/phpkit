package changes

import (
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

// matching finds for each member of one version the same in the other.
type matching struct {
	before, after []*piece
	changes       []Change
}

// pair takes two pieces for the same member and notes what of it is another.
func (m *matching) pair(was, is *piece) {
	was.paired, is.paired = true, true
	var parts Parts
	if was.signature != is.signature {
		parts |= Signature
	}
	if was.body != is.body {
		parts |= Body
	}
	x, y := keyOf(was.Symbol), keyOf(is.Symbol)
	if x.Name != y.Name {
		parts |= Name
	}
	if was.Path != is.Path || x.Class != y.Class {
		parts |= Place
	}
	if parts != 0 {
		m.changes = append(m.changes, Change{Before: was.Member, After: is.Member, Parts: parts})
	}
}

// keyOf gives the same for all spellings of a symbol that PHP takes for the same.
func keyOf(s session.Symbol) session.Symbol {
	s.Class = token.ToLowerASCII(s.Class)
	switch s.Kind {
	case session.SymbolClass, session.SymbolFunction, session.SymbolMethod:
		s.Name = token.ToLowerASCII(s.Name)
	}
	return s
}

func (m *matching) match() {
	type inFile struct {
		path string
		of   session.Symbol
	}
	unique(m, func(p *piece) (inFile, bool) { return inFile{p.Path, keyOf(p.Symbol)}, p.Symbol != session.Symbol{} })
	unique(m, func(p *piece) (session.Symbol, bool) { return keyOf(p.Symbol), p.Symbol != session.Symbol{} })
	was := m.renamedClasses()
	type inClass struct {
		class     string
		kind      session.SymbolKind
		name      string
		signature string
		body      string
	}
	classOf := func(p *piece) string {
		class := token.ToLowerASCII(p.Symbol.Class)
		if old, renamed := was[p.Symbol.Class]; renamed {
			class = token.ToLowerASCII(old)
		}
		return class
	}
	unique(m, func(p *piece) (inClass, bool) {
		return inClass{class: classOf(p), kind: p.Symbol.Kind, name: keyOf(p.Symbol).Name}, p.Symbol.Class != token.TextNone
	})
	unique(m, func(p *piece) (inClass, bool) {
		return inClass{class: classOf(p), kind: p.Symbol.Kind, signature: p.signature, body: p.body}, p.Symbol.Class != token.TextNone && (p.Symbol.Kind != session.SymbolMethod || p.does())
	})
	unique(m, func(p *piece) (inClass, bool) {
		return inClass{kind: p.Symbol.Kind, name: p.lastName(), signature: p.signature, body: p.body}, p.does() && p.Symbol != session.Symbol{}
	})
	unique(m, func(p *piece) (inClass, bool) {
		return inClass{kind: p.Symbol.Kind, signature: p.signature, body: p.body}, p.does()
	})
	for _, p := range m.before {
		if !p.paired && !p.isBlank() {
			m.changes = append(m.changes, Change{Before: p.Member})
		}
	}
	for _, p := range m.after {
		if !p.paired && !p.isBlank() {
			m.changes = append(m.changes, Change{After: p.Member})
		}
	}
}

// unique pairs what is left by a key that only one piece of each version has.
func unique[K comparable](m *matching, key func(*piece) (K, bool)) {
	type two struct {
		was, is *piece
		many    bool
	}
	by := map[K]two{}
	take := func(pieces []*piece, side func(*two) **piece) {
		for _, p := range pieces {
			if p.paired {
				continue
			}
			k, ok := key(p)
			if !ok {
				continue
			}
			held := by[k]
			at := side(&held)
			held.many = held.many || *at != nil
			*at = p
			by[k] = held
		}
	}
	take(m.before, func(t *two) **piece { return &t.was })
	take(m.after, func(t *two) **piece { return &t.is })
	for _, p := range m.before {
		if p.paired {
			continue
		}
		if k, ok := key(p); ok {
			if held := by[k]; held.was == p && held.is != nil && !held.many {
				m.pair(held.was, held.is)
			}
		}
	}
}

// renamedClasses pairs the classes that are left with those that have at least half of their
// members, as they are, and gives the old name of each new one.
func (m *matching) renamedClasses() map[string]string {
	type content struct {
		kind                  session.SymbolKind
		name, signature, body string
	}
	members := func(pieces []*piece) (classes []*piece, of map[string]map[content]struct{}) {
		of = map[string]map[content]struct{}{}
		for _, p := range pieces {
			if !p.paired && p.Symbol.Kind == session.SymbolClass && p.Symbol.Name != token.TextNone {
				classes = append(classes, p)
				of[p.Symbol.Name] = map[content]struct{}{}
			}
		}
		for _, p := range pieces {
			if held, ok := of[p.Symbol.Class]; ok {
				held[content{p.Symbol.Kind, keyOf(p.Symbol).Name, p.signature, p.body}] = struct{}{}
			}
		}
		return classes, of
	}
	removed, had := members(m.before)
	added, has := members(m.after)
	// alike counts the members two classes share, and one more where they have the same last name
	// or are declared the same.
	alike := func(was, is *piece) (score int, enough bool) {
		x, y := had[was.Symbol.Name], has[is.Symbol.Name]
		for c := range x {
			if _, ok := y[c]; ok {
				score++
			}
		}
		enough = 2*score >= max(len(x), len(y))
		if was.lastName() == is.lastName() {
			score++
		} else if len(x)+len(y) == 0 {
			return score, false
		}
		if was.signature == is.signature {
			score++
		}
		return score, enough && score > 0
	}
	best := func(of *piece, among []*piece, score func(of, other *piece) (int, bool)) (found *piece) {
		most := 0
		for _, other := range among {
			n, enough := score(of, other)
			switch {
			case !enough || n < most:
			case n == most:
				found = nil
			default:
				found, most = other, n
			}
		}
		return found
	}
	old := map[string]string{}
	for _, was := range removed {
		is := best(was, added, alike)
		if is == nil || is.paired || best(is, removed, func(is, was *piece) (int, bool) { return alike(was, is) }) != was {
			continue
		}
		m.pair(was, is)
		old[is.Symbol.Name] = was.Symbol.Name
	}
	return old
}
