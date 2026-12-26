package analyzer

import (
	"sync"
	"sync/atomic"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/types"
)

const (
	inferredLevels = 4
	inferredRounds = 6
	preciseRounds  = 2
	inferredBytes  = 1 << 16
)

// inferredKey names a body: a function, or a method as the class runs it. One
// without a member is all of the class.
type inferredKey struct {
	class  string
	member codex.Member
}

// inference is what a body gives when the bodies it calls are followed no
// deeper than a level. One that followed fewer levels than it was allowed is
// the same for every deeper one.
type inference struct {
	made      sync.Once
	typ       types.Type
	overflows overflow
	slots     map[memberSlot]slotValue
	depth     uint8
	cut       bool
}

type inferenceLevels struct {
	levels  [inferredLevels]inference
	settled atomic.Pointer[inference]
}

func (l *inferenceLevels) at(level uint8, infer func(*inference)) *inference {
	if settled := l.settled.Load(); settled != nil && settled.depth <= level {
		return settled
	}
	made := &l.levels[level-1]
	made.made.Do(func() {
		infer(made)
		if !made.cut {
			l.settled.CompareAndSwap(nil, made)
		}
	})
	return made
}

// inferences are shared by the analyzers of a codebase that infer alike.
type inferences struct {
	lock    sync.Mutex
	known   map[inferredKey]*inferenceLevels
	spare   []*Analyzer
	visited atomic.Int64
}

func newInferences() *inferences {
	return &inferences{known: map[inferredKey]*inferenceLevels{}}
}

func (i *inferences) of(key inferredKey) *inferenceLevels {
	i.lock.Lock()
	defer i.lock.Unlock()
	levels, ok := i.known[key]
	if !ok {
		levels = &inferenceLevels{}
		i.known[key] = levels
	}
	return levels
}

func (i *inferences) borrow(asking *Analyzer) *Analyzer {
	i.lock.Lock()
	n := len(i.spare)
	if n == 0 {
		i.lock.Unlock()
		return asking.inferrer()
	}
	defer i.lock.Unlock()
	spare := i.spare[n-1]
	i.spare = i.spare[:n-1]
	return spare
}

func (i *inferences) giveBack(spare *Analyzer) {
	spare.leaveFile()
	spare.inferred = inferring{}
	i.lock.Lock()
	defer i.lock.Unlock()
	i.spare = append(i.spare, spare)
}

type inferencesKey struct {
	features  Feature
	extenders int
	first     *Extender
}

// inferring is what an analyzer holds of inferences: those it asks, and the
// body it reads when it is one that infers.
type inferring struct {
	shared    *inferences
	level     uint8
	key       inferredKey
	reader    *classReader
	unreached bool
	refers    bool
	assumed   types.Type
	asked     bool
	depth     uint8
	cut       bool
}

func (a *Analyzer) infersUndeclared() bool { return a.features&FeatureInferUndeclared != 0 }

func (i *inferring) forget() { i.shared = nil }

// used notes what the reading rests on: that is of a level less than its own,
// unless it is said to be of the same one.
func (i *inferring) used(found *inference, sameLevel bool) {
	depth := found.depth
	if sameLevel {
		depth--
	}
	i.depth, i.cut = max(i.depth, depth), i.cut || found.cut
}

func (a *Analyzer) inferences() *inferences {
	if a.inferred.shared != nil {
		return a.inferred.shared
	}
	if a.load == nil {
		a.inferred.shared = newInferences()
		return a.inferred.shared
	}
	key := inferencesKey{features: a.features, extenders: len(a.extenders)}
	if key.extenders > 0 {
		key.first = &a.extenders[0]
	}
	a.inferred.shared = a.cb.Derived(key, func() any { return newInferences() }).(*inferences)
	return a.inferred.shared
}

// inferrer makes an analyzer that infers the same whoever asks: it reports
// nothing and is as strict as can be.
func (a *Analyzer) inferrer() *Analyzer {
	return New(a.cb, Config{Strict: everyStrictness, Features: a.features, Extenders: a.extenders, Analysed: a.analysed, Load: a.load})
}

