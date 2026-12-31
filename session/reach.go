package session

import (
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins/naming"
)

// ask is a file whose analysis asked something of another one, both by their place among
// the files of the session.
type ask struct{ of, by uint32 }

// asked are the asks since each of the files was last to be analysed again. Those of
// one file are a ring: each gives the file that asked before it, and the file itself,
// asking for its own bodies, stands for its start and its end.
type asked struct {
	mu     sync.Mutex
	before map[ask]uint32
	looked int
}

func (a *asked) reset() { a.before = map[ask]uint32{} }

func (a *asked) add(k ask) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.before[k]; ok || k.of == k.by {
		return
	}
	start := ask{of: k.of, by: k.of}
	last, ok := a.before[start]
	if !ok {
		last = k.of
	}
	a.before[k], a.before[start] = last, k.by
}

// next follows the ring of a file. A file nobody asked for has none.
func (a *asked) next(k ask) uint32 {
	a.looked++
	if by, ok := a.before[k]; ok {
		return by
	}
	return k.of
}

// askedFor are the asks by what asks and for each thing that it can ask for. Passed are those of
// templates for what another file passes to them, which is found by its analysis.
type askedFor struct {
	by     [analyzer.Inference + 1][analyzer.AskInferred + 1]asked
	passed asked
}

func (a *askedFor) reset() {
	for asker := range a.by {
		for i := range a.by[asker] {
			a.by[asker][i].reset()
		}
	}
	a.passed.reset()
}

// reach is a set of files, by their place, in the order they were found.
type reach struct {
	files []uint32
	seen  map[uint32]struct{}
}

func newReach() reach { return reach{seen: map[uint32]struct{}{}} }

func (r *reach) add(id uint32) {
	if _, ok := r.seen[id]; !ok {
		r.seen[id] = struct{}{}
		r.files = append(r.files, id)
	}
}

// renewal is what rests on a change: the files whose bodies are others now, those of which
// something else may be inferred, and those in which something else may be found.
type renewal struct {
	bodies, inferred, analysed reach
	// changed tells which bodies of a file are others, where that is not all.
	changed map[uint32]codex.ChangedBodies
}

func newRenewal() *renewal {
	return &renewal{newReach(), newReach(), newReach(), map[uint32]codex.ChangedBodies{}}
}

// rests adds a file of which all may be another now but its bodies.
func (r *renewal) rests(id uint32) {
	r.inferred.add(id)
	r.analysed.add(id)
}

func (r *renewal) changes(id uint32) {
	r.bodies.add(id)
	r.rests(id)
}

// changesIn is changes for a file of which it is known which bodies are others.
func (r *renewal) changesIn(id uint32, bodies codex.ChangedBodies) {
	r.changes(id)
	r.changed[id] = bodies
}

// restOn adds what rests on what the renewal has, and lets go of what all of that asked. An
// analysis follows the bodies that it reads itself, so it rests on those alone and on what is
// inferred from others, which rests on more in turn.
func (a *askedFor) restOn(r *renewal, asks func(id uint32) *codex.Asks) {
	inference, analysis := &a.by[analyzer.Inference], &a.by[analyzer.Analysis]
	for _, of := range r.bodies.files {
		concerned := everyAsker
		if changed, known := r.changed[of]; known {
			concerned = func(by uint32) bool { return changed.Read.Concerns(asks(by)) }
		}
		analysis[analyzer.AskBodies].addAsking(&r.analysed, of)
		analysis[analyzer.AskBody].addConcerned(&r.analysed, of, concerned)
		inference[analyzer.AskBody].addConcerned(&r.inferred, of, concerned)
	}
	for at := 0; at < len(r.inferred.files); {
		of := r.inferred.files[at]
		at++
		inference[analyzer.AskBodies].addAsking(&r.inferred, of)
		if _, known := r.changed[of]; !known {
			inference[analyzer.AskBody].addAsking(&r.inferred, of)
		}
		inference[analyzer.AskInferred].addAsking(&r.inferred, of)
		analysis[analyzer.AskInferred].addAsking(&r.analysed, of)
	}
	for at := 0; at < len(r.analysed.files); {
		of := r.analysed.files[at]
		at++
		a.passed.addAsking(&r.analysed, of)
	}
	for i := range inference {
		inference[i].forget(r.inferred.seen)
		analysis[i].forget(r.analysed.seen)
	}
	a.passed.forget(r.analysed.seen)
}

// restOnWork adds what rests on what the bodies of a file do that do something else.
func (a *askedFor) restOnWork(r *renewal, of uint32, concerned func(by uint32) bool) {
	a.by[analyzer.Inference][analyzer.AskWhatBodiesDo].addConcerned(&r.inferred, of, concerned)
	a.by[analyzer.Analysis][analyzer.AskWhatBodiesDo].addConcerned(&r.analysed, of, concerned)
}

func everyAsker(uint32) bool { return true }

// addAsking adds the files that asked the file something.
func (a *asked) addAsking(r *reach, of uint32) { a.addConcerned(r, of, everyAsker) }

// addConcerned adds those of the files that asked the file something which a change of it concerns.
func (a *asked) addConcerned(r *reach, of uint32, concerned func(by uint32) bool) {
	for by := a.next(ask{of: of, by: of}); by != of; by = a.next(ask{of: of, by: by}) {
		if concerned(by) {
			r.add(by)
		}
	}
}

