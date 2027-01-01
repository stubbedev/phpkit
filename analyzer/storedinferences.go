package analyzer

import (
	"cmp"
	"io"
	"maps"
	"reflect"
	"slices"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/cache"
	"github.com/stubbedev/phpkit/internal/packed"
	"github.com/stubbedev/phpkit/types"
)

// StoredInferences are Inferences as records that tell what they refer to by its number, for InferencesFrom.
type StoredInferences struct {
	storedLayout
	records storedRecords
	arena   *types.Arena
}

// storedLayout has how many there are of each of the storedRecords.
type storedLayout struct {
	files, made, leaks, followers, bodies, slots, params, names, values, on uint32
	arena                                                                   types.Packed
	_                                                                       uint32
}

// storedRecords are the results, each kind in the order of their numbers, and after all of these what they have several of,
// of which each takes as many as it tells.
type storedRecords struct {
	files     []types.TextRef
	made      []storedInference
	leaks     []storedLeak
	followers []storedFollowers
	bodies    []storedFollowed
	slots     []storedSlot
	params    []storedParam
	names     []types.TextRef
	values    []storedHandling
	on        []resultID
}

type storedFacts uint16

const (
	storedReceived storedFacts = 1 << iota
	storedIncluded
	storedOfMember
	storedGiven
	storedLeftShared
	storedQuiet
	storedWritesItems
	storedDoubted
	storedMissable
	storedFilled
	storedLate
	storedUnmade
	storedShared
)

func (f storedFacts) has(one storedFacts) bool { return f&one != 0 }

func (f *storedFacts) note(one storedFacts, is bool) {
	if is {
		*f |= one
	}
}

// storedMember is a member of the file with that number.
type storedMember struct {
	id   codex.MemberID
	file uint32
}

type storedInference struct {
	from                          uint32
	on                            uint32
	member                        storedMember
	class, left                   types.TextRef
	typ                           types.ID
	params, slots, follows, calls uint32
	is                            storedFacts
	nested, leftKinds             uint8
	overflows                     overflow
	_                             [3]byte
}

type storedLeak struct {
	from, on, names uint32
	member          storedMember
	strict          Strictness
	accessor        codex.Accessor
	_               [1]byte
}

type storedFollowers struct {
	enabled codeSet
	bodies  uint32
	strict  Strictness
	_       [2]byte
}

type storedFollowed struct {
	from, on, values uint32
	member           storedMember
	class            types.TextRef
	is               storedFacts
	_                [2]byte
}

type storedSlot struct {
	member         storedMember
	param, changes uint32
	typ            types.ID
	is             storedFacts
	overflows      overflow
	_              [1]byte
}

type storedParam struct {
	name types.TextRef
	typ  types.ID
}

type storedHandling struct {
	name       types.TextRef
	does, part handling
}

// InferencesSchema tells the layout of StoredInferences from any other.
func InferencesSchema(w io.Writer) {
	cache.Layout(w, reflect.TypeFor[storedLayout](), reflect.TypeFor[storedInference](), reflect.TypeFor[storedLeak](), reflect.TypeFor[storedFollowers](), reflect.TypeFor[storedFollowed](),
		reflect.TypeFor[storedSlot](), reflect.TypeFor[storedParam](), reflect.TypeFor[storedHandling]())
	types.PackedSchema(w)
}

// storer collects the records. Numbers are those that the results get, by those that they have.
type storer struct {
	StoredInferences
	files   map[*codex.File]uint32
	numbers []resultID
	last    resultID
}

