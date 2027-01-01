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

// grouped gives who asks of each place, sorted, while others go on asking.
func (a *asked) grouped(places []uint32, count int) grouped[uint32] {
	a.mu.Lock()
	defer a.mu.Unlock()
	by := groups[uint32](count)
	for k := range a.all() {
		by.count(places[k.of])
	}
	by.arrange()
	for k := range a.all() {
		by.put(places[k.of], places[k.by])
	}
	for i := range count {
		slices.Sort(by.group(uint32(i)))
	}
	return by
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

// asksOf gives what an asker of a file asked the codebase for.
type asksOf func(id uint32, asker analyzer.Asker) *codex.Asks

// renewal is what rests on a change: the files whose bodies are others now, those of which
// something else may be inferred, and those in which something else may be found.
type renewal struct {
	bodies, inferred, analysed reach
	// gives are the files of which something else is inferred, among inferred and what rests on those.
	gives reach
	// changed tells which bodies of those files are others.
	changed map[uint32]codex.ChangedBodies
}

func newRenewal() *renewal {
	return &renewal{newReach(), newReach(), newReach(), newReach(), map[uint32]codex.ChangedBodies{}}
}

// rests adds a file of which all may be another now but its bodies.
func (r *renewal) rests(id uint32) {
	r.inferred.add(id)
	r.analysed.add(id)
}

// changes adds a file of which all may be another now.
func (r *renewal) changes(id uint32) { r.changesIn(id, codex.AllBodies()) }

// whole tells whether all of the bodies of a file may be others.
func (r *renewal) whole(id uint32) bool { return r.changed[id].Any() }

// changesIn is changes for a file of which it is known which bodies are others.
func (r *renewal) changesIn(id uint32, bodies codex.ChangedBodies) {
	r.bodies.add(id)
	r.rests(id)
	r.changed[id] = bodies
}

// has tells whether the file at a path is among those reached.
func (r *reach) has(s *Session, path string) bool {
	id, held := s.at[hostfs.Key(path)]
	_, has := r.seen[id]
	return held && has
}

// concerned tells which files a change of the bodies of a file concerns that an asker asked the question of it for.
func (r *renewal) concerned(of uint32, asker analyzer.Asker, question analyzer.Ask, asks asksOf) func(by uint32) bool {
	changed := r.changed[of]
	bodies := changed.Read
	if question.RestsOnWork() {
		bodies = changed.Done[codex.BodyEffects]
	}
	return func(by uint32) bool { return bodies.Concerns(asks(by, asker)) }
}

// inferOn adds the files of which something else may be inferred as they rest on what the renewal has: on the bodies that
// changed, and on those that what is inferred from others rests on.
func (a *askedFor) inferOn(r *renewal, asks asksOf) { a.inferOver(r, asks, false) }

// inferOnAll adds those too that rest on what is inferred from others, which are more in turn, for when it is not known
// what that was.
func (a *askedFor) inferOnAll(r *renewal, asks asksOf) { a.inferOver(r, asks, true) }

func (a *askedFor) inferOver(r *renewal, asks asksOf, inferred bool) {
	inference := &a.by[analyzer.Inference]
	for _, of := range r.bodies.files {
		for question := analyzer.AskBody; question < analyzer.AskInferred; question++ {
			inference[question].addConcerned(&r.inferred, of, r.concerned(of, analyzer.Inference, question, asks))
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
		if inferred {
			inference[analyzer.AskInferred].addAsking(&r.inferred, of)
		}
	}
}

// analyseOn adds the files in which something else may be found as they rest on what the renewal has, and lets go of what
// all of that asked. An analysis follows the bodies that it reads itself, so it rests on those alone and on what is inferred
// from others. Alike has what may be learned otherwise from the bodies of a file, by its place and the question. The files
// that rest on these bodies and learn the same are given, by both too.
func (a *askedFor) analyseOn(r *renewal, asks asksOf, alike map[uint32]map[analyzer.Ask]codex.Changed) map[uint32]map[analyzer.Ask][]uint32 {
	left := make(map[uint32]map[analyzer.Ask][]uint32, len(alike))
	analysis := &a.by[analyzer.Analysis]
	for _, of := range r.bodies.files {
		analysis[analyzer.AskBodies].addAsking(&r.analysed, of)
		for question := analyzer.AskBody; question < analyzer.AskInferred; question++ {
			concerned := r.concerned(of, analyzer.Analysis, question, asks)
			learned, known := alike[of][question]
			if !known || r.whole(of) {
				analysis[question].addConcerned(&r.analysed, of, concerned)
				continue
			}
			for by := range analysis[question].asking(of) {
				switch {
				case !concerned(by):
				case learned.Concerns(asks(by, analyzer.Analysis)):
					r.analysed.add(by)
				default:
					if left[of] == nil {
						left[of] = map[analyzer.Ask][]uint32{}
					}
					left[of][question] = append(left[of][question], by)
				}
			}
		}
	}
	for _, of := range r.gives.files {
		analysis[analyzer.AskInferred].addAsking(&r.analysed, of)
	}
	a.forgetAnalyses(r.analysed.seen)
	for _, questions := range left {
		for question, files := range questions {
			questions[question] = slices.DeleteFunc(files, func(by uint32) bool {
				_, analysed := r.analysed.seen[by]
				return analysed
			})
		}
	}
	return left
}

// forgetAnalyses lets go of what the analysis of the files asked.
func (a *askedFor) forgetAnalyses(files map[uint32]struct{}) {
	for i := range a.by[analyzer.Analysis] {
		a.by[analyzer.Analysis][i].forget(files)
	}
	a.passed.forget(files)
}

// restOnWork adds what rests on a part of what the bodies of a file do that do something else.
func (a *askedFor) restOnWork(r *renewal, of uint32, part codex.BodyPart, does codex.Changed, asks asksOf) {
	for asker, to := range [...]*reach{analyzer.Analysis: &r.analysed, analyzer.Inference: &r.inferred} {
		a.by[asker][analyzer.AskPart(part)].addConcerned(to, of, func(by uint32) bool { return does.Concerns(asks(by, analyzer.Asker(asker))) })
	}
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

// revision is a file that an update gives another version, with what the one before it gave others.
type revision struct {
	path    string
	was, is codex.FileVersion
	// place is that of the version before, where the session held one.
	place uint32
	held  bool
	// unread tells that it is not known who rests on the version before.
	unread    bool
	rewriting *codex.Rewriting
	learned   *answered
	gave      []naming.Part
	// rendered are the names that the version before may render.
	rendered []templateName
	apply    func() (classes []string)
}

// revised looks at a file before it is another one.
func (s *Session) revised(path string, read scanned, apply func() []string) *revision {
	v := &revision{path: path, was: s.codebase.FileVersion(path), is: read.FileVersion, apply: apply}
	v.place, v.held = s.at[hostfs.Key(path)]
	doElse := v.was.Scan == nil || v.is.Scan == nil || !v.was.Scan.DeclaresAs(v.is.Scan) || !v.was.Scan.BodiesDoAs(v.is.Scan)
	v.unread = !v.held && v.was.Table != nil || doElse && s.codebase.BodiesRead(path)
	if v.held && v.is.Table != nil {
		v.rewriting = codex.CompareBodies(codex.Written{Scan: v.was.Scan, Src: s.files[v.place].body.text()}, codex.Written{Scan: v.is.Scan, Src: read.body.text()})
	}
	return v
}

// renewed applies the revisions and names the files to analyse again: those that changed, those
// that asked for what is another now, and those that rest on the bodies of any of these or on what
// is inferred from them. What rests on all of the changes is followed once.
func (s *Session) renewed(revisions []*revision, facts []codex.Fact, learning *answering) (done Change) {
	needing := s.needing()
	done.Declares = len(facts) > 0
	places := make(map[uint32]struct{}, len(revisions))
	for _, v := range revisions {
		if v.held {
			places[v.place] = struct{}{}
		}
		done.Declares = done.Declares || !v.was.DeclaresAs(v.is)
	}
	var touched []string
	paths := make(map[string]struct{}, len(revisions))
	for _, v := range revisions {
		v.rendered = s.writtenBy(v.path)
		if len(needing) > 0 {
			v.gave = s.partsHeld(v.path)
		}
		if v.held && v.is.Table == nil {
			touched = append(touched, s.includers(v.path)...)
		}
		paths[hostfs.Key(v.path)] = struct{}{}
	}
	said := s.names.saidBefore(paths, done.Declares)
	learning.before(revisions, func(by uint32) bool { _, another := places[by]; return !another })
	had := map[passingOf]*passing{}
	for _, v := range revisions {
		s.renders.takeOut(v.path, had)
	}
	any, changed, classes := false, []codex.Changed{codex.FactsChanged(facts)}, map[string]struct{}{}
	for _, v := range revisions {
		done.Classes = appendNew(done.Classes, classes, v.apply())
		one := s.codebase.Changed(v.path, v.was, v.is)
		any = any || v.unread || one.Any()
		changed = append(changed, one)
	}
	for _, one := range s.codebase.ChangedSupply() {
		any, changed = any || one.Any(), append(changed, one)
	}
	s.renewAnalyzers()
	touched = append(touched, s.checkedAnew(said)...)
	var linked []string
	alike := true
	for _, v := range revisions {
		if v.was.Table == nil {
			touched = append(touched, s.includers(v.path)...)
		}
		rendering := s.writtenBy(v.path)
		added := s.renderedAnew(rendering, v.rendered)
		touched = append(touched, added...)
		if s.isTemplate(v.path) && !slices.Equal(rendering, v.rendered) {
			linked = append(append(linked, v.path), added...)
		}
		alike = alike && (len(needing) == 0 || giveAlike(v.gave, s.partsHeld(v.path)))
	}
	if !alike {
		touched = append(touched, needing...)
	}
	declared := codex.JoinChanged(changed)
	if !any {
		done.declared = &declared
	}
	if any || declared.Concerns(s.extended) {
		done.Files = s.reachAll()
		return done
	}
	r, nothing := newRenewal(), codex.NewAsks()
	asks := func(id uint32, asker analyzer.Asker) *codex.Asks {
		if asks := s.files[id].asks[asker]; asks != nil {
			return asks
		}
		return nothing
	}
	for _, v := range revisions {
		if v.held {
			bodies := codex.AllBodies()
			if v.rewriting != nil {
				bodies = s.codebase.ChangedBodies(v.rewriting)
			}
			r.changesIn(v.place, bodies)
			for part, done := range bodies.Done {
				s.asked.restOnWork(r, v.place, codex.BodyPart(part), done, asks)
			}
		}
		if id, held := s.at[hostfs.Key(v.path)]; held && (!v.held || id != v.place) {
			r.changes(id)
		}
	}
	for _, by := range touched {
		if id, analysed := s.at[hostfs.Key(by)]; analysed {
			r.changes(id)
		}
	}
	for _, id := range s.at {
		switch of := &s.files[id].asks; {
		case declared.Concerns(of[analyzer.Inference]):
			r.rests(id)
		case declared.Concerns(of[analyzer.Analysis]):
			r.analysed.add(id)
		}
	}
	s.inferAnew(r, asks, learning, revisions)
	same := map[uint32]map[analyzer.Ask]codex.Changed{}
	for _, v := range revisions {
		if v.learned != nil {
			same[v.place] = v.learned.alike(r)
		}
	}
	left := s.asked.analyseOn(r, asks, same)
	s.asksAnew(analyzer.Analysis, r.analysed.files)
	s.passOn(r, had, linked)
	done.Files = s.filesOf(r)
	for _, v := range revisions {
		if v.learned != nil {
			v.learned.restOn(left[v.place])
		}
	}
	return done
}

// asksAnew lets go of what the asker asked of the codebase in some files.
func (s *Session) asksAnew(asker analyzer.Asker, files []uint32) {
	for _, id := range files {
		if asks := s.files[id].asks[asker]; asks != nil {
			asks.Forget()
		}
	}
}

// filesOf names the files to analyse again that are still there, sorted.
func (s *Session) filesOf(r *renewal) []string {
	paths := make([]string, 0, len(r.analysed.files))
	for _, id := range r.analysed.files {
		if f := &s.files[id]; f.asks[analyzer.Analysis] != nil {
			paths = append(paths, f.path)
		}
	}
	slices.Sort(paths)
	return paths
}

// inferAnew finds the files of which something else is inferred now. Where the session has what was inferred before, it
// infers that again which may be something else, and goes on only to who rests on what is.
func (s *Session) inferAnew(r *renewal, asks asksOf, by *answering, revisions []*revision) {
	if by == nil {
		s.asked.inferOnAll(r, asks)
		s.forgetInferred(r)
		s.asked.forgetInferences(r.inferred.seen)
		s.asksAnew(analyzer.Inference, r.inferred.files)
		r.gives = r.inferred
		return
	}
	s.asked.inferOn(r, asks)
	s.asked.forgetInferences(r.inferred.seen)
	s.asksAnew(analyzer.Inference, r.inferred.files)
	a := s.pool.take()
	defer s.pool.put(a)
	by.in.Asks = analyzer.NewFileAsks()
	for _, path := range s.config.Inferences.Renew(a, by.in, func(path string) bool { return r.inferred.has(s, path) }) {
		if id, held := s.at[hostfs.Key(path)]; held {
			r.gives.add(id)
			r.analysed.add(id)
		}
	}
	for _, v := range revisions {
		if v.held && v.is.Table == nil {
			r.gives.add(v.place)
		}
	}
}

// forgetInferred lets go of what was inferred from the renewed files.
func (s *Session) forgetInferred(r *renewal) {
	s.config.Inferences.Forget(func(path string) bool {
		_, held := s.at[hostfs.Key(path)]
		return !held || r.inferred.has(s, path)
	})
}

// forgetInferences lets go of what was asked to infer from the files.
func (a *askedFor) forgetInferences(files map[uint32]struct{}) {
	for i := range a.by[analyzer.Inference] {
		a.by[analyzer.Inference][i].forget(files)
	}
}

func (s *Session) reachAll() []string {
	s.asked.reset()
	s.extended.Forget()
	all := newRenewal()
	for _, id := range s.at {
		all.rests(id)
	}
	s.forgetInferred(all)
	s.asksAnew(analyzer.Inference, all.inferred.files)
	s.asksAnew(analyzer.Analysis, all.analysed.files)
	s.renders.forgetPassed()
	return s.filesOf(all)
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
