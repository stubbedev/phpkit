package analyzer

import (
	"slices"
	"sync"
	"sync/atomic"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/types"
)

const (
	inferredLevels  = 4
	wholeLevel      = inferredLevels + 1
	inferredNesting = 8
)

// inferredKey names a body: a function, or a method as the class runs it. One
// without a member is all of the class. One that is received runs on an object of
// exactly that class.
type inferredKey struct {
	class    string
	member   codex.Member
	received bool
}

func (k inferredKey) ofClass() bool { return k.member == codex.Member{} }

// inference is what a body or a class gives. A late one of a body may be another
// where the class of the object is known, as the body calls what that may override.
type inference struct {
	made      sync.Once
	typ       types.Type
	overflows overflow
	doubted   bool
	late      bool
	slots     map[memberSlot]slotValue
}

// neededInference is an inference to make: of a body, or of all of the class when
// there is none.
type neededInference struct {
	body  declared
	class codex.Class
}

func (n *neededInference) key() inferredKey {
	if n.body.ok {
		return inferredKeyOf(n.body)
	}
	return inferredKey{class: n.class.Name()}
}

type inferenceState uint8

const (
	inferenceUnmade inferenceState = iota
	inferenceUnderway
	inferenceWhole
	inferenceCircular
)

// keptInference is what is known of a key. An inference is whole when all it
// rests on is, however far that goes. One that rests on itself through others is
// circular, and so is what rests on a circular one: those are made for each level,
// which rests on what is whole and on lower levels. A body rests on its class at
// the same level.
type keptInference struct {
	state  inferenceState
	maker  *inferenceChain
	whole  *inference
	levels *[inferredLevels]inference
}

// inferenceChain is a run of analyzers of which each infers for the one before.
type inferenceChain struct{ awaits *keptInference }

// waitsFor tells whether an inference that is underway cannot be finished before the
// chain goes on.
func (k *keptInference) waitsFor(chain *inferenceChain) bool {
	for k != nil && k.maker != nil {
		if k.maker == chain {
			return true
		}
		k = k.maker.awaits
	}
	return false
}

// inferences are shared by the analyzers of a codebase that infer alike.
type inferences struct {
	lock     sync.Mutex
	finished *sync.Cond
	known    map[inferredKey]*keptInference
	spare    []*Analyzer
	visited  atomic.Int64
	bodies   atomic.Int64
	bytes    atomic.Int64
}

func newInferences() *inferences {
	i := &inferences{known: map[inferredKey]*keptInference{}}
	i.finished = sync.NewCond(&i.lock)
	return i
}

func (i *inferences) of(key inferredKey) *keptInference {
	kept, ok := i.known[key]
	if !ok {
		kept = &keptInference{}
		i.known[key] = kept
	}
	return kept
}

func (i *inferences) settled(key inferredKey) (*inference, inferenceState) {
	i.lock.Lock()
	defer i.lock.Unlock()
	kept := i.of(key)
	return kept.whole, kept.state
}

// whole has a chain make the inference, unless another one has or does.
func (i *inferences) whole(chain *inferenceChain, key inferredKey, infer func() (*inference, inferenceState)) (made *inference, state inferenceState) {
	i.lock.Lock()
	defer i.lock.Unlock()
	kept := i.of(key)
	for kept.state == inferenceUnderway {
		if kept.waitsFor(chain) {
			return nil, inferenceCircular
		}
		chain.awaits = kept
		i.finished.Wait()
		chain.awaits = nil
	}
	if kept.state != inferenceUnmade {
		return kept.whole, kept.state
	}
	kept.state, kept.maker = inferenceUnderway, chain
	defer func() {
		kept.settle(made, state)
		i.finished.Broadcast()
	}()
	i.lock.Unlock()
	defer i.lock.Lock()
	return infer()
}

func (k *keptInference) settle(whole *inference, state inferenceState) {
	k.maker, k.whole, k.state = nil, whole, state
	if state == inferenceCircular {
		k.levels = &[inferredLevels]inference{}
	}
}

// circular settles what a chain that makes nothing itself finds to rest on itself.
func (i *inferences) circular(key inferredKey) {
	i.lock.Lock()
	defer i.lock.Unlock()
	kept := i.of(key)
	for kept.state == inferenceUnderway {
		i.finished.Wait()
	}
	if kept.state == inferenceUnmade {
		kept.settle(nil, inferenceCircular)
	}
}

func (i *inferences) level(key inferredKey, level uint8) *inference {
	i.lock.Lock()
	defer i.lock.Unlock()
	return &i.of(key).levels[level-1]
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
	strict    Strictness
	features  Feature
	extenders int
	first     *Extender
}

func (a *Analyzer) inferences() *inferences {
	if a.inferred.shared != nil {
		return a.inferred.shared
	}
	if a.load == nil {
		a.inferred.shared = newInferences()
		return a.inferred.shared
	}
	key := inferencesKey{strict: a.inferredStrictly(), features: a.features, extenders: len(a.extenders)}
	if key.extenders > 0 {
		key.first = &a.extenders[0]
	}
	a.inferred.shared = a.cb.Derived(key, func() any { return newInferences() }).(*inferences)
	return a.inferred.shared
}