// Stored gives the results that are known now, in an order that only depends on what they are of.
func (i *Inferences) Stored() *StoredInferences {
	i.lock.Lock()
	defer i.lock.Unlock()
	s := &storer{arena: types.NewArena(), files: map[*codex.File]uint32{}, numbers: make([]resultID, i.ids.last+1)}
	known := slices.SortedFunc(maps.Keys(i.known), compareInferred)
	known = slices.DeleteFunc(known, func(key inferredKey) bool { return i.known[key].made == nil })
	leaks := slices.SortedFunc(maps.Keys(i.leaked), compareLeaked)
	leaks = slices.DeleteFunc(leaks, func(key leakedKey) bool { return !i.leaked[key].made })
	following := slices.SortedFunc(maps.Keys(i.followers), func(x, y followersKey) int {
		return cmp.Or(cmp.Compare(x.strict, y.strict), slices.Compare(x.enabled[:], y.enabled[:]))
	})
	bodies := make([][]followedKey, len(following))
	for _, key := range known {
		s.number(&i.known[key].result)
	}
	for _, key := range leaks {
		s.number(&i.leaked[key].result)
	}
	for at, by := range following {
		of := i.followers[by].known
		bodies[at] = slices.DeleteFunc(slices.SortedFunc(maps.Keys(of), compareFollowed), func(key followedKey) bool { return !of[key].made })
		for _, key := range bodies[at] {
			s.number(&of[key].result)
		}
	}
	for _, key := range known {
		s.inference(key, i.known[key])
	}
	for _, key := range leaks {
		s.leak(key, i.leaked[key])
	}
	for at, by := range following {
		s.records.followers = append(s.records.followers, storedFollowers{enabled: by.enabled, strict: by.strict, bodies: uint32(len(bodies[at]))})
		for _, key := range bodies[at] {
			s.followed(key, i.followers[by].known[key])
		}
	}
	r := &s.records
	s.storedLayout = storedLayout{
		files: uint32(len(r.files)), made: uint32(len(r.made)), leaks: uint32(len(r.leaks)), followers: uint32(len(r.followers)), bodies: uint32(len(r.bodies)),
		slots: uint32(len(r.slots)), params: uint32(len(r.params)), names: uint32(len(r.names)), values: uint32(len(r.values)), on: uint32(len(r.on)), arena: s.arena.Packed(),
	}
	return &s.StoredInferences
}

func compareInferred(x, y inferredKey) int {
	file := func(key inferredKey) string {
		if key.included == nil {
			return key.class
		}
		return key.included.Path()
	}
	return cmp.Or(compareMembers(x.member, y.member), cmp.Compare(file(x), file(y)), compareBools(x.included != nil, y.included != nil), compareBools(x.received, y.received),
		cmp.Compare(x.left.name, y.left.name), cmp.Compare(x.left.given, y.left.given), compareBools(x.left.shared, y.left.shared), cmp.Compare(x.given, y.given))
}

func compareLeaked(x, y leakedKey) int {
	return cmp.Or(compareMembers(x.code.Member, y.code.Member), cmp.Compare(x.code.Accessor, y.code.Accessor), cmp.Compare(x.strict, y.strict))
}

func compareFollowed(x, y followedKey) int {
	return cmp.Or(compareMembers(x.member, y.member), cmp.Compare(x.class, y.class))
}

// compareMembers orders members by their files and then by their places, after none.
func compareMembers(x, y codex.Member) int {
	none := codex.Member{}
	if x == y || x == none || y == none {
		return compareBools(x != none, y != none)
	}
	return cmp.Or(cmp.Compare(x.File().Path(), y.File().Path()), x.ID().Compare(y.ID()))
}

func compareBools(x, y bool) int {
	switch {
	case x == y:
		return 0
	case y:
		return -1
	}
	return 1
}

func (s *storer) number(of *result) {
	s.last++
	s.numbers[of.id] = s.last
}

func (s *storer) file(f *codex.File) uint32 {
	number, known := s.files[f]
	if !known {
		number = uint32(len(s.records.files))
		s.files[f] = number
		s.records.files = append(s.records.files, s.arena.Intern(f.Path()))
	}
	return number
}

func (s *storer) member(m codex.Member) storedMember { return storedMember{m.ID(), s.file(m.File())} }

func (s *storer) typ(t types.Type) types.ID {
	if t.IsNil() {
		return 0
	}
	return s.arena.Import(t).ID()
}

func (s *storer) on(of *result) uint32 {
	from := len(s.records.on)
	for _, on := range of.on {
		s.records.on = append(s.records.on, s.numbers[on])
	}
	slices.Sort(s.records.on[from:])
	return uint32(len(of.on))
}

func (s *storer) names(all []string) uint32 {
	for _, name := range all {
		s.records.names = append(s.records.names, s.arena.Intern(name))
	}
	return uint32(len(all))
}

