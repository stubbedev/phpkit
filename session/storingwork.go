package session

import (
	"cmp"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/naming"
)

// These records of a stored state are what Reopen needs next to those of OpenStored. An analysed file is told by its place
// among them.
type (
	storedBody struct {
		path uint32
		// asks are those of each analyzer.Asker, and packed tells how many bytes the text of the length is packed in.
		asks           [len(analyzer.FileAsks{})]storedAsks
		packed, length uint32
		is             bodyFacts
	}

	// storedAsks tells how many asks somebody has alone, and how many of those that others have too.
	storedAsks struct{ own, shared uint32 }

	storedAnswer struct{ class, property, is uint32 }

	storedPair struct{ of, with uint32 }

	storedRendered struct {
		by, text uint32
		kind     naming.Kind
		_        [3]byte
	}

	storedChecked struct {
		path, text uint32
		kind       naming.Kind
		_          [3]byte
	}

	// storedMade is the sum of what the plugins made of a file.
	storedMade struct {
		sum  uint64
		path uint32
		_    [4]byte
	}

	// storedFact is the sum of a fact that a plugin tells.
	storedFact struct {
		sum  uint64
		fact codex.Fact
		_    [4]byte
	}

	// storedFound is what the one of a name found in a file, in so many bytes.
	storedFound struct{ path, by, length uint32 }

	// storedKnown is a fan that was asked for. Its number is one more than that among the fans, or none where it is not there.
	storedKnown struct{ number, all uint32 }

	storedTold struct{ path, registered, asked, missing, acts uint32 }

	storedTrigger struct {
		on        uint32
		at        ast.Span
		kind      calling.Kind
		certainty Certainty
		is        uint16
	}

	storedRegistered struct {
		call                                    storedTrigger
		class, method, property, function, path uint32
		itself, ifAny                           uint32
		leads                                   storedTrigger
		from, to                                uint32
	}

	storedMissing struct {
		call     storedTrigger
		path, to uint32
	}
)

// bodyFacts tell what is known of an analysed file.
type bodyFacts uint32

const (
	isTemplate bodyFacts = 1 << iota
	// namesNone tells that it is known that its code says nothing of names. What is known of that of others is in storedNames.
	namesNone
	// needsNames is of a template that needs names of others.
	needsNames
)

func (f bodyFacts) has(one bodyFacts) bool { return f&one != 0 }

// work is what a session and its graph need beside what they know to take in a change.
type work struct {
	bodies   []storedBody
	texts    []packedText
	asks     sharingAsks
	extended sharingAsks
	inferred *analyzer.StoredInferences
	// rings are who asked each file.
	rings    []grouped[uint32]
	answers  [2][]storedAnswer
	sums     storedSums
	heirs    []codex.Heir
	read     []uint32
	rendered []storedRendered
	checked  []storedChecked
	names    namesWork
	passed   passedWork
	seen     []uint32
	lookedUp []uint32
	matched  []uint32
	made     []storedMade
	facts    []storedFact
	graph    graphWork
}

type graphWork struct {
	keys       []packedFanKey
	known      []storedKnown
	asked      []storedRanges
	askedFor   [][]uint32
	own        []storedRanges
	ownEdges   [][]packedEdge
	others     []uint32
	told       []storedTold
	registered []storedRegistered
	triggers   [][]packedAsking
	missing    []storedMissing
}