// askersStrictness is left to who asks for an inference: StrictCallees forgets types in code
// that is right nearly always, and whether an unknown value is reported tells how sure what is
// inferred of it is taken to be.
const askersStrictness = StrictCallees | StrictMixed | StrictImplicitMixed

// inferredStrictly is as strict as can be, but for what is left to who asks.
func (a *Analyzer) inferredStrictly() Strictness {
	return everyStrictness&^askersStrictness | a.strict&askersStrictness
}

// inferrer makes an analyzer that infers the same for all that share inferences. It reports
// nothing.
func (a *Analyzer) inferrer() *Analyzer {
	return New(a.cb, Config{Strict: a.inferredStrictly(), Features: a.features, Extenders: a.extenders, Analysed: a.analysed, Load: a.load, Asked: a.asks.tell})
}

// inferring is what an analyzer holds of inferences: those it asks, and what it
// makes when it is one that infers, which is of a level or whole.
type inferring struct {
	shared  *inferences
	chain   *inferenceChain
	level   uint8
	nested  uint8
	key     inferredKey
	stop    *inferenceStop
	reader  *classReader
	refers  bool
	late    bool
	assumed types.Type
	recurs  bool
	handsOn []ast.NodeID
}

// inferenceStop tells that a whole inference is given up: as it rests on a circular
// one, or for another one to be made first because the chain is too long to go on.
type inferenceStop struct {
	stopped bool
	first   *neededInference
}

func (i *inferring) forget() { i.shared, i.refers = nil, false }

// within gives the state of another analyzer that reads for the same inference.
func (i *inferring) within(r *classReader) inferring {
	return inferring{shared: i.shared, chain: i.chain, level: i.level, nested: i.nested, key: i.key, stop: i.stop, reader: r}
}

func (i *inferring) stopped() bool { return i.stop != nil && i.stop.stopped }

// inferenceFor gives what the body or class gives. There is nothing when that rests
// on itself more often than there are levels.
func (a *Analyzer) inferenceFor(needed neededInference) *inference {
	if a.inferred.stopped() {
		return nil
	}
	key := needed.key()
	whole, state := a.inferences().settled(key)
	if state == inferenceUnmade || state == inferenceUnderway {
		if a.inferred.chain == nil {
			a.inferred.chain = &inferenceChain{}
		}
		if a.inferred.level == wholeLevel {
			return a.nestedInference(&needed)
		}
		whole, state = a.wholeInference(&needed)
	}
	level := uint8(inferredLevels)
	switch {
	case state == inferenceWhole:
		return whole
	case a.inferred.level == wholeLevel:
		a.inferred.stop.stopped = true
		return nil
	case a.inferred.level > 0 && !a.inferred.key.ofClass() && key.ofClass():
		level = a.inferred.level
	case a.inferred.level > 0:
		level = a.inferred.level - 1
	}
	if level == 0 {
		return nil
	}
	made := a.inferred.shared.level(key, level)
	made.made.Do(func() { a.makeInference(&needed, level, 0, made) })
	return made
}

func (a *Analyzer) nestedInference(needed *neededInference) *inference {
	if a.inferred.nested == inferredNesting {
		*a.inferred.stop = inferenceStop{stopped: true, first: needed}
		return nil
	}
	whole, state, first := a.tryInference(needed, a.inferred.nested+1)
	if state != inferenceWhole {
		*a.inferred.stop = inferenceStop{stopped: true, first: first}
	}
	return whole
}

// wholeInference makes an inference, and what is to be made before.
func (a *Analyzer) wholeInference(needed *neededInference) (*inference, inferenceState) {
	pending := []*neededInference{needed}
	for {
		last := len(pending) - 1
		whole, state, first := a.tryInference(pending[last], 1)
		switch {
		case first == nil && last == 0:
			return whole, state
		case first == nil:
			pending = pending[:last]
		case slices.ContainsFunc(pending, func(n *neededInference) bool { return n.key() == first.key() }):
			a.inferred.shared.circular(first.key())
		default:
			pending = append(pending, first)
		}
	}
}

// tryInference makes a whole inference, or gives what to make before.
func (a *Analyzer) tryInference(needed *neededInference, nested uint8) (whole *inference, state inferenceState, first *neededInference) {
	whole, state = a.inferred.shared.whole(a.inferred.chain, needed.key(), func() (*inference, inferenceState) {
		made := &inference{}
		stop := a.makeInference(needed, wholeLevel, nested, made)
		switch {
		case !stop.stopped:
			return made, inferenceWhole
		case stop.first != nil:
			first = stop.first
			return nil, inferenceUnmade
		}
		return nil, inferenceCircular
	})
	return whole, state, first
}

func (a *Analyzer) makeInference(needed *neededInference, level, nested uint8, made *inference) *inferenceStop {
	all, stop := a.inferred.shared, &inferenceStop{}
	reader := all.borrow(a)
	defer all.giveBack(reader)
	reader.inferred = inferring{shared: all, chain: a.inferred.chain, level: level, nested: nested, key: needed.key(), stop: stop}
	if needed.body.ok {
		reader.inferBody(needed.body, a.fileInput(needed.body.member.File()), made)
	} else {
		reader.inferClass(needed.class, a.classInputs(needed.class), made)
	}
	return stop
}
