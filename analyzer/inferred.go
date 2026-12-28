package analyzer

import (
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/types"
)

const (
	inferredRounds = 6
	preciseRounds  = 2
	inferredBytes  = 1 << 16
)

func (a *Analyzer) infersUndeclared() bool { return a.features&FeatureInferUndeclared != 0 }

// returnedBy gives the type a function or method returns: the declared one, or
// what its body gives when it is certain that this body runs.
func (a *Analyzer) returnedBy(d declared) types.Type {
	if t := a.returnType(d); !t.IsNil() || !a.infersUndeclared() || !a.runsReadably(d) {
		return t
	}
	if d.kind != FunctionCall {
		if held, told := a.returnedInClass(d); told {
			a.inferredSource(held)
			return held.typ
		}
	}
	found := a.inferenceOf(d)
	if found == nil || found.typ.IsNil() {
		return types.Type{}
	}
	a.inferredSource(slotValue{overflows: found.overflows & overflowsTyped, doubted: found.doubted})
	return a.arena.Import(found.typ)
}

func (a *Analyzer) runsReadably(d declared) bool {
	m := d.member
	if m.Origin() != codex.Declared || m.Flags()&symbols.Abstract != 0 {
		return false
	}
	if d.kind == FunctionCall {
		return a.cb.OnlyFunction(m.Name()) && a.readsShort(m)
	}
	return d.exact && !constructor(m) && d.look.Declaring().Kind() != symbols.Interface && a.cb.OnlyClass(d.look.Declaring().Name()) &&
		a.visible(visibilityQuery{receiver: d.class, owner: d.look.Declaring(), kind: symbols.Method, name: d.look.Name()}, d.look.Visibility()) &&
		a.readsShort(m)
}

// readsShort asks for the file before it looks at the size, which changes with the
// body.
func (a *Analyzer) readsShort(m codex.Member) bool {
	return a.readable(m.File()) && m.Span().End-m.Span().Start <= inferredBytes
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
	if a.inferred.level > 0 && inferredKeyOf(d) == a.inferred.key {
		a.inferred.recurs = true
		return &inference{typ: a.inferred.assumed}
	}
	return a.inferenceFor(neededInference{body: declared{member: d.member, look: d.look, class: d.class, name: d.name, kind: d.kind, exact: d.exact, ok: true}})
}

// inferBody reads the body until what its calls to itself give holds what it
// returns, starting from a body that never returns. The only bool that a body returns
// stays that one, but doubted, so that no condition is called decided by it.
func (a *Analyzer) inferBody(d declared, in Input, made *inference) {
	assumed := types.NewArena()
	a.inferred.assumed = assumed.Never()
	for round := 1; round <= inferredRounds; round++ {
		a.arena.Reset()
		a.begin(in)
		a.inferred.recurs = false
		a.inferred.shared.visited.Add(1)
		returned, ok := a.returnedFrom(d)
		if !ok || a.inferred.stopped() {
			break
		}
		before := a.arena.Import(a.inferred.assumed)
		t := a.grown(before, returned.typ, round)
		if isUnknown(t) {
			break
		}
		if !a.inferred.recurs || types.Equal(before, t) {
			if isBoolLit(returned.typ) {
				t, returned.doubted = returned.typ, true
			}
			made.typ, made.overflows, made.doubted = keptApart(t), returned.overflows, returned.doubted
			break
		}
		a.inferred.assumed = keptApart(t)
	}
}

// grown adds what is found in a round to what was known before. After the first
// rounds it gives up what goes on growing: arrays that hold what they are in get no
// deeper.
func (a *Analyzer) grown(before, found types.Type, round int) types.Type {
	t := a.arena.Inferred(a.arena.Widen(before, found))
	if round <= preciseRounds {
		return t
	}
	t = a.arena.Inferred(a.widened(before, t))
	if depth, deeper := deepened(before, t); deeper {
		return a.arena.Flattened(t, depth)
	}
	return t
}

// deepened tells whether a type holds arrays deeper than the one before, and how deep
// that one does.
func deepened(before, t types.Type) (depth int, deeper bool) {
	if types.Equal(before, t) {
		return 0, false
	}
	depth = max(1, types.ArrayDepth(before))
	return depth, types.ArrayDepth(t) > depth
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
	a.inferred.shared.bodies.Add(1)
	a.inferred.shared.bytes.Add(int64(body.Span().End - body.Span().Start))
	f.followed = true
	if a.inferred.reader == nil {
		a.bindStandIns(d, body.Node(), s)
	}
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
