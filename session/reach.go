package session

import (
	"iter"
	"maps"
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

// link is what an ask has: the file that asked before it, and in the bits above linkFiles in which turn it was asked.
type link uint32

const (
	linkFiles = 26
	linkTurns = 1 << (32 - linkFiles)
	// fewAsks is how many asks are looked through anew however few they were.
	fewAsks = 1 << 10
	// asksOfFile is about how many asks of a file make it cheaper to look through all of them than to note the file.
	asksOfFile = 8
)

func linkOf(before, turn uint32) link { return link(turn<<linkFiles | before) }

func (l link) before() uint32 { return uint32(l) & (1<<linkFiles - 1) }

func (l link) turn() uint32 { return uint32(l) >> linkFiles }

// asked are the asks since each of the files was last to be analysed again. Those of
// one file are a ring: each gives the file that asked before it, and the file itself,
// asking for its own bodies, stands for its start and its end. Kept are those of a state, sorted for each file that was
// asked, but for what the files anew asked then. What a file asked counts as long as its turn is that of the file, which
// has another one whenever its asks are forgotten. Those that do not count leave once they may be as many as the others.
type asked struct {
	mu     sync.Mutex
	before map[ask]link
	turns  map[uint32]uint32
	swept  int
	kept   grouped[uint32]
	anew   map[uint32]struct{}
	looked int
}

func (a *asked) reset() {
	a.before, a.turns, a.swept = map[ask]link{}, map[uint32]uint32{}, 0
	a.kept, a.anew = grouped[uint32]{}, map[uint32]struct{}{}
}

func (a *asked) keeps(k ask) bool {
	if _, anew := a.anew[k.by]; anew {
		return false
	}
	_, kept := slices.BinarySearch(a.kept.group(k.of), k.by)
	return kept
}

// all gives the asks in no order.
func (a *asked) all() iter.Seq[ask] {
	return func(yield func(ask) bool) {
		for of := range max(a.kept.len(), 0) {
			for _, by := range a.kept.group(uint32(of)) {
				if _, anew := a.anew[by]; !anew && !yield(ask{uint32(of), by}) {
					return
				}
			}
		}
		for k, l := range a.before {
			if k.of != k.by && a.counts(k, l) && !yield(k) {
				return
			}
		}
	}
}

// counts tells whether an ask is of the turn that its file has now.
func (a *asked) counts(k ask, l link) bool { return l.turn() == a.turns[k.by] }

func (a *asked) add(k ask) {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, ok := a.before[k]
	if ok && a.counts(k, l) || k.of == k.by || a.keeps(k) {
		return
	}
	turn := a.turns[k.by]
	if ok {
		a.before[k] = linkOf(l.before(), turn)
		return
	}
	start := ask{of: k.of, by: k.of}
	last, ok := a.before[start]
	if !ok {
		last = linkOf(k.of, 0)
	}
	a.before[k], a.before[start] = linkOf(last.before(), turn), linkOf(k.by, 0)
}

// ring gives the files whose asks of a file count.
func (a *asked) ring(of uint32) iter.Seq[uint32] {
	return func(yield func(uint32) bool) {
		a.looked++
		last, ok := a.before[ask{of: of, by: of}]
		if !ok {
			return
		}
		for by := last.before(); by != of; {
			a.looked++
			k := ask{of: of, by: by}
			l := a.before[k]
			if a.counts(k, l) && !yield(by) {
				return
			}
			by = l.before()
		}
	}
}

// asking gives the files whose asks of a file count, those of what was kept first.
func (a *asked) asking(of uint32) iter.Seq[uint32] {
	return func(yield func(uint32) bool) {
		for _, by := range a.kept.group(of) {
			a.looked++
			if _, anew := a.anew[by]; !anew && !yield(by) {
				return
			}
		}
		for by := range a.ring(of) {
			if !yield(by) {
				return
			}
		}
	}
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

// infers tells whether something else may be inferred from a file.
func (r *renewal) infers(s *Session, path string) bool {
	id, held := s.at[hostfs.Key(path)]
	_, renewed := r.inferred.seen[id]
	return held && renewed
}

func (r *renewal) concerned(of uint32, question analyzer.Ask, asks func(id uint32) *codex.Asks) func(by uint32) bool {
	changed, known := r.changed[of]
	if !known {
		return everyAsker
	}
	bodies := changed.Read
	if question.RestsOnWork() {
		bodies = changed.Done[codex.BodyEffects]
	}
	return func(by uint32) bool { return bodies.Concerns(asks(by)) }
}

// inferOn adds the files of which something else may be inferred as they rest on what the renewal has: on the bodies that
// changed, and on what is inferred from others, which rests on more in turn.
func (a *askedFor) inferOn(r *renewal, asks func(id uint32) *codex.Asks) {
	inference := &a.by[analyzer.Inference]
	for _, of := range r.bodies.files {
		for question := analyzer.AskBody; question < analyzer.AskInferred; question++ {
			inference[question].addConcerned(&r.inferred, of, r.concerned(of, question, asks))
		}
	}
	for at := 0; at < len(r.inferred.files); {
		of := r.inferred.files[at]
		at++
		inference[analyzer.AskBodies].addAsking(&r.inferred, of)
		if _, known := r.changed[of]; !known {
			for question := analyzer.AskBody; question < analyzer.AskInferred; question++ {
				inference[question].addAsking(&r.inferred, of)
			}
		}
		inference[analyzer.AskInferred].addAsking(&r.inferred, of)
	}
}

// analyseOn adds the files in which something else may be found as they rest on what the renewal has, and lets go of what
// all of that asked. An analysis follows the bodies that it reads itself, so it rests on those alone and on what is inferred
// from others. Alike has what may be learned otherwise from the bodies of the file that it is of, by the question. The files
// that rest on these bodies and learn the same are given, by the question too.
func (a *askedFor) analyseOn(r *renewal, asks func(id uint32) *codex.Asks, place uint32, alike map[analyzer.Ask]codex.Changed) map[analyzer.Ask][]uint32 {
	left := map[analyzer.Ask][]uint32{}
	inference, analysis := &a.by[analyzer.Inference], &a.by[analyzer.Analysis]
	for _, of := range r.bodies.files {
		analysis[analyzer.AskBodies].addAsking(&r.analysed, of)
		for question := analyzer.AskBody; question < analyzer.AskInferred; question++ {
			concerned := r.concerned(of, question, asks)
			learned, known := alike[question]
			if !known || of != place {
				analysis[question].addConcerned(&r.analysed, of, concerned)
				continue
			}
			analysis[question].addConcerned(&r.analysed, of, func(by uint32) bool {
				if !concerned(by) {
					return false
				}
				other := learned.Concerns(asks(by))
				if !other {
					left[question] = append(left[question], by)
				}
				return other
			})
		}
	}
	for _, of := range r.inferred.files {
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
	for question, files := range left {
		left[question] = slices.DeleteFunc(files, func(by uint32) bool {
			_, analysed := r.analysed.seen[by]
			return analysed
		})
	}
	return left
}

// restOnWork adds what rests on a part of what the bodies of a file do that do something else.
func (a *askedFor) restOnWork(r *renewal, of uint32, part codex.BodyPart, concerned func(by uint32) bool) {
	a.by[analyzer.Inference][analyzer.AskPart(part)].addConcerned(&r.inferred, of, concerned)
	a.by[analyzer.Analysis][analyzer.AskPart(part)].addConcerned(&r.analysed, of, concerned)
}

func everyAsker(uint32) bool { return true }

// addAsking adds the files that asked the file something.
func (a *asked) addAsking(r *reach, of uint32) { a.addConcerned(r, of, everyAsker) }

// addConcerned adds those of the files that asked the file something which a change of it concerns.
func (a *asked) addConcerned(r *reach, of uint32, concerned func(by uint32) bool) {
	for by := range a.asking(of) {
		if concerned(by) {
			r.add(by)
		}
	}
}

// forget lets go of what the files asked.
func (a *asked) forget(files map[uint32]struct{}) {
	if len(a.kept.all) > 0 {
		maps.Copy(a.anew, files)
	}
	if len(a.before) == 0 {
		return
	}
	if len(files)*asksOfFile >= len(a.before) {
		a.sweep(files)
		return
	}
	full := false
	for file := range files {
		a.turns[file]++
		full = full || a.turns[file] == linkTurns-1
	}
	if full || len(a.before) > max(2*a.swept, fewAsks) {
		a.sweep(nil)
	}
}

// sweep removes the asks that do not count, and those of the files, and begins all turns anew.
func (a *asked) sweep(files map[uint32]struct{}) {
	for start, last := range a.before {
		if start.of != start.by {
			continue
		}
		kept := start
		for by := last.before(); by != start.of; {
			k := ask{of: start.of, by: by}
			l := a.before[k]
			by = l.before()
			if _, ok := files[k.by]; ok || !a.counts(k, l) {
				delete(a.before, k)
				continue
			}
			a.before[kept], kept = linkOf(k.by, 0), k
		}
		if kept == start {
			delete(a.before, start)
		} else {
			a.before[kept] = linkOf(start.of, 0)
		}
	}
	clear(a.turns)
	a.swept = len(a.before)
}

// asks keeps what each file asked of which other one. Analyzers run while the session is
// locked for reading.
func (s *Session) asks(asked analyzer.Asked) {
	if s.answering != nil {
		s.answering(asked)
	}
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
func (s *Session) renewed(path string, read scanned, learning *answering, apply func() []string) (done Change) {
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
	var rewriting *codex.Rewriting
	var learned *answered
	if held && is.Table != nil {
		rewriting = codex.CompareBodies(codex.Written{Scan: was.Scan, Src: s.files[place].body.text()}, codex.Written{Scan: is.Scan, Src: read.body.text()})
		learned = learning.before(place, rewriting)
	}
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
		if rewriting != nil {
			bodies = s.codebase.ChangedBodies(rewriting)
		}
		r.changesIn(place, bodies)
		for part, done := range bodies.Done {
			s.asked.restOnWork(r, place, codex.BodyPart(part), func(by uint32) bool { return done.Concerns(asks(by)) })
		}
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
	s.asked.inferOn(r, asks)
	var alike map[analyzer.Ask]codex.Changed
	if learned != nil {
		s.inferAnew(r)
		alike = learned.alike(r, rewriting)
	}
	left := s.asked.analyseOn(r, asks, place, alike)
	done.Files = s.asksAnew(r)
	if learned != nil {
		learned.restOn(left)
	}
	return done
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
	s.inferAnew(r)
	return paths
}

// inferAnew lets go of what was inferred from the renewed files.
func (s *Session) inferAnew(r *renewal) {
	s.config.Inferences.Forget(func(path string) bool {
		id, held := s.at[hostfs.Key(path)]
		if !held {
			return true
		}
		_, renewed := r.inferred.seen[id]
		return renewed
	})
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