// forget lets go of what the files asked.
func (a *asked) forget(files map[uint32]struct{}) {
	for start := range a.before {
		if start.of != start.by {
			continue
		}
		kept := start
		for by := a.next(start); by != start.of; {
			k := ask{of: start.of, by: by}
			by = a.next(k)
			if _, ok := files[k.by]; ok {
				delete(a.before, k)
				continue
			}
			a.before[kept], kept = k.by, k
		}
		if kept == start {
			delete(a.before, start)
		} else {
			a.before[kept] = start.of
		}
	}
}

// asks keeps what each file asked of which other one. Analyzers run while the session is
// locked for reading.
func (s *Session) asks(asked analyzer.Asked) {
	s.keepAsk(&s.asked.by[asked.Asker][asked.Ask], asked.By, asked.Of)
}

func (s *Session) keepAsk(in *asked, by, of string) {
	from, asking := s.at[hostfs.Key(by)]
	to, held := s.at[hostfs.Key(of)]
	if asking && held {
		in.add(ask{of: to, by: from})
	}
}

// renewed applies a change and names the files to analyse again: the one that changed, those
// that asked for what is another now, and those that rest on the bodies of any of these or on what
// is inferred from them.
func (s *Session) renewed(path string, read scanned, apply func() []string) (done Change) {
	was, is := s.codebase.FileVersion(path), read.FileVersion
	place, held := s.at[hostfs.Key(path)]
	doElse := was.Scan == nil || is.Scan == nil || !was.Scan.DeclaresAs(is.Scan) || !was.Scan.BodiesDoAs(is.Scan)
	unknown := !held && was.Table != nil || doElse && s.codebase.BodiesRead(path)
	rendered, needing := s.renderedBy(path), s.needing()
	var gave []naming.Part
	if len(needing) > 0 {
		gave = s.partsHeld(path)
	}
	var including []string
	if held && is.Table == nil {
		including = s.includers(path)
	}
	done.Declares = !was.DeclaresAs(is)
	said := s.names.saidBefore(s, path, done.Declares)
	before := s.versionWith(path, was.Scan)
	done.Classes = apply()
	named := s.checkedAnew(said)
	if was.Table == nil {
		including = s.includers(path)
	}
	rendered = append(rendered, s.renderedBy(path)...)
	if len(needing) > 0 && !giveAlike(gave, s.partsHeld(path)) {
		rendered = append(rendered, needing...)
	}
	changed := s.codebase.Changed(path, was, is)
	if unknown || changed.Any() || changed.Concerns(s.extended) {
		done.Files = s.reachAll()
		return done
	}
	r := newRenewal()
	asks := func(id uint32) *codex.Asks { return s.files[id].asks }
	if held {
		bodies := codex.AllBodies()
		if is.Table != nil {
			bodies = s.codebase.ChangedBodies(before, s.versionWith(path, is.Scan))
		}
		r.changesIn(place, bodies)
		s.asked.restOnWork(r, place, func(by uint32) bool { return bodies.Done.Concerns(asks(by)) })
	}
	for _, by := range slices.Concat(including, rendered, named) {
		if id, analysed := s.at[hostfs.Key(by)]; analysed {
			r.changes(id)
		}
	}
	for _, id := range s.at {
		switch {
		case s.files[id].path == path:
			r.changes(id)
		case changed.Concerns(s.files[id].asks):
			r.rests(id)
		}
	}
	s.asked.restOn(r, asks)
	done.Files = s.asksAnew(r)
	return done
}

// versionWith gives a version of a file with the text that the session has of it now.
func (s *Session) versionWith(path string, scan *codex.File) codex.Written {
	id, held := s.at[hostfs.Key(path)]
	if !held {
		return codex.Written{}
	}
	return codex.Written{Scan: scan, Src: s.files[id].body.text()}
}

// asksAnew lets go of what the renewed files asked and of what their code gave, and names those
// that are still there and to be analysed again, sorted. What a file asked is kept while a part
// of it still rests on that.
func (s *Session) asksAnew(r *renewal) []string {
	paths := make([]string, 0, len(r.analysed.files))
	for _, id := range r.analysed.files {
		f := &s.files[id]
		if f.asks == nil {
			continue
		}
		if _, both := r.inferred.seen[id]; both {
			f.asks.Forget()
		}
		s.renders.renew(f.path)
		paths = append(paths, f.path)
	}
	slices.Sort(paths)
	s.config.Inferences.Forget(func(path string) bool {
		id, held := s.at[hostfs.Key(path)]
		if !held {
			return true
		}
		_, renewed := r.inferred.seen[id]
		return renewed
	})
	return paths
}

func (s *Session) reachAll() []string {
	s.asked.reset()
	s.extended.Forget()
	all := newRenewal()
	for _, id := range s.at {
		all.rests(id)
	}
	return s.asksAnew(all)
}

// includers gives the analysed files that include a file, themselves or by another one, sorted.
func (s *Session) includers(path string) []string {
	seen := map[string]struct{}{hostfs.Key(path): {}}
	var files []string
	for next := []string{path}; len(next) > 0; {
		path, next = next[len(next)-1], next[:len(next)-1]
		for _, by := range s.index.IncludedBy(path) {
			if _, ok := seen[hostfs.Key(by)]; ok {
				continue
			}
			seen[hostfs.Key(by)] = struct{}{}
			next = append(next, by)
			if s.analysed(by) {
				files = append(files, by)
			}
		}
	}
	slices.Sort(files)
	return files
}