// returnedBy gives the type a function or method returns: the declared one, or
// what its body gives when it is certain that this body runs.
func (a *Analyzer) returnedBy(d declared) types.Type {
	if t := a.returnType(d); !t.IsNil() || !a.infersUndeclared() || !a.runsReadably(d) {
		return t
	}
	if d.kind != FunctionCall {
		if held, told := a.privateReturn(d.look); told {
			a.sources.overflows |= held.overflows
			return held.typ
		}
	}
	found := a.inferenceOf(d)
	if found == nil || found.typ.IsNil() {
		return types.Type{}
	}
	a.sources.overflows |= found.overflows & overflowsTyped
	return a.arena.Import(found.typ)
}

func (a *Analyzer) runsReadably(d declared) bool {
	m := d.member
	if a.cb.Builtin(m.File()) || m.Origin() != codex.Declared || !a.readable(m.File()) || m.Flags()&symbols.Abstract != 0 || m.Span().End-m.Span().Start > inferredBytes {
		return false
	}
	if d.kind == FunctionCall {
		return a.cb.OnlyFunction(m.Name())
	}
	return d.exact && !constructor(m) && d.look.Declaring().Kind() != symbols.Interface && a.cb.OnlyClass(d.look.Declaring().Name()) &&
		a.visible(visibilityQuery{receiver: d.class, owner: d.look.Declaring(), kind: symbols.Method, name: d.look.Name()}, d.look.Visibility())
}

func inferredKeyOf(d declared) inferredKey {
	if d.kind == FunctionCall {
		return inferredKey{member: d.member}
	}
	declaring := d.look.Declaring()
	if declaring.Kind() == symbols.Trait {
		return inferredKey{class: d.class.Name(), member: d.member}
	}
	return inferredKey{class: declaring.Name(), member: d.member}
}

func (a *Analyzer) inferenceOf(d declared) *inference {
	key, level := inferredKeyOf(d), uint8(inferredLevels)
	if a.inferred.level > 0 {
		if key == a.inferred.key {
			a.inferred.asked = true
			return &inference{typ: a.inferred.assumed}
		}
		if level = a.inferred.level - 1; level == 0 {
			a.inferred.cut = true
			return nil
		}
	}
	all := a.inferences()
	found := all.of(key).at(level, func(made *inference) {
		reader := all.borrow(a)
		reader.inferred = inferring{shared: all, level: level, key: key}
		reader.inferBody(d, a.fileInput(d.member.File()), made)
		all.giveBack(reader)
	})
	a.inferred.used(found, false)
	return found
}

// inferBody reads the body until what its calls to itself give holds what it
// returns, starting from a body that never returns.
func (a *Analyzer) inferBody(d declared, in Input, made *inference) {
	assumed := types.NewArena()
	a.inferred.assumed = assumed.Never()
	for round := 1; round <= inferredRounds; round++ {
		a.arena.Reset()
		a.begin(in)
		a.inferred.asked = false
		returned, ok := a.returnedFrom(d)
		if !ok {
			break
		}
		before := a.arena.Import(a.inferred.assumed)
		t := a.arena.Inferred(a.arena.Widen(before, returned.typ))
		if isUnknown(t) {
			break
		}
		if round > preciseRounds {
			t = a.arena.Inferred(a.widened(before, t))
		}
		if !a.inferred.asked || types.Equal(before, t) {
			made.typ, made.overflows = keptApart(t), returned.overflows
			break
		}
		a.inferred.assumed = keptApart(t)
	}
	made.depth, made.cut = a.inferred.depth+1, a.inferred.cut
}

func keptApart(t types.Type) types.Type {
	arena := types.NewArena()
	kept := arena.Import(t)
	arena.Freeze()
	return kept
}

func (a *Analyzer) returnedFrom(d declared) (valued, bool) {
	f, body, s, ok := a.followedEntry(d)
	if !ok {
		return valued{}, false
	}
	defer a.release(s)
	f.followed = true
	a.body(f, body, s)
	returned := a.flow.result
	if isVoid(returned.typ) {
		returned = certain(a.arena.Null())
	}
	return returned, true
}

// inferredParams are the types to keep of what a closure is called with.
func (a *Analyzer) inferredParams(given []types.Type) []types.Type {
	if !a.infersUndeclared() {
		return given
	}
	kept := make([]types.Type, len(given))
	for i, t := range given {
		if !t.IsNil() {
			kept[i] = a.arena.Inferred(t)
		}
	}
	return kept
}
