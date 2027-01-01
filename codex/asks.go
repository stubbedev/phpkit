package codex

import (
	"iter"
	"slices"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/stubbedev/phpkit/internal/namehash"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// ask is the hash of something that a codebase can be asked for, by the names in it. Two that
// share one are taken for the same, which has a file checked again that need not be.
type ask uint32

// question tells what is asked for by a name.
type question uint32

const (
	ofClass question = iota + 1<<8
	ofFunction
	ofConstant
	ofAllConstants
	ofMovedCode
	ofReferences
	ofDeclaring
	ofMembers
	ofSubtypes
	ofBelow
	ofHeirs
	ofTraitUsers
	ofExtended
	ofUnset
	ofFiles
	ofObjects
	ofFact
	ofMethodsStarting
	ofMarkedMethods
	// ofMembersOf is the first of those about the members of a kind, which has to stay the last here.
	ofMembersOf
)

func membersOf(kind symbols.MemberKind) question { return ofMembersOf + question(kind) }

// startAsked is how much of what a name begins with tells the asks for methods by that apart.
const startAsked = 16

// methodsStarting asks for the methods of which the name begins so.
func methodsStarting(with string) question {
	return question(namehash.Of(uint32(ofMethodsStarting), with[:min(len(with), startAsked)]))
}

func (q question) about(name string) ask { return ask(namehash.Of(uint32(q), name)) }

// of gives what the question asks about a class.
func (q question) of(class ask) ask {
	return ask(namehash.Mixed(uint64(class)<<askBits|uint64(q)) >> askBits)
}

func (class ask) member(kind symbols.MemberKind, name string) ask {
	return class.memberHashed(hashMember(kind, name))
}

func (class ask) memberHashed(hash uint32) ask { return question(hash).of(class) }

const (
	fewestAsks = 16
	fullShare  = 8
	askSpread  = 0x9e3779b1
	recentAsks = 1 << recentBits
	recentBits = 9
	keyBits    = 64

	recentMerged     = 1 << recentMergedBits
	recentMergedBits = 6

	recentClasses   = 1 << recentClassBits
	recentClassBits = 8
	askBits         = 32

	// leastShared is how many asks are referred to where fewer are copied.
	leastShared = 32
)

// Asks are what the code of a file asked a codebase for, also where that found nothing. They
// are an open-addressed table, in which none is zero, and those kept from before, sorted. Several goroutines may add to
// them. Shared are what answers rest on that many files were given: those are settled, and none has others that are not
// here too.
type Asks struct {
	lock   sync.Mutex
	id     uint32
	count  int
	table  []ask
	kept   []uint32
	shared []*Asks
}

var lastAsks atomic.Uint32

func NewAsks() *Asks { return KeptAsks(nil) }

// KeptAsks gives the asks that Asks.Own and Asks.Shared gave, and refers to these.
func KeptAsks(own []uint32, shared ...*Asks) *Asks {
	return &Asks{id: lastAsks.Add(1), kept: own, shared: shared}
}

// Own gives the asks that are not among the Shared, sorted, as numbers which mean the same in each process of one build.
func (a *Asks) Own() []uint32 {
	a.lock.Lock()
	defer a.lock.Unlock()
	return a.sorted()
}

// Shared gives the asks that others have too, which are not to be changed.
func (a *Asks) Shared() []*Asks {
	a.lock.Lock()
	defer a.lock.Unlock()
	return a.shared
}

// Settle has the asks take the least room, for when few are to come.
func (a *Asks) Settle() {
	a.lock.Lock()
	defer a.lock.Unlock()
	a.kept, a.table, a.count, a.shared = a.sorted(), nil, 0, slices.Clip(a.shared)
}

func (a *Asks) sorted() []uint32 {
	if a.count == 0 {
		return a.kept
	}
	all := append(make([]uint32, 0, a.count+len(a.kept)), a.kept...)
	for _, k := range a.table {
		if k != 0 {
			all = append(all, uint32(k))
		}
	}
	slices.Sort(all)
	return all
}

func (a *Asks) keptHas(k ask) bool {
	_, has := slices.BinarySearch(a.kept, uint32(k))
	return has
}

func placeOf(table []ask, k ask) int {
	at := int(uint32(k)*askSpread) & (len(table) - 1)
	for table[at] != 0 && table[at] != k {
		at = (at + 1) & (len(table) - 1)
	}
	return at
}

func (a *Asks) add(k ask) {
	k = max(k, 1)
	a.lock.Lock()
	defer a.lock.Unlock()
	if a.keptHas(k) {
		return
	}
	if a.count*fullShare >= len(a.table)*(fullShare-1) {
		grown := make([]ask, max(fewestAsks, 2*len(a.table)))
		for _, held := range a.table {
			if held != 0 {
				grown[placeOf(grown, held)] = held
			}
		}
		a.table = grown
	}
	if at := placeOf(a.table, k); a.table[at] == 0 {
		a.table[at] = k
		a.count++
	}
}

// Add adds what others were asked for.
func (a *Asks) Add(others *Asks) {
	for _, k := range others.Own() {
		a.add(ask(k))
	}
	a.share(others.Shared()...)
}

func (a *Asks) share(asks ...*Asks) {
	a.lock.Lock()
	defer a.lock.Unlock()
	for _, one := range asks {
		if !slices.Contains(a.shared, one) {
			a.shared = append(a.shared, one)
		}
	}
}

func (a *Asks) has(k ask) bool {
	k = max(k, 1)
	return a.ownHas(k) || slices.ContainsFunc(a.shared, func(shared *Asks) bool { return shared.ownHas(k) })
}

func (a *Asks) ownHas(k ask) bool {
	return len(a.table) > 0 && a.table[placeOf(a.table, k)] != 0 || a.keptHas(k)
}

// Forget empties the asks before the file is analysed again.
func (a *Asks) Forget() {
	a.lock.Lock()
	defer a.lock.Unlock()
	a.id, a.count, a.table, a.kept, a.shared = lastAsks.Add(1), 0, nil, nil, nil
}

// asker notes what a view is asked for. Noted holds what it noted of late, by keys that are
// those of one file, and merged what noteAll did, by the numbers of both. Classes are those it gave of late, for a view that one goroutine asks, and the
// witness is told beside what it notes.
type asker struct {
	keeps   *Asks
	noted   *[recentAsks]atomic.Uint64
	merged  *[recentMerged]atomic.Uint64
	classes *classesByPlace
	witness *Witness
}

// classesByPlace holds classes by the name that they declare, each where the name that was
// asked for lay.
type classesByPlace [recentClasses]namedClass

type namedClass struct {
	name string
	*class
}

func (c *classesByPlace) of(name string) *namedClass {
	at := uint64(uintptr(unsafe.Pointer(unsafe.StringData(name)))) * namehash.Factor //nolint:gosec // the address only chooses a place
	return &c[at>>(keyBits-recentClassBits)]
}

func (a *asker) note(k ask) {
	if a.witness != nil {
		a.witness.met.add(k)
	}
	if a.keeps != nil {
		a.keep(k)
	}
}

func (a *asker) notes() bool { return a.keeps != nil || a.witness != nil }

// noteName notes what the question asks about a name.
func (a *asker) noteName(q question, name string) {
	if a.notes() {
		a.note(q.about(lexer.TrimLeadingSeparator(name)))
	}
}

// noteOf notes what the question asks about a class.
func (a *asker) noteOf(q question, class ask) {
	if a.witness != nil {
		a.witness.hear(q, class)
	}
	if a.keeps != nil {
		a.keep(q.of(class))
	}
}

// noteSome is noteOf for what only some of the members that another question is about answer, which a witness does not tell
// apart.
func (a *asker) noteSome(q, among question, class ask) {
	if a.witness != nil {
		a.witness.hear(among, class)
	}
	if a.keeps != nil {
		a.keep(q.of(class))
	}
}

// noteAll notes what was asked before for what is given now, and settled since.
func (a *asker) noteAll(asks *Asks) {
	if a.witness != nil {
		a.witness.hearAll(asks)
	}
	if a.keeps == nil {
		return
	}
	both := uint64(a.keeps.id)<<askBits | uint64(asks.id)
	held := &a.merged[both*namehash.Factor>>(keyBits-recentMergedBits)]
	if held.Load() == both {
		return
	}
	a.keeps.share(asks.shared...)
	if len(asks.kept) >= leastShared {
		a.keeps.share(asks)
	} else {
		for _, k := range asks.kept {
			a.keep(ask(k))
		}
	}
	held.Store(both)
}

func (a *asker) keep(k ask) {
	key := (uint64(a.keeps.id)<<askBits | uint64(k)) * namehash.Factor
	if held := &a.noted[key>>(keyBits-recentBits)]; held.Load() != key {
		held.Store(key)
		a.keeps.add(k)
	}
}

func (a *asker) keepIn(asks *Asks) {
	if a.keeps = asks; asks != nil && a.noted == nil {
		a.noted, a.merged = new([recentAsks]atomic.Uint64), new([recentMerged]atomic.Uint64)
	}
}

// View gives another view of the codebase, for which several goroutines may ask as long as
// nobody tells it to Keep other asks. Without asks it notes nothing.
func (c *Codebase) View(asks *Asks) *Codebase {
	view := c.d.view()
	view.keepIn(asks)
	return view
}

// Keep has the view note from now on in the asks what it is asked for.
func (c *Codebase) Keep(asks *Asks) {
	if c.classes == nil {
		c.classes = new(classesByPlace)
	}
	c.keepIn(asks)
}

// Kept gives where the view notes what it is asked for.
func (c *Codebase) Kept() *Asks { return c.keeps }

// Beside gives another view that notes wherever this one does, for who keeps it longer than that.
func (c *Codebase) Beside() *Codebase {
	view := c.d.view()
	view.NoteAs(c)
	return view
}

// NoteAs has the view note wherever another one does from now on, and tell the same witness. Both are
// asked by one goroutine.
func (c *Codebase) NoteAs(other *Codebase) { c.asker = other.asker }

// Noted gives what is asked while ask runs, for RestsOn. Who asks the view is noted to have asked
// for that as well.
func (c *Codebase) Noted(ask func()) *Asks {
	asks, notes := NewAsks(), c.asker
	outer := notes.keeps
	func() {
		defer notes.keepIn(outer)
		notes.keepIn(asks)
		ask()
	}()
	asks.Settle()
	notes.noteAll(asks)
	return asks
}

// RestsOn notes that what is given now rests on what was asked before.
func (c *Codebase) RestsOn(asks *Asks) { c.noteAll(asks) }

// NoteAll notes that what is found rests on more declarations than are worth telling apart, so that
// a change of any concerns it.
func (c *Codebase) NoteAll() { c.note(ofFiles.about(token.TextNone)) }

// NoteObjects notes that what is found rests on no more of a class, which there need not be, than what that is built on
// and what on it, the types of those of its properties that PHP lets hold more than scalars, and which magic methods it has.
// That tells what an object of it may hold, but for the constants that the types of properties name, and most changes leave
// it alone. A class on it that could hold and do nothing else than the one that it extends is none of these.
func (c *Codebase) NoteObjects(class string) {
	c.note(ofObjects.about(token.TextNone))
	c.note(ofObjects.of(ofClass.about(class)))
}

// MemberReader is told of each class or trait of which it goes through what that declares, and
// how much that is.
type MemberReader interface {
	ReadsMembers(of ClassLike, members int)
}

// Reader is told what it reads of a file.
type Reader interface {
	BodyReader
	MemberReader
}

// Unnoted is the Reader of code that keeps nothing of what it reads, or only of what PHP itself
// declares.
type Unnoted struct{}

func (Unnoted) ReadsBodies(*File, BodyPart) {}
func (Unnoted) ReadsMembers(ClassLike, int) {}

func (c *Codebase) ReadsMembers(of ClassLike, _ int) {
	c.noteOf(ofMembers, ofClass.about(of.Name()))
}

// DeclaredMethod gives the method of a name that the class or trait itself declares.
func (c ClassLike) DeclaredMethod(by MemberReader, name string) (Member, bool) {
	by.ReadsMembers(c, int(c.r().members.count))
	return c.declaredMethod(name)
}

// Members gives what the class or trait declares to who then rests on all of that.
func (c ClassLike) Members(by MemberReader) iter.Seq[Member] {
	return func(yield func(Member) bool) {
		own := c.r().members
		by.ReadsMembers(c, int(own.count))
		for i := range own.count {
			if !yield(Member{c.f, own.first + i, classMembers}) {
				return
			}
		}
	}
}
