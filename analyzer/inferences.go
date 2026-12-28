package analyzer

import (
	"sync"
	"sync/atomic"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/types"
)

// inferredKey names a body: a function, or a method as the class runs it. One
// without a member is all of the class. One that is received runs on an object of
// exactly that class. One with a left parameter is of what the body leaves in that. One with
// a file is of the code outside of its functions.
type inferredKey struct {
	class    string
	member   codex.Member
	received bool
	left     leftParam
	included *codex.File
}

// inference is what a body or a class gives. A late one of a body may be another
// where the class of the object is known, as the body calls what that may override. Of an
// unmade one nothing is read yet.
type inference struct {
	typ       types.Type
	overflows overflow
	doubted   bool
	missable  bool
	late      bool
	unmade    bool
	slots     map[memberSlot]heldSlot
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

// keptInference is what is known of a key: what it gives, or who makes that.
type keptInference struct {
	maker *inferenceChain
	made  *inference
}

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

func (i *inferences) settled(key inferredKey) *inference {
	i.lock.Lock()
	defer i.lock.Unlock()
	return i.of(key).made
}

// claim gives an inference once another chain has made it. It gives nothing when the chain
// that asks is to make it, or when the other one waits for that chain in turn: both then
// make the same.
func (i *inferences) claim(chain *inferenceChain, key inferredKey) *inference {
	i.lock.Lock()
	defer i.lock.Unlock()
	kept := i.of(key)
	for kept.made == nil && kept.maker != nil && !kept.waitsFor(chain) {
		chain.awaits = kept
		i.finished.Wait()
		chain.awaits = nil
	}
	if kept.made == nil && kept.maker == nil {
		kept.maker = chain
	}
	return kept.made
}

// settle keeps what the last group of a chain gives.
func (i *inferences) settle(chain *inferenceChain) {
	i.lock.Lock()
	defer i.lock.Unlock()
	for at := chain.top().members; at < len(chain.members); at++ {
		m := &chain.members[at]
		if kept := i.of(m.key); kept.made == nil {
			kept.maker, kept.made = nil, m.last()
		}
	}
	i.finished.Broadcast()
}

// leave has others make what a chain has not made, from a member on.
func (i *inferences) leave(chain *inferenceChain, from int) {
	if from == len(chain.members) {
		return
	}
	i.lock.Lock()
	defer i.lock.Unlock()
	for _, m := range chain.members[from:] {
		if kept := i.of(m.key); kept.maker == chain {
			kept.maker = nil
		}
	}
	i.finished.Broadcast()
}

func (i *inferences) borrow(asking *Analyzer) *Analyzer {
	i.lock.Lock()
	n := len(i.spare)
	if n == 0 {
		i.lock.Unlock()
		spare := asking.inferrer()
		spare.consult(asking.cb)
		return spare
	}
	defer i.lock.Unlock()
	spare := i.spare[n-1]
	i.spare = i.spare[:n-1]
	spare.consult(asking.cb)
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
	a.inferred.shared = a.cb.Derived(key, func(*codex.Codebase) any { return newInferences() }).(*inferences)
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

// inferring is what an analyzer holds of inferences: those it asks, and the reading it
// makes when it is one that infers.
type inferring struct {
	shared  *inferences
	chain   *inferenceChain
	reading *groupReading
	reader  *classReader
	refers  bool
	late    bool
	handsOn []ast.NodeID
	// declared are the unions met in the body that is read which somebody declared.
	declared []types.Type
	// strict tells that the body returns one of them.
	strict bool
	left   *leftReading
}

func (i *inferring) forget() { i.shared, i.refers = nil, false }

// within gives the state of another analyzer that reads for the same inference.
func (i *inferring) within(r *classReader) inferring {
	return inferring{shared: i.shared, chain: i.chain, reading: i.reading, reader: r}
}

func (i *inferring) stopped() bool { return i.reading != nil && i.reading.stopped }
