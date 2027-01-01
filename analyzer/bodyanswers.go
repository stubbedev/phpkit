package analyzer

import (
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Answered are the asks to which BodyAnswers may tell that two versions of a body answer alike.
var Answered = [...]Ask{AskDemands, AskDeepDemands, AskStatics, AskFollowed, AskClassCalls, AskPropertyReads, AskResultUse, AskSeenWrites, AskOwnWrites, AskDeclaredWrites, AskOnlyReads, AskSetters}

// usesAnswered are the uses that files ask of each other for, limited to what one file tells of its own calls where that is
// how they ask.
var usesAnswered = [...]struct {
	kind    ownUseKind
	limited bool
}{{propertiesSeenWritten, true}, {propertiesWritten, false}, {propertiesWritten, true}, {propertiesDeclaredWritten, false}, {onlyReading, false}}

// BodyAnswers are what the code that calls a function or method learns from its body by one ask, for each class that has the
// method. They stay valid after the analyzer goes on.
type BodyAnswers struct {
	ask  Ask
	all  []bodyAnswer
	sure bool
}

type bodyAnswer struct {
	class string
	// demands are those of who asks for them alone, and then with the returns those of who does while it walks so many other
	// bodies.
	demands [demandNesting + 1]demandsAnswer
	// demandsApart and followedApart tell that the body leads back to itself, so that who came from there gets another
	// answer than these.
	demandsApart, followedApart bool
	statics                     staticAnswer
	followed                    types.Type
	uses                        []useAnswer
	setter                      setterAnswer
	names                       methodNaming
}

// setterAnswer is what a method leaves in the properties of its object, and what it may write there, for who knows the object
// itself and for who knows more below a property. HandsOut is codex.HandsThisOut, which counts for all methods of the class.
type setterAnswer struct {
	writes         []setterWrite
	written        [2]namedWrites
	handsOut, back bool
}

// namedWrites are all properties that a method may write, where these are known.
type namedWrites struct {
	named   []string
	unknown bool
}

// useAnswer is a methodUse, and whether others may find another one.
type useAnswer struct {
	properties, replaced    []string
	escapes, unknown        bool
	bodies                  codex.BodyFlags
	lends, givesThis, apart bool
}

type demandsAnswer struct {
	asked   []demanded
	returns bool
	// whole tells that nothing was left out, so that who asks at another depth may have got this one.
	whole bool
}

// staticAnswer is what a body does to static properties and to those of objects, itself and by what it calls.
type staticAnswer struct {
	writes                   []staticNamed
	touches                  []touchedNamed
	unknown, unnamed, yields bool
}

type staticNamed struct {
	class, property string
	effect          writeEffect
}

type touchedNamed struct {
	// class, declaring and method name the body that writes the property.
	class, declaring, method string
	property, object         string
	effect                   writeEffect
}

// Answers gives what who calls a function, or a method of a class, learns from its body by one of the asks in Answered. What
// the analyzer asks for that is asked by the file of the input, which is to be one that has no code.
func (a *Analyzer) Answers(in Input, ask Ask, class string, m codex.Member) BodyAnswers {
	a.arena.Reset()
	a.begin(in)
	defer a.leaveFile()
	runs, known := a.runsOf(ask, class, m)
	if !known {
		return BodyAnswers{}
	}
	all := make([]bodyAnswer, len(runs))
	for i, d := range runs {
		all[i] = a.answerOf(ask, d)
	}
	return BodyAnswers{ask, all, true}
}

// runsOf gives a body as each class runs it that has it. For what it does to its object that is also as those do that have
// another one in place of it, which may call it as that of their parent.
func (a *Analyzer) runsOf(ask Ask, class string, m codex.Member) ([]declared, bool) {
	if class == token.TextNone {
		return []declared{{member: m, kind: FunctionCall, ok: true}}, a.cb.OnlyFunction(m.Name())
	}
	k, ok := a.cb.Class(class)
	if !ok || k.Decl().Kind() == symbols.Trait || !a.cb.OnlyClass(k.Name()) {
		return nil, false
	}
	if ask.names() {
		own, ok := k.Method(m.Name())
		return []declared{declaredOf(k, own)}, ok && own.Member() == m
	}
	heirs, all := a.cb.Subtypes(k.Name())
	if !all {
		return nil, false
	}
	look, ok := k.Method(m.Name())
	if !ok || look.Member() != m {
		return nil, false
	}
	var runs []declared
	for _, k := range append(slices.Clip(heirs), k) {
		if own, ok := k.Method(m.Name()); ok && own.Member() == m {
			runs = append(runs, declaredOf(k, own))
		} else if ask.RestsOnWork() {
			runs = append(runs, declaredOf(k, look))
		}
	}
	return runs, true
}

func (a *Analyzer) answerOf(ask Ask, d declared) bodyAnswer {
	is := bodyAnswer{class: className(d.class)}
	switch ask {
	case AskDemands, AskDeepDemands:
		a.answerDemands(&is, d)
	case AskStatics:
		is.statics = a.staticAnswerOf(d)
	case AskFollowed:
		a.followedBack = false
		if t := a.followed(d); !t.IsNil() {
			is.followed = keptApart(t)
		}
		is.followedApart = a.followedBack
	case AskSetters:
		if d.kind != FunctionCall {
			is.setter = a.setterAnswerOf(d)
		}
	case AskClassCalls, AskPropertyReads, AskResultUse:
		if d.kind != FunctionCall {
			if m, _, ok := a.namedIn(d.class, d.look, ask); ok {
				is.names = m.kept()
			}
		}
	default:
		is.uses = a.learnedUses(ask, d)
	}
	return is
}

// learnedUses gives what a method does to its object as the ask tells of it, and nothing for a function.
func (a *Analyzer) learnedUses(ask Ask, d declared) (uses []useAnswer) {
	if d.kind == FunctionCall {
		return nil
	}
	w := &a.methodUses
	for _, one := range usesAnswered {
		if useQuestions[one.kind] != ask {
			continue
		}
		asked := useAsk{kind: one.kind}
		if one.limited {
			asked.in = a.file
		}
		w.reset()
		w.answering = d.member.File()
		use := w.found[a.useOf(d.class, d.look, asked)]
		uses = append(uses, useAnswer{keptNames(use.properties.all()), keptNames(use.replaced.all()), use.escapes, use.unknown, use.bodies, use.lends, use.givesThis, w.apart})
	}
	w.reset()
	return uses
}

func (a *Analyzer) setterAnswerOf(d declared) setterAnswer {
	walk := &a.setterWalk
	walk.begin(a, d.class)
	walk.follow(d.look)
	return setterAnswer{
		writes: setterWritesCloned(walk.writes), back: walk.back, handsOut: d.member.Body(a.setterReader()).Flags()&codex.HandsThisOut != 0,
		written: [...]namedWrites{a.namedWritesOf(d, walk.untold), a.namedWritesOf(d, walk.untold|codex.RunsOutside)},
	}
}

func setterWritesCloned(writes []setterWrite) []setterWrite {
	writes = slices.Clone(writes)
	for i := range writes {
		writes[i].property = strings.Clone(writes[i].property)
	}
	return writes
}

// namedWritesOf has the walk look for a property without a name, which finds only what may write any.
func (a *Analyzer) namedWritesOf(d declared, untold codex.BodyFlags) (is namedWrites) {
	walk := propertyWrites{a: a, class: d.class, untold: untold, named: func(body codex.Body, callees calleeWrites) {
		is.named = slices.AppendSeq(append(is.named, callees.lent...), body.WritesAnywhere())
	}}
	if walk.in(d.look) {
		return namedWrites{unknown: true}
	}
	is.named = keptNames(slices.Values(is.named))
	return is
}

// keptNames gives each name once and sorted, to last longer than what it is from.
func keptNames(all iter.Seq[string]) []string {
	names := slices.Compact(slices.Sorted(all))
	for i, name := range names {
		names[i] = strings.Clone(name)
	}
	return names
}

func (a *Analyzer) answerDemands(is *bodyAnswer, d declared) {
	is.demands[0].whole = true
	if site, ok := a.siteFor(d, AskDemands); ok {
		alone, cut := a.walkedDemands(d, site, nil)
		is.demands[0], is.demandsApart = demandsAnswer{asked: apartDemands(alone), whole: cut == cutsNothing}, cut == cutsBack
	}
	var walked *demandWalk
	for depth := 1; depth <= demandNesting; depth++ {
		walked = &demandWalk{a: a, outer: walked, depth: depth}
		clear(a.demands)
		clear(a.surelyReturns)
		asked := apartDemands(a.demandsWithin(d, walked))
		is.demands[depth] = demandsAnswer{asked, a.returnsSurely(d, walked), walked.cut == cutsNothing}
		is.demandsApart = is.demandsApart || walked.cut == cutsBack
	}
}

func apartDemands(all []demanded) []demanded {
	var held []*types.Type
	all = clonedDemands(all, &held)
	types.KeepApart(held...)
	return all
}

// clonedDemands adds the types of the clones to those that are held.
func clonedDemands(all []demanded, held *[]*types.Type) []demanded {
	all = slices.Clone(all)
	for i := range all {
		one := &all[i]
		*held = append(*held, &one.taken, &one.native, &one.taker.value, &one.in.value)
		if one.both != nil {
			one.both = (*[2]demanded)(clonedDemands(one.both[:], held))
		}
	}
	return all
}

func (a *Analyzer) staticAnswerOf(d declared) (is staticAnswer) {
	root, writes := a.staticPlace(d)
	if !writes {
		return is
	}
	reach, u := a.staticsReached(root), &a.staticUses
	is = staticAnswer{unknown: reach.unknown, unnamed: reach.unnamed, yields: u.bodies[root].yields}
	for _, w := range u.writes[reach.writes.from:reach.writes.to] {
		is.writes = append(is.writes, staticNamed{w.declaring.Name(), strings.Clone(w.property), w.effect})
	}
	for _, at := range u.touches[reach.touches.from:reach.touches.to] {
		b := &u.bodies[at]
		by, src := touchedNamed{class: className(b.class), method: b.member.Name()}, a.inferredInput(b.member.File()).Src
		if b.kind != FunctionCall {
			by.declaring = b.look.Declaring().Name()
		}
		for _, t := range u.touched[b.touches.from:b.touches.to] {
			by.property, by.object, by.effect = strings.Clone(t.property), strings.Clone(t.object.Span().Text(src)), t.effect
			is.touches = append(is.touches, by)
		}
	}
	return is
}

// SameTo tells whether other answers are the same to who asked.
func (b BodyAnswers) SameTo(other BodyAnswers) bool {
	return b.ask == other.ask && b.sure && other.sure && slices.EqualFunc(b.all, other.all, func(x, y bodyAnswer) bool {
		if x.class != y.class {
			return false
		}
		switch b.ask {
		case AskDemands, AskDeepDemands:
			return x.demandsAs(b.ask, &y)
		case AskStatics:
			return x.statics.equal(&y.statics)
		case AskFollowed:
			return !x.followedApart && !y.followedApart && types.Equal(x.followed, y.followed)
		case AskSetters:
			return x.setter.equal(&y.setter)
		case AskClassCalls, AskPropertyReads, AskResultUse:
			return x.names.equal(&y.names)
		}
		return slices.EqualFunc(x.uses, y.uses, useAnswer.equal)
	})
}

func (b *bodyAnswer) demandsAs(ask Ask, other *bodyAnswer) bool {
	if b.demandsApart || other.demandsApart {
		return false
	}
	for depth, x := range b.demands {
		y := other.demands[depth]
		if demandsAt(depth) == ask && (x.returns != y.returns || x.whole != y.whole || !slices.EqualFunc(x.asked, y.asked, demanded.equal)) {
			return false
		}
	}
	return true
}

func (u useAnswer) equal(other useAnswer) bool {
	return !u.apart && !other.apart && slices.Equal(u.properties, other.properties) && slices.Equal(u.replaced, other.replaced) && u.escapes == other.escapes &&
		u.unknown == other.unknown && u.bodies == other.bodies && u.lends == other.lends && u.givesThis == other.givesThis
}

func (s *setterAnswer) equal(other *setterAnswer) bool {
	return !s.back && !other.back && s.handsOut == other.handsOut && slices.Equal(s.writes, other.writes) &&
		slices.EqualFunc(s.written[:], other.written[:], func(x, y namedWrites) bool { return x.unknown == y.unknown && slices.Equal(x.named, y.named) })
}

func (d demanded) equal(other demanded) bool {
	if d.both != nil && other.both != nil {
		return d.param == other.param && d.what == other.what && d.both[0].equal(other.both[0]) && d.both[1].equal(other.both[1])
	}
	return d.both == other.both && d.param == other.param && d.what == other.what && d.name == other.name && types.Equal(d.taken, other.taken) &&
		types.Equal(d.native, other.native) && d.taker.equal(other.taker) && d.in.equal(other.in)
}

func (s subject) equal(other subject) bool {
	return s.class == other.class && s.name == other.name && types.Equal(s.value, other.value)
}

func (s *staticAnswer) equal(other *staticAnswer) bool {
	return s.unknown == other.unknown && s.unnamed == other.unnamed && s.yields == other.yields && slices.Equal(s.writes, other.writes) && slices.Equal(s.touches, other.touches)
}