func (w *work) store(s *storing) {
	store(s, w.bodies)
	w.asks.store(s)
	size := 0
	for _, text := range w.texts {
		size += len(text.data)
	}
	s.section(size, func(to io.Writer) error {
		for _, text := range w.texts {
			if _, err := to.Write(text.data); err != nil {
				return err
			}
		}
		return nil
	})
	w.extended.store(s)
	s.section(w.inferred.EncodedSize(), w.inferred.Encode)
	for _, ring := range w.rings {
		storeGroups(s, &ring)
	}
	for _, answers := range w.answers {
		store(s, answers)
	}
	w.sums.store(s)
	store(s, w.heirs)
	store(s, w.read)
	store(s, w.rendered)
	store(s, w.checked)
	w.names.store(s)
	w.passed.store(s)
	store(s, w.seen)
	store(s, w.lookedUp)
	store(s, w.matched)
	store(s, w.made)
	store(s, w.facts)
	g := &w.graph
	store(s, g.keys)
	store(s, g.known)
	store(s, g.asked)
	store(s, g.askedFor...)
	store(s, g.own)
	store(s, g.ownEdges...)
	store(s, g.others)
	store(s, g.told)
	store(s, g.registered)
	store(s, g.triggers...)
	store(s, g.missing)
}

// sharingAsks are the asks of several, where those that some share are there once. Of has the numbers of these for each.
type sharingAsks struct {
	sizes  []uint32
	shared [][]uint32
	of     [][]uint32
	own    [][]uint32
}

func sharingOf(all ...*codex.Asks) sharingAsks {
	numbers := map[*codex.Asks]uint32{}
	w := sharingAsks{of: make([][]uint32, len(all)), own: make([][]uint32, len(all))}
	for _, asks := range all {
		for _, shared := range asks.Shared() {
			if _, known := numbers[shared]; !known {
				numbers[shared] = 0
				w.shared = append(w.shared, shared.Own())
			}
		}
	}
	slices.SortFunc(w.shared, slices.Compare)
	w.shared = slices.CompactFunc(w.shared, slices.Equal)
	w.sizes = make([]uint32, len(w.shared))
	for i, shared := range w.shared {
		w.sizes[i] = uint32(len(shared))
	}
	for shared := range numbers {
		at, _ := slices.BinarySearchFunc(w.shared, shared.Own(), slices.Compare)
		numbers[shared] = uint32(at)
	}
	for i, asks := range all {
		w.own[i] = asks.Own()
		for _, shared := range asks.Shared() {
			w.of[i] = append(w.of[i], numbers[shared])
		}
		slices.Sort(w.of[i])
		w.of[i] = slices.Compact(w.of[i])
	}
	return w
}

func (w *sharingAsks) store(s *storing) {
	store(s, w.sizes)
	store(s, w.shared...)
	store(s, w.of...)
	store(s, w.own...)
}

// restoredAsks are the sharingAsks of a state, taken in the order in which they were stored.
type restoredAsks struct {
	shared  []*codex.Asks
	of, own []uint32
}

func restoreAsks(r *restoring) *restoredAsks {
	sizes, all := restore[uint32](r), restore[uint32](r)
	a := &restoredAsks{shared: make([]*codex.Asks, len(sizes))}
	for i, size := range sizes {
		a.shared[i] = codex.KeptAsks(cut(&all, size))
	}
	a.of, a.own = restore[uint32](r), restore[uint32](r)
	return a
}

func (a *restoredAsks) ofFile(stored [len(analyzer.FileAsks{})]storedAsks) (asks analyzer.FileAsks) {
	for asker, of := range stored {
		asks[asker] = a.next(of.shared, of.own)
	}
	return asks
}

func (a *restoredAsks) next(shared, own uint32) *codex.Asks {
	of := cut(&a.of, shared)
	if len(of) == 0 {
		return codex.KeptAsks(cut(&a.own, own))
	}
	with := make([]*codex.Asks, len(of))
	for i, number := range of {
		with[i] = a.shared[number]
	}
	return codex.KeptAsks(cut(&a.own, own), with...)
}

// storedSums are the codex.Sums.
type storedSums struct {
	pairs [2][]storedPair
	names [5][]uint32
}

// namesOf gives the names of the sums, as storedSums has them.
func namesOf(sums *codex.Sums) [len(storedSums{}.names)]*[]string {
	return [...]*[]string{&sums.ByReference, &sums.Unset, &sums.Accessing, &sums.Extended, &sums.Undeclared}
}

