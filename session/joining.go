package session

import (
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

// join leads each trigger to what is registered for it.
func (g *Graph) join() {
	if g.joined {
		return
	}
	paths := slices.Sorted(maps.Keys(g.unjoined))
	if g.joinsAnew {
		paths = slices.Sorted(maps.Keys(g.told))
	}
	clear(g.unjoined)
	g.joined, g.joinsAnew = true, false
	if !slices.ContainsFunc(paths, func(path string) bool { return len(g.told[path].asked) > 0 }) {
		return
	}
	g.s.Read(func(in Declarations) {
		j := newJoining(&g.codes, in, g.registered)
		found := newFoundEdges()
		for _, path := range paths {
			for _, a := range g.told[path].asked {
				on := g.subjects.all[a.on]
				if answers := j.answersOf(calling.Trigger{Kind: a.kind, On: on, Certainty: a.certainty}); len(answers.members) > 0 {
					found.add(g.codes.at(a.of).Symbol, graphEdge{fan: answers, at: a.at, by: Framework, on: on})
				}
			}
			g.take(g.triggered, path, found)
			found.reset()
		}
	})
}

// registersOther tells whether one of the files that are not joined registers something else than it did.
func (g *Graph) registersOther() bool {
	for path, before := range g.unjoined {
		if !slices.EqualFunc(before, g.told[path].registered, registeredCall.runsAs) {
			return true
		}
	}
	return false
}

// runsAs tells whether the same triggers have two calls run the same.
func (c registeredCall) runsAs(other registeredCall) bool {
	leads := func(c registeredCall) calling.Trigger {
		if c.Leads == nil {
			return calling.Trigger{}
		}
		t := *c.Leads
		t.At = ast.Span{}
		return t
	}
	return c.Kind == other.Kind && c.On == other.On && c.Certainty == other.Certainty && c.to == other.to && (c.Leads == nil) == (other.Leads == nil) && leads(c) == leads(other)
}

// joining finds what triggers run, each kind and subject once.
type joining struct {
	codes   *codeTable
	in      Declarations
	above   map[string][]string
	byKind  [calling.NumKinds]registrations
	answers map[calling.Trigger]*fan
}

// registrations are those of a kind, in the order in which they were found, with their places by
// the class that each is for and by all that this class is or extends. Classless are for any.
type registrations struct {
	all       []*registeredCall
	classless []uint32
	ofClass   map[string][]uint32
	below     map[string][]uint32
}

func newJoining(codes *codeTable, in Declarations, registered []*registeredCall) *joining {
	j := &joining{codes: codes, in: in, above: map[string][]string{}, answers: map[calling.Trigger]*fan{}}
	for i := range j.byKind {
		j.byKind[i].ofClass, j.byKind[i].below = map[string][]uint32{}, map[string][]uint32{}
	}
	for _, r := range registered {
		of := &j.byKind[r.Kind]
		at := uint32(len(of.all))
		of.all = append(of.all, r)
		if r.On.Class == token.TextNone {
			of.classless = append(of.classless, at)
			continue
		}
		above := j.isOrExtends(r.On.Class)
		of.ofClass[above[0]] = append(of.ofClass[above[0]], at)
		for _, class := range above {
			of.below[class] = append(of.below[class], at)
		}
	}
	return j
}

// isOrExtends gives the class and all that it extends, in lower case, by the names that they are
// declared with. The first is the class itself.
func (j *joining) isOrExtends(class string) []string {
	above, known := j.above[class]
	if known {
		return above
	}
	k, declared := j.in.Class(class)
	if !declared {
		above = []string{token.ToLowerASCII(class)}
	} else {
		above = []string{token.ToLowerASCII(k.Name())}
		for ancestor := range k.Ancestors() {
			above = append(above, token.ToLowerASCII(ancestor.Name()))
		}
	}
	j.above[class] = above
	return above
}

func (j *joining) isBelow(class, of string) bool {
	return slices.Contains(j.isOrExtends(class), j.isOrExtends(of)[0])
}

// matching gives the places of the registrations that a subject may be of, in their order.
func (j *joining) matching(of *registrations, on calling.Subject) []uint32 {
	if on.Class == token.TextNone {
		if !on.Open {
			return of.classless
		}
		every := make([]uint32, len(of.all))
		for i := range every {
			every[i] = uint32(i)
		}
		return every
	}
	above := j.isOrExtends(on.Class)
	places := slices.Concat(of.classless, of.below[above[0]])
	for _, class := range above {
		places = append(places, of.ofClass[class]...)
	}
	slices.Sort(places)
	return slices.Compact(places)
}

func (j *joining) answersOf(t calling.Trigger) *fan {
	t.At = ast.Span{}
	found, known := j.answers[t]
	if known {
		return found
	}
	// What leads back to itself has no more answers than it had.
	found = &fan{all: true}
	j.answers[t] = found
	at := map[uint32]int{}
	add := func(a member) {
		if i, twice := at[a.code]; twice {
			found.members[i].certainty = min(found.members[i].certainty, a.certainty)
			return
		}
		at[a.code] = len(found.members)
		found.members = append(found.members, a)
	}
	of := &j.byKind[t.Kind]
	for _, place := range j.matching(of, t.On) {
		r := of.all[place]
		match, ok := r.On.MatchedBy(t.On, j.isBelow)
		if !ok {
			continue
		}
		certainty := max(match, r.Certainty, t.Certainty)
		if r.Leads == nil {
			add(member{code: j.codes.number(r.to), kind: r.Kind, certainty: certainty})
			continue
		}
		for _, further := range j.answersOf(*r.Leads).members {
			further.certainty = max(further.certainty, certainty)
			add(further)
		}
	}
	return found
}