func (s *storer) inference(key inferredKey, of *keptInference) {
	gives := of.made
	one := storedInference{
		from: s.file(of.from), on: s.on(&of.result), class: s.arena.Intern(key.class), left: s.arena.Intern(key.left.name), leftKinds: uint8(key.left.given),
		typ: s.typ(gives.typ), overflows: gives.overflows, slots: uint32(len(gives.slots)), follows: s.names(gives.follows),
	}
	one.is.note(storedIncluded, key.included != nil)
	one.is.note(storedReceived, key.received)
	one.is.note(storedLeftShared, key.left.shared)
	one.is.note(storedDoubted, gives.doubted)
	one.is.note(storedMissable, gives.missable)
	one.is.note(storedFilled, gives.filled)
	one.is.note(storedLate, gives.late)
	one.is.note(storedUnmade, gives.unmade)
	if key.member != (codex.Member{}) {
		one.is |= storedOfMember
		one.member = s.member(key.member)
	}
	if of.given != nil {
		one.is |= storedGiven
		one.nested, one.params = uint8(of.given.nested), uint32(len(of.given.params))
		for _, p := range of.given.params {
			s.records.params = append(s.records.params, storedParam{s.arena.Intern(p.name), s.typ(p.typ)})
		}
	}
	if gives.quiet != nil {
		one.is |= storedQuiet
		one.is.note(storedWritesItems, gives.quiet.writesItems)
		one.calls = uint32(len(gives.quiet.calls))
		for _, call := range gives.quiet.calls {
			s.records.names = append(s.records.names, s.arena.Intern(call.class), s.arena.Intern(call.name))
		}
	}
	for _, slot := range slices.SortedFunc(maps.Keys(gives.slots), func(x, y memberSlot) int {
		return cmp.Or(compareMembers(x.member, y.member), cmp.Compare(x.param, y.param))
	}) {
		held := gives.slots[slot]
		kept := storedSlot{member: s.member(slot.member), param: uint32(slot.param), changes: uint32(held.changes), typ: s.typ(held.typ), overflows: held.overflows}
		kept.is.note(storedDoubted, held.doubted)
		kept.is.note(storedMissable, held.missable)
		s.records.slots = append(s.records.slots, kept)
	}
	s.records.made = append(s.records.made, one)
}

func (s *storer) leak(key leakedKey, of *leakedErrors) {
	s.records.leaks = append(s.records.leaks, storedLeak{from: s.file(of.from), on: s.on(&of.result), names: s.names(of.names), member: s.member(key.code.Member), strict: key.strict, accessor: key.code.Accessor})
}

func (s *storer) followed(key followedKey, of *followedBody) {
	one := storedFollowed{from: s.file(of.from), on: s.on(&of.result), member: s.member(key.member), class: s.arena.Intern(key.class)}
	one.is.note(storedShared, of.shared)
	if of.given != nil {
		one.is |= storedGiven
		one.values = uint32(len(of.given.all))
		for _, v := range of.given.all {
			s.records.values = append(s.records.values, storedHandling{s.arena.Intern(v.name), v.does, v.part})
		}
	}
	s.records.bodies = append(s.records.bodies, one)
}

func (s *StoredInferences) sections() [][]byte {
	r := &s.records
	nodes, lists, text := s.arena.Sections()
	return [][]byte{
		memory.BorrowValueBytes(&s.storedLayout), memory.BorrowBytes(r.followers), memory.BorrowBytes(r.files), memory.BorrowBytes(r.made), memory.BorrowBytes(r.leaks), memory.BorrowBytes(r.bodies),
		memory.BorrowBytes(r.slots), memory.BorrowBytes(r.params), memory.BorrowBytes(r.names), memory.BorrowBytes(r.values), memory.BorrowBytes(r.on), nodes, lists, text,
	}
}

// EncodedSize is how many bytes Encode writes.
func (s *StoredInferences) EncodedSize() (size int) {
	for _, section := range s.sections() {
		size += len(section)
	}
	return size
}

// Encode writes the records for InferencesFrom.
func (s *StoredInferences) Encode(w io.Writer) error {
	for _, section := range s.sections() {
		if _, err := w.Write(section); err != nil {
			return err
		}
	}
	return nil
}

// restorer takes the records in the order in which they were stored.
type restorer struct {
	StoredInferences
	files []*codex.File
	last  resultID
}