func storedSumsOf(sums *codex.Sums, names *numbered[string]) (w storedSums) {
	for i, pairs := range [...][]codex.NamePair{sums.Moved, sums.Renamed} {
		for _, pair := range pairs {
			w.pairs[i] = append(w.pairs[i], storedPair{names.number(pair.Of), names.number(pair.With)})
		}
	}
	for i, of := range namesOf(sums) {
		w.names[i] = names.numbers(*of)
	}
	return w
}

func (w *storedSums) store(s *storing) {
	for _, pairs := range w.pairs {
		store(s, pairs)
	}
	for _, names := range w.names {
		store(s, names)
	}
}

func (r *reopening) sums() (sums codex.Sums) {
	for _, pairs := range [...]*[]codex.NamePair{&sums.Moved, &sums.Renamed} {
		for _, pair := range restore[storedPair](r.more) {
			*pairs = append(*pairs, codex.NamePair{Of: r.names[pair.of], With: r.names[pair.with]})
		}
	}
	for _, names := range namesOf(&sums) {
		*names = r.texts(restore[uint32](r.more))
	}
	return sums
}

// all gives the asks of each kind, in an order that stands.
func (a *askedFor) all() []*asked {
	var all []*asked
	for asker := range a.by {
		for i := range a.by[asker] {
			all = append(all, &a.by[asker][i])
		}
	}
	return append(all, &a.passed)
}

// work gives what is to be stored for Reopen, with its strings numbered.
func (g *Graph) work() *work {
	s, w, names := g.s, &work{}, &g.codes.names
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	s.renders.mu.Lock()
	defer s.renders.mu.Unlock()
	paths := s.sorted()
	places := make([]uint32, len(s.files))
	w.bodies, w.texts = make([]storedBody, len(paths)), make([]packedText, len(paths))
	asked := make([]*codex.Asks, 0, len(paths)*len(analyzer.FileAsks{}))
	parallel.For(len(paths), decodingGrain, func(int) func(int) {
		return func(i int) {
			f := &s.files[s.at[hostfs.Key(paths[i])]]
			f.asks.Settle()
			w.texts[i] = f.body.packed
		}
	})
	for _, path := range paths {
		asks := s.files[s.at[hostfs.Key(path)]].asks
		asked = append(asked, asks[:]...)
	}
	w.asks = sharingOf(asked...)
	needing := map[string]struct{}{}
	for _, path := range s.needing() {
		needing[path] = struct{}{}
	}
	for i, path := range paths {
		key := hostfs.Key(path)
		id := s.at[key]
		places[id] = uint32(i)
		one := storedBody{path: names.number(path), packed: uint32(len(w.texts[i].data)), length: w.texts[i].length}
		for asker := range one.asks {
			at := i*len(one.asks) + asker
			one.asks[asker] = storedAsks{own: uint32(len(w.asks.own[at])), shared: uint32(len(w.asks.of[at]))}
		}
		if s.files[id].body.template {
			one.is |= isTemplate
		}
		if _, needs := needing[path]; needs {
			one.is |= needsNames
		}
		if of, known := s.names.code[key]; known && of.none() {
			one.is |= namesNone
		} else if known {
			w.names.add(one.path, of, names)
		}
		for _, name := range s.renders.named[key] {
			w.rendered = append(w.rendered, storedRendered{by: uint32(i), text: names.number(name.text), kind: name.kind})
		}
		w.bodies[i] = one
	}
	w.passed = s.passedWork(names)
	w.extended, w.inferred = sharingOf(s.extended), s.config.Inferences.Stored()
	for _, ring := range s.asked.all() {
		w.rings = append(w.rings, ring.grouped(places, len(paths)))
	}
	var files []*codex.File
	for path := range s.index.Files() {
		files = append(files, s.codebase.FileVersion(path).Scan)
	}
	told := s.codebase.Answers(files)
	w.heirs = told.BuiltOn
	for _, of := range told.Extended {
		w.answers[0] = append(w.answers[0], storedAnswer{class: names.number(of.Class), is: word(of.Is)})
	}
	for _, of := range told.Unset {
		w.answers[1] = append(w.answers[1], storedAnswer{names.number(of.Class), names.number(of.Property), word(of.Is)})
	}
	w.sums = storedSumsOf(&told.SumsUp, names)
	seen, lookedUp, matched := s.seen.sorted()
	w.read, w.seen, w.lookedUp, w.matched = names.numbers(told.BodiesRead), names.numbers(seen), names.numbers(lookedUp), names.numbers(matched)
	sums := s.seen.sums()
	for _, path := range slices.Sorted(maps.Keys(sums)) {
		w.made = append(w.made, storedMade{sum: sums[path], path: names.number(path)})
	}
	for _, fact := range slices.Sorted(maps.Keys(s.facts)) {
		w.facts = append(w.facts, storedFact{sum: s.facts[fact], fact: fact})
	}
	for _, path := range slices.Sorted(maps.Keys(s.names.checked)) {
		of := slices.SortedFunc(maps.Keys(s.names.checked[path]), func(x, y checkedName) int {
			return cmp.Or(cmp.Compare(x.kind, y.kind), strings.Compare(x.text, y.text))
		})
		for _, name := range of {
			w.checked = append(w.checked, storedChecked{path: names.number(path), text: names.number(name.text), kind: name.kind})
		}
	}
	w.graph = g.graphWork()
	return w
}

