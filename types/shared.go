package types

const (
	sharedAfter   = 1 << 12
	reusedRelated = 1 << 14
)

type shared struct {
	steps int
	done  map[Type]Type
}

func (s *shared) seen(t Type) (Type, bool) {
	s.steps++
	if s.steps <= sharedAfter {
		return Type{}, false
	}
	done, ok := s.done[t]
	return done, ok
}

func (s *shared) keep(t, done Type) {
	if s.steps <= sharedAfter {
		return
	}
	if s.done == nil {
		s.done = map[Type]Type{}
	}
	s.done[t] = done
}

type copying struct {
	shared
	depth int
}

type typePair struct {
	x, y Type
	dst  *Arena
	mode checkMode
}

type checkMode struct {
	accepting, normalizing, covariant bool
	strictMixed                       StrictMixed
}

type related struct {
	steps     int
	contained map[typePair]bool
	met       map[typePair]Type
}

func (r *related) forget() {
	if r.steps > sharedAfter {
		r.contained, r.met = emptied(r.contained), emptied(r.met)
	}
	r.steps = 0
}

func emptied[V any](held map[typePair]V) map[typePair]V {
	if len(held) > reusedRelated {
		return nil
	}
	clear(held)
	return held
}

func keepRelated[V any](held *map[typePair]V, pair typePair, v V) {
	if *held == nil {
		*held = map[typePair]V{}
	}
	(*held)[pair] = v
}

func (c *Checker) mode() checkMode {
	return checkMode{accepting: c.accepting, normalizing: c.normalizing, covariant: c.covariant, strictMixed: c.strictMixed}
}

func (c *Checker) remembers() bool {
	c.related.steps++
	return c.related.steps > sharedAfter && len(c.assumed) == 0
}

// Relation keeps what the checker finds out about pairs of types until it is
// done, for work that relates the same types again and again.
type Relation struct{ checker *Checker }

func (c *Checker) Relate() Relation {
	c.enter()
	return Relation{c}
}

func (a *Arena) Relate() Relation {
	if a.norm == nil || a.norm.scratch == nil {
		return Relation{}
	}
	return a.norm.Relate()
}

func (r Relation) Done() {
	if r.checker != nil {
		r.checker.leave()
	}
}
