package session

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/types"
)

// takeOut takes out what the code of a file passes, to compare it with what it does after a change.
func (r *renders) takeOut(path string, had map[passingOf]*passing) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, of := range passingsOf(path) {
		if p, known := r.passed[of]; known && p.read.Load() {
			had[of] = p
		}
	}
	r.forget(path)
}

// putBack gives back what was taken out of a file that passes the same.
func (r *renders) putBack(path string, had map[passingOf]*passing) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, of := range passingsOf(path) {
		if p, known := had[of]; known && r.passed[of] == nil {
			r.passed[of] = p
		}
	}
}

func (r *renders) forgetPassed() {
	r.mu.Lock()
	defer r.mu.Unlock()
	clear(r.passed)
}

// passOn adds to the files that are analysed again the templates to which one of them passes something else now, and so on.
// Had is what the files that changed passed before. What the linked templates render is not what it was, so that those which
// follow may render each other now or no more: these are added whatever is passed.
func (s *Session) passOn(r *renewal, had map[passingOf]*passing, linked []string) {
	passed := &s.asked.passed
	follow := func(all *reach) {
		for at := 0; at < len(all.files); {
			of := all.files[at]
			at++
			passed.addAsking(all, of)
		}
	}
	around := newReach()
	for _, path := range linked {
		if id, held := s.at[hostfs.Key(path)]; held {
			around.add(id)
		}
	}
	follow(&around)
	before := len(r.analysed.files)
	for _, id := range around.files {
		r.analysed.add(id)
	}
	reached := newReach()
	for _, id := range r.analysed.files {
		reached.add(id)
	}
	follow(&reached)
	for _, id := range reached.files {
		s.renders.takeOut(s.files[id].path, had)
	}
	s.asked.forgetAnalyses(placesOf(r.analysed.files[before:]))
	for first := 0; first < len(r.analysed.files); {
		var of []uint32
		for _, id := range r.analysed.files[first:] {
			for by := range passed.asking(id) {
				if _, analysed := r.analysed.seen[by]; !analysed {
					of = append(of, id)
					break
				}
			}
		}
		first = len(r.analysed.files)
		others := make([]func(templateName) bool, len(of))
		parallel.For(len(of), 1, func(int) func(int) {
			return func(i int) { others[i] = s.passesOthers(s.files[of[i]].path, had) }
		})
		for i, id := range of {
			passed.addConcerned(&r.analysed, id, func(by uint32) bool {
				return slices.ContainsFunc(s.names.ofTemplate(s.files[by].path), others[i])
			})
		}
		more := placesOf(r.analysed.files[first:])
		for id := range more {
			s.renders.takeOut(s.files[id].path, map[passingOf]*passing{})
		}
		s.asked.forgetAnalyses(more)
	}
	for _, id := range reached.files {
		if _, analysed := r.analysed.seen[id]; !analysed {
			s.renders.putBack(s.files[id].path, had)
		}
	}
}

func placesOf(files []uint32) map[uint32]struct{} {
	places := make(map[uint32]struct{}, len(files))
	for _, id := range files {
		places[id] = struct{}{}
	}
	return places
}

// passesOthers tells of the name of a template whether a file passes it something else than before.
func (s *Session) passesOthers(path string, had map[passingOf]*passing) func(templateName) bool {
	known := false
	var others []templateName
	for _, of := range passingsOf(path) {
		if was, asked := had[of]; asked {
			known = true
			others = append(others, was.others(s.passedBy(path, of.bare))...)
		}
	}
	return func(name templateName) bool {
		return !known || slices.ContainsFunc(others, func(other templateName) bool { return other.mayBe(name) })
	}
}

// others gives the names of the templates that are passed something else.
func (p *passing) others(now *passing) []templateName {
	were, are := p.byTemplate(), now.byTemplate()
	var others []templateName
	for name, calls := range were {
		if !slices.EqualFunc(calls, are[name], renderingCall.sameAs) {
			others = append(others, name)
		}
	}
	for name := range are {
		if _, was := were[name]; !was {
			others = append(others, name)
		}
	}
	return others
}

func (p *passing) byTemplate() map[templateName][]renderingCall {
	by := make(map[templateName][]renderingCall, len(p.calls))
	for _, call := range p.calls {
		by[call.template] = append(by[call.template], call)
	}
	return by
}

func (c renderingCall) sameAs(other renderingCall) bool {
	return c.scoped == other.scoped && c.open == other.open && slices.EqualFunc(c.passed, other.passed, sameVariable)
}

func sameVariable(x, y analyzer.Variable) bool {
	return x.Name == y.Name && x.Possibly == y.Possibly && x.Type.IsNil() == y.Type.IsNil() && (x.Type.IsNil() || types.Equal(x.Type, y.Type))
}