func (g *Graph) graphWork() (w graphWork) {
	names := &g.codes.names
	w.keys, w.known = g.known.keys.all, make([]storedKnown, len(g.known.known))
	for i, of := range g.known.known {
		one := storedKnown{all: word(of.all)}
		if number, known := g.fans.find(of); known {
			one.number = number + 1
		} else if len(of.members) > 0 {
			one.number = g.fans.number(of) + 1
		}
		w.known[i] = one
	}
	for _, path := range slices.Sorted(maps.Keys(g.asked)) {
		w.asked = append(w.asked, storedRanges{names.number(path), uint32(len(g.asked[path]))})
		w.askedFor = append(w.askedFor, g.asked[path])
	}
	for _, path := range slices.Sorted(maps.Keys(g.own)) {
		w.own, w.ownEdges = append(w.own, storedRanges{names.number(path), uint32(len(g.own[path]))}), append(w.ownEdges, g.own[path])
	}
	w.others = names.numbers(slices.Sorted(maps.Keys(g.others)))
	for _, path := range slices.Sorted(maps.Keys(g.told)) {
		of := g.told[path]
		w.told = append(w.told, storedTold{names.number(path), uint32(len(of.registered)), uint32(len(of.asked)), uint32(len(of.missing)), word(of.acts)})
		w.triggers = append(w.triggers, of.asked)
		for _, call := range of.registered {
			w.registered = append(w.registered, g.storedRegistered(call))
		}
		for _, call := range of.missing {
			w.missing = append(w.missing, storedMissing{g.storedTrigger(calling.Trigger{Kind: call.Kind, On: call.On, At: call.Span, Certainty: call.Certainty}), names.number(call.Path), g.codes.number(call.Runs)})
		}
	}
	return w
}

func (g *Graph) storedTrigger(t calling.Trigger) storedTrigger {
	return storedTrigger{on: g.subjects.number(t.On), at: t.At, kind: t.Kind, certainty: t.Certainty, is: 1}
}

func (g *Graph) storedRegistered(call registeredCall) storedRegistered {
	names, runs := &g.codes.names, call.Runs
	one := storedRegistered{
		call:  g.storedTrigger(calling.Trigger{Kind: call.Kind, On: call.On, At: call.At, Certainty: call.Certainty}),
		class: names.number(runs.Class), method: names.number(runs.Method), property: names.number(runs.Property), function: names.number(runs.Function), path: names.number(runs.Path),
		itself: word(call.Itself), ifAny: word(runs.IfAny), from: names.number(call.path), to: g.codes.number(call.to),
	}
	if call.Leads != nil {
		one.leads = g.storedTrigger(*call.Leads)
	}
	return one
}
