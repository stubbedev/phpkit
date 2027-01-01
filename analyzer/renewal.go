package analyzer

import (
	"iter"
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// renewable is a result that may be another one after a change. It is unmade while that is not known, so that who asks for it
// makes it anew.
type renewable interface {
	record() *result
	// again makes it, if there still is what it is about.
	again(r *renewal)
	made() bool
	// alike tells whether what was made is the same as before.
	alike() bool
	restore()
	remove(i *Inferences)
}

// renewal finds which results are others after a change of the codebase.
type renewal struct {
	*Inferences
	by *Analyzer
	in Input
	// reading are analyzers for the results of those who report something else or are strict otherwise.
	reading map[followersKey]*Analyzer
	// open are the results of which it is not known yet whether they are others, by their numbers.
	open map[resultID]renewable
	// resting are the results that rest on each one.
	resting grouped
	// changed are those that are others.
	changed map[resultID]struct{}
	files   map[string]struct{}
	// versions has for the files that were looked at whether the codebase has that version.
	versions map[*codex.File]bool
}

// grouped are results by the number of another one.
type grouped struct {
	starts []uint32
	all    []resultID
}

func (g *grouped) of(id resultID) []resultID { return g.all[g.starts[id]:g.starts[id+1]] }

// Renew makes those results again that rest on a file of which something else may be inferred, and goes on to those that rest
// on a result only where it is another one than before. It gives the paths of the files of which something else is inferred
// now. In is a file without code. No other analyzer may run meanwhile.
func (i *Inferences) Renew(by *Analyzer, in Input, changed func(path string) bool) []string {
	i.spare = nil
	for _, f := range i.followers {
		f.spare = nil
	}
	r := &renewal{Inferences: i, by: by, in: in, reading: map[followersKey]*Analyzer{}, open: map[resultID]renewable{}, changed: map[resultID]struct{}{}, files: map[string]struct{}{}, versions: map[*codex.File]bool{}}
	r.starts(by)
	due := r.suspend(changed)
	for len(due) > 0 {
		for _, id := range due {
			if one, open := r.open[id]; open && !one.made() {
				one.again(r)
			}
		}
		r.settle(due)
		due = r.restingOnChanged()
		r.restoreBut(r.reached(due))
	}
	r.by.leaveFile()
	return slices.Sorted(maps.Keys(r.files))
}

// Forget lets go of what the code of some files gave, among them all files that rest on another of them. No analyzer may run
// meanwhile.
func (i *Inferences) Forget(changed func(path string) bool) {
	i.spare = nil
	maps.DeleteFunc(i.known, func(_ inferredKey, kept *keptInference) bool {
		return kept.made == nil || changed(kept.from.Path())
	})
	maps.DeleteFunc(i.leaked, func(_ leakedKey, kept *leakedErrors) bool { return !kept.made || changed(kept.from.Path()) })
	for _, f := range i.followers {
		f.spare = nil
		maps.DeleteFunc(f.known, func(_ followedKey, kept *followedBody) bool { return !kept.made || changed(kept.from.Path()) })
	}
}

// suspend opens the results that may be others, and gives the numbers of those that are to be made again whatever becomes of
// the rest.
func (r *renewal) suspend(changed func(path string) bool) []resultID {
	r.dropUnmade()
	var due []resultID
	renewed := map[*codex.File]bool{}
	stale := func(of *result, m codex.Member) bool {
		is, known := renewed[of.from]
		if !known {
			is = changed(of.from.Path()) || !r.current(of.from)
			renewed[of.from] = is
		}
		return is || m != (codex.Member{}) && !r.current(m.File())
	}
	for key, kept := range r.known {
		if stale(&kept.result, key.member) || key.included != nil && !r.current(key.included) || r.holdsReplaced(kept.made) {
			due = append(due, kept.id)
		}
	}
	for key, kept := range r.leaked {
		if stale(&kept.result, key.code.Member) {
			due = append(due, kept.id)
		}
	}
	for _, f := range r.followers {
		for key, kept := range f.known {
			if stale(&kept.result, key.member) {
				due = append(due, kept.id)
			}
		}
	}
	slices.Sort(due)
	if len(due) == 0 {
		return nil
	}
	r.resting = r.restingOnEach()
	reached := r.reached(due)
	for key, kept := range r.known {
		if _, open := reached[kept.id]; open {
			r.open[kept.id] = &renewedInference{keptInference: kept, key: key, was: kept.made}
			kept.made = nil
		}
	}
	for key, kept := range r.leaked {
		if _, open := reached[kept.id]; open {
			r.open[kept.id] = &renewedLeak{leakedErrors: kept, key: key, was: kept.names}
			kept.made = false
		}
	}
	for by, f := range r.followers {
		for key, kept := range f.known {
			if _, open := reached[kept.id]; open {
				r.open[kept.id] = &renewedBody{followedBody: kept, by: by, key: key, was: *kept}
				kept.made = false
			}
		}
	}
	for _, id := range due {
		if one, moves := r.open[id].(interface{ move(r *renewal) }); moves {
			one.move(r)
		}
	}
	return due
}

// dropUnmade lets go of the results that nobody made in the end. What asked for one of them was not made either.
func (r *renewal) dropUnmade() {
	maps.DeleteFunc(r.known, func(_ inferredKey, kept *keptInference) bool { return kept.made == nil })
	maps.DeleteFunc(r.leaked, func(_ leakedKey, kept *leakedErrors) bool { return !kept.made })
	for _, f := range r.followers {
		maps.DeleteFunc(f.known, func(_ followedKey, kept *followedBody) bool { return !kept.made })
	}
}

// current tells whether a file is the version that the codebase has.
func (r *renewal) current(f *codex.File) bool {
	is, known := r.versions[f]
	if !known {
		is = r.by.cb.FileVersion(f.Path()).Scan == f
		r.versions[f] = is
	}
	return is
}

// holdsReplaced tells whether what is known of a class is about a member of a file that was replaced, as that of a trait is.
func (r *renewal) holdsReplaced(made *inference) bool {
	for slot := range made.slots {
		if !r.current(slot.member.File()) {
			return true
		}
	}
	return false
}

// each gives all results.
func (r *renewal) each(use func(*result)) {
	for _, kept := range r.known {
		use(&kept.result)
	}
	for _, kept := range r.leaked {
		use(&kept.result)
	}
	for _, f := range r.followers {
		for _, kept := range f.known {
			use(&kept.result)
		}
	}
}

// restingOnEach groups the results by what they rest on, and frees the numbers that nothing has nor rests on.
func (r *renewal) restingOnEach() grouped {
	g := grouped{starts: make([]uint32, r.ids.last+2)}
	has := make([]bool, r.ids.last+1)
	r.each(func(one *result) {
		has[one.id] = true
		for _, on := range one.on {
			g.starts[on+1]++
		}
	})
	r.ids.free = r.ids.free[:0]
	for id := r.ids.last; id > 0; id-- {
		if !has[id] && g.starts[id+1] == 0 {
			r.ids.free = append(r.ids.free, id)
		}
	}
	for id := 1; id < len(g.starts); id++ {
		g.starts[id] += g.starts[id-1]
	}
	g.all = make([]resultID, g.starts[len(g.starts)-1])
	next := slices.Clone(g.starts)
	r.each(func(one *result) {
		for _, on := range one.on {
			g.all[next[on]] = one.id
			next[on]++
		}
	})
	return g
}

// reached gives the results and all that rest on them in turn.
func (r *renewal) reached(from []resultID) map[resultID]struct{} {
	reached := make(map[resultID]struct{}, len(from))
	todo := slices.Clone(from)
	for len(todo) > 0 {
		id := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if _, met := reached[id]; met {
			continue
		}
		reached[id] = struct{}{}
		todo = append(todo, r.resting.of(id)...)
	}
	return reached
}

// settle compares what was made again with what was there before. Of those due that could not be made there is nothing any
// more.
func (r *renewal) settle(due []resultID) {
	for id, one := range r.open {
		if !one.made() {
			continue
		}
		if !one.alike() {
			r.differs(one)
		}
		delete(r.open, id)
	}
	for _, id := range due {
		if one, open := r.open[id]; open {
			r.differs(one)
			one.remove(r.Inferences)
			delete(r.open, id)
		}
	}
}

func (r *renewal) differs(one renewable) {
	r.changed[one.record().id] = struct{}{}
	r.files[one.record().from.Path()] = struct{}{}
}

// restingOnChanged gives the open results that read one that is another now, in order.
func (r *renewal) restingOnChanged() (due []resultID) {
	for id := range r.changed {
		for _, by := range r.resting.of(id) {
			if _, open := r.open[by]; open {
				due = append(due, by)
			}
		}
	}
	slices.Sort(due)
	return slices.Compact(due)
}

// restoreBut has the open results be what they were that are not among those left: all that they rest on is as it was.
func (r *renewal) restoreBut(left map[resultID]struct{}) {
	for id, one := range r.open {
		if _, stays := left[id]; !stays {
			one.restore()
			delete(r.open, id)
		}
	}
}

// reader gives an analyzer that finds what one that is as strict and reports the same does.
func (r *renewal) reader(key followersKey) *Analyzer {
	if r.by.followersKey() == key {
		return r.by
	}
	by, known := r.reading[key]
	if !known {
		a := r.by
		by = New(a.cb, Config{Strict: key.strict, Features: a.features, Extenders: a.extenders, Extended: a.extended, Analysed: a.analysed, Load: a.load, Asked: a.asks.tell, Inferences: r.Inferences})
		by.enabled = key.enabled
		r.reading[key] = by
	}
	return by
}

// starts has an analyzer begin with nothing in hand.
func (r *renewal) starts(by *Analyzer) *Analyzer {
	by.arena.Reset()
	by.begin(r.in)
	return by
}

// runOf gives the body that the class runs for a member, or the function.
func (r *renewal) runOf(class string, m codex.Member) (declared, bool) {
	if class == token.TextNone {
		now, ok := r.by.cb.Function(m.Name())
		if !ok || now != m && (r.current(m.File()) || now.File().Path() != m.File().Path()) {
			return declared{}, false
		}
		return declared{member: now, kind: FunctionCall, name: now.Name(), exact: true, ok: true}, true
	}
	k, ok := r.by.cb.Class(class)
	if !ok {
		return declared{}, false
	}
	look, ok := k.Method(m.Name())
	if r.current(m.File()) {
		look, ok = k.MethodFrom(m)
	}
	if !ok || look.Member().File().Path() != m.File().Path() {
		return declared{}, false
	}
	d := declaredOf(k, look)
	d.name, d.exact = look.Name(), true
	return d, true
}

// readable tells whether the body of what is declared runs for certain and can be read, as who asks for it found.
func (r *renewal) readable(d declared) bool {
	m := d.member
	if m.Origin() != codex.Declared || m.Flags()&symbols.Abstract != 0 || !r.by.readable(m.File()) {
		return false
	}
	if d.kind == FunctionCall {
		return r.by.cb.OnlyFunction(m.Name())
	}
	return !constructor(m) && d.look.Declaring().Kind() != symbols.Interface && r.by.inheritsCertainly(d)
}

type renewedInference struct {
	*keptInference
	key inferredKey
	was *inference
}

func (n *renewedInference) record() *result      { return &n.result }
func (n *renewedInference) made() bool           { return n.keptInference.made != nil }
func (n *renewedInference) alike() bool          { return n.keptInference.made.sameAs(n.was) }
func (n *renewedInference) restore()             { n.keptInference.made = n.was }
func (n *renewedInference) remove(i *Inferences) { delete(i.known, n.key) }

// question gives what the inference is to be made of now.
func (n *renewedInference) question(r *renewal) (neededInference, bool) {
	switch {
	case n.key.included != nil:
		file := r.by.cb.FileVersion(n.key.included.Path()).Scan
		return neededInference{body: declared{included: file, ok: true}}, file != nil && r.by.readable(file)
	case n.key.member == codex.Member{}:
		k, ok := r.by.cb.Class(n.key.class)
		return neededInference{class: k}, ok && r.by.readsWhole(k)
	}
	d, ok := r.runOf(n.key.class, n.key.member)
	if !ok || !r.readable(d) {
		return neededInference{}, false
	}
	d.received, d.left = n.key.received, n.key.left
	if d.given = n.given; d.given != nil && d.given.member != d.member {
		given := *n.given
		given.member = d.member
		d.given = &given
	}
	return neededInference{body: d}, true
}

// move has the inference be known for the version of its member that the codebase has.
func (n *renewedInference) move(r *renewal) {
	needed, ok := n.question(r)
	if !ok {
		return
	}
	if key := needed.key(); key != n.key && r.known[key] == nil {
		delete(r.known, n.key)
		r.known[key], n.key = n.keptInference, key
	}
}

func (n *renewedInference) again(r *renewal) {
	if needed, ok := n.question(r); ok && needed.key() == n.key {
		r.starts(r.by).inferenceFor(needed)
	}
}

// sameAs tells whether another inference gives the same. Members are told by their names, as those of another version of their
// file are others.
func (i *inference) sameAs(other *inference) bool {
	if i == other {
		return true
	}
	if !types.Equal(i.typ, other.typ) || i.overflows != other.overflows || i.doubted != other.doubted || i.missable != other.missable || i.filled != other.filled || i.late != other.late || i.unmade != other.unmade ||
		!i.quiet.sameAs(other.quiet) || !slices.Equal(i.follows, other.follows) || len(i.slots) != len(other.slots) {
		return false
	}
	if len(i.slots) == 0 {
		return true
	}
	type slotName struct {
		kind  symbols.MemberKind
		name  string
		param int
	}
	named := make(map[slotName]slotValue, len(i.slots))
	for slot, held := range i.slots {
		named[slotName{slot.member.Kind(), slot.member.Name(), slot.param}] = held.slotValue
	}
	for slot, held := range other.slots {
		was, ok := named[slotName{slot.member.Kind(), slot.member.Name(), slot.param}]
		if !ok || !types.Equal(was.typ, held.typ) || was.overflows != held.overflows || was.doubted != held.doubted || was.missable != held.missable {
			return false
		}
	}
	return true
}

type renewedLeak struct {
	*leakedErrors
	key leakedKey
	was []string
}

func (n *renewedLeak) record() *result      { return &n.result }
func (n *renewedLeak) made() bool           { return n.leakedErrors.made }
func (n *renewedLeak) alike() bool          { return slices.Equal(n.names, n.was) }
func (n *renewedLeak) restore()             { n.names, n.leakedErrors.made = n.was, true }
func (n *renewedLeak) remove(i *Inferences) { delete(i.leaked, n.key) }

func (n *renewedLeak) move(r *renewal) {
	if m := n.key.code.Member; !r.current(m.File()) {
		if now, ok := r.memberNow(m); ok {
			key := n.key
			if key.code.Member = now; r.leaked[key] == nil {
				delete(r.leaked, n.key)
				r.leaked[key], n.key = n.leakedErrors, key
			}
		}
	}
}

func (n *renewedLeak) again(r *renewal) {
	if r.current(n.key.code.File()) {
		r.starts(r.reader(followersKey{n.key.strict, r.by.enabled})).leakedBy(n.key.code)
	}
}

type renewedBody struct {
	*followedBody
	by  followersKey
	key followedKey
	was followedBody
}

func (n *renewedBody) record() *result      { return &n.result }
func (n *renewedBody) made() bool           { return n.followedBody.made }
func (n *renewedBody) restore()             { *n.followedBody = n.was }
func (n *renewedBody) remove(i *Inferences) { delete(i.followersOf(n.by).known, n.key) }

func (n *renewedBody) alike() bool {
	return n.shared == n.was.shared && n.given.sameAs(n.was.given)
}

func (g *givenValues) sameAs(other *givenValues) bool {
	return g == other || g != nil && other != nil && slices.Equal(g.all, other.all)
}

func (n *renewedBody) move(r *renewal) {
	known := r.followersOf(n.by).known
	if d, ok := r.runOf(n.key.class, n.key.member); ok {
		if key := r.by.bodyKeyOf(d); key != n.key && known[key] == nil {
			delete(known, n.key)
			known[key], n.key = n.followedBody, key
		}
	}
}

func (n *renewedBody) again(r *renewal) {
	d, ok := r.runOf(n.key.class, n.key.member)
	if !ok || d.member.Flags()&symbols.Abstract != 0 || !r.by.readable(d.member.File()) || r.by.bodyKeyOf(d) != n.key {
		return
	}
	if by := r.starts(r.reader(n.by)); by.sharesBodies() {
		by.followShared(n.key, d)
	}
}

// memberNow finds the member in the version of its file that the codebase has, if only one has its name there.
func (r *renewal) memberNow(m codex.Member) (now codex.Member, ok bool) {
	file := r.by.cb.FileVersion(m.File().Path()).Scan
	if file == nil {
		return now, false
	}
	named := func(members iter.Seq[codex.Member]) bool {
		for one := range members {
			if one.Kind() != m.Kind() || one.Name() != m.Name() {
				continue
			}
			if ok {
				return false
			}
			now, ok = one, true
		}
		return true
	}
	in, within := enclosing(m)
	if !within {
		return now, named(file.Functions()) && ok
	}
	for c := range file.Classes() {
		if c.Name() == in.Name() && !named(c.Members(codex.Unnoted{})) {
			return codex.Member{}, false
		}
	}
	return now, ok
}