// InferencesFrom gives the results that StoredInferences.Encode wrote, for the same versions of the files that they are of.
// They refer to data, which has to begin at a multiple of 8 bytes and to stay as it is.
func InferencesFrom(data []byte, file func(path string) *codex.File) *Inferences {
	r := restorer{arena: &types.Arena{}}
	rest := data[copy(memory.BorrowValueBytes(&r.storedLayout), data):]
	l, all := &r.storedLayout, &r.records
	rest = packed.Cut(&all.followers, rest, l.followers)
	rest = packed.Cut(&all.files, rest, l.files)
	rest = packed.Cut(&all.made, rest, l.made)
	rest = packed.Cut(&all.leaks, rest, l.leaks)
	rest = packed.Cut(&all.bodies, rest, l.bodies)
	rest = packed.Cut(&all.slots, rest, l.slots)
	rest = packed.Cut(&all.params, rest, l.params)
	rest = packed.Cut(&all.names, rest, l.names)
	rest = packed.Cut(&all.values, rest, l.values)
	rest = packed.Cut(&all.on, rest, l.on)
	r.arena.Unpack(l.arena, rest, rest[l.arena.WordSize():])
	r.files = make([]*codex.File, len(all.files))
	for i, path := range all.files {
		r.files[i] = file(r.arena.TextAt(path))
	}
	i := NewInferences()
	i.known, i.leaked = make(map[inferredKey]*keptInference, len(all.made)), make(map[leakedKey]*leakedErrors, len(all.leaks))
	made := make([]struct {
		kept  keptInference
		gives inference
	}, len(all.made))
	for at := range all.made {
		kept, one := &made[at].kept, &all.made[at]
		kept.result = r.result(one.from, one.on)
		kept.made = &made[at].gives
		i.known[r.inference(one, kept)] = kept
	}
	leaks := make([]leakedErrors, len(all.leaks))
	for at, one := range all.leaks {
		leaks[at] = leakedErrors{result: r.result(one.from, one.on), names: r.names(one.names), made: true}
		i.leaked[leakedKey{codex.Code{Member: r.member(one.member), Accessor: one.accessor}, one.strict}] = &leaks[at]
	}
	bodies := make([]followedBody, len(all.bodies))
	for _, by := range all.followers {
		f := &followers{known: make(map[followedKey]*followedBody, by.bodies)}
		i.followers[followersKey{by.strict, by.enabled}] = f
		for at, one := range taken(&all.bodies, by.bodies) {
			bodies[at] = followedBody{result: r.result(one.from, one.on), given: r.values(one), shared: one.is.has(storedShared), made: true}
			f.known[followedKey{r.arena.TextAt(one.class), r.member(one.member)}] = &bodies[at]
		}
		bodies = bodies[by.bodies:]
	}
	i.ids.last = r.last
	return i
}

// taken takes so many records off their front.
func taken[T any](from *[]T, n uint32) []T {
	front := (*from)[:n:n]
	*from = (*from)[n:]
	return front
}

func (r *restorer) result(from, on uint32) result {
	r.last++
	return result{id: r.last, on: taken(&r.records.on, on), from: r.files[from]}
}

func (r *restorer) member(m storedMember) codex.Member { return r.files[m.file].Member(m.id) }

func (r *restorer) typ(id types.ID) types.Type {
	if id == 0 {
		return types.Type{}
	}
	return r.arena.Type(id)
}

func (r *restorer) names(n uint32) []string {
	if n == 0 {
		return nil
	}
	names := make([]string, n)
	for i, name := range taken(&r.records.names, n) {
		names[i] = r.arena.TextAt(name)
	}
	return names
}

func (r *restorer) values(of storedFollowed) *givenValues {
	if !of.is.has(storedGiven) {
		return nil
	}
	given := &givenValues{}
	if of.values > 0 {
		given.all = make([]givenValue, of.values)
	}
	for i, v := range taken(&r.records.values, of.values) {
		given.all[i] = givenValue{r.arena.TextAt(v.name), v.does, v.part}
	}
	return given
}

func (r *restorer) inference(of *storedInference, kept *keptInference) inferredKey {
	key := inferredKey{class: r.arena.TextAt(of.class), received: of.is.has(storedReceived), left: leftParam{r.arena.TextAt(of.left), passedKinds(of.leftKinds), of.is.has(storedLeftShared)}}
	if of.is.has(storedIncluded) {
		key.included = kept.from
	}
	if of.is.has(storedOfMember) {
		key.member = r.member(of.member)
	}
	if of.is.has(storedGiven) {
		params := make([]givenParam, of.params)
		for i, p := range taken(&r.records.params, of.params) {
			params[i] = givenParam{r.arena.TextAt(p.name), r.typ(p.typ)}
		}
		kept.given = newGivenParams(key.member, params, int(of.nested))
		key.given = kept.given.key
	}
	gives := kept.made
	*gives = inference{
		typ: r.typ(of.typ), overflows: of.overflows, doubted: of.is.has(storedDoubted), missable: of.is.has(storedMissable), filled: of.is.has(storedFilled),
		late: of.is.has(storedLate), unmade: of.is.has(storedUnmade), follows: r.names(of.follows),
	}
	if of.is.has(storedQuiet) {
		gives.quiet = &quietBody{writesItems: of.is.has(storedWritesItems)}
		for range of.calls {
			call := taken(&r.records.names, 2)
			gives.quiet.calls = append(gives.quiet.calls, calledBody{r.arena.TextAt(call[0]), r.arena.TextAt(call[1])})
		}
	}
	if of.slots > 0 {
		gives.slots = make(map[memberSlot]heldSlot, of.slots)
		for _, held := range taken(&r.records.slots, of.slots) {
			gives.slots[memberSlot{r.member(held.member), int(held.param)}] = heldSlot{slotValue{r.typ(held.typ), held.overflows, held.is.has(storedDoubted), held.is.has(storedMissable)}, int(held.changes)}
		}
	}
	return key
}
