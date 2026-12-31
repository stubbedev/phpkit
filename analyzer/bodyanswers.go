package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// mostHeirsAnswered is how many classes may inherit a method for its answers to be told of each.
const mostHeirsAnswered = 16

// Answered are the asks to which BodyAnswers may tell that two versions of a body answer alike.
var Answered = [...]Ask{AskDemands, AskDeepDemands, AskStatics, AskFollowed}

// BodyAnswers are what the code that calls a function or method learns from its body, for each class that has the method.
// They stay valid after the analyzer goes on.
type BodyAnswers struct {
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

// Answers gives what who calls a function, or a method of a class, learns from its body. What the analyzer asks for that is
// asked by the file of the input, which is to be one that has no code.
func (a *Analyzer) Answers(in Input, class string, m codex.Member) BodyAnswers {
	a.arena.Reset()
	a.begin(in)
	defer a.leaveFile()
	runs, known := a.runsOf(class, m)
	if !known {
		return BodyAnswers{}
	}
	all := make([]bodyAnswer, len(runs))
	for i, d := range runs {
		all[i] = a.answerOf(d)
	}
	return BodyAnswers{all, true}
}

// runsOf gives a body as each class runs it that has it.
func (a *Analyzer) runsOf(class string, m codex.Member) ([]declared, bool) {
	if class == token.TextNone {
		return []declared{{member: m, kind: FunctionCall, ok: true}}, a.cb.OnlyFunction(m.Name())
	}
	k, ok := a.cb.Class(class)
	if !ok || k.Decl().Kind() == symbols.Trait || !a.cb.OnlyClass(k.Name()) {
		return nil, false
	}
	heirs, all := a.cb.Subtypes(k.Name())
	if !all || len(heirs) > mostHeirsAnswered {
		return nil, false
	}
	var runs []declared
	for _, k := range append(slices.Clip(heirs), k) {
		if look, ok := k.Method(m.Name()); ok && look.Member() == m {
			runs = append(runs, declaredOf(k, look))
		}
	}
	return runs, len(runs) > 0
}

func (a *Analyzer) answerOf(d declared) (is bodyAnswer) {
	is.class = className(d.class)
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
	is.statics = a.staticAnswerOf(d)
	a.followedBack = false
	if t := a.followed(d); !t.IsNil() {
		is.followed = keptApart(t)
	}
	is.followedApart = a.followedBack
	return is
}

func apartDemands(all []demanded) []demanded {
	all = slices.Clone(all)
	for i := range all {
		one := &all[i]
		one.taken, one.native, one.taker.value, one.in.value = keptApart(one.taken), keptApart(one.native), keptApart(one.taker.value), keptApart(one.in.value)
		if one.both != nil {
			both := apartDemands(one.both[:])
			one.both = (*[2]demanded)(both)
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

// SameTo tells whether other answers are the same to who asked this.
func (b BodyAnswers) SameTo(ask Ask, other BodyAnswers) bool {
	return b.sure && other.sure && slices.EqualFunc(b.all, other.all, func(x, y bodyAnswer) bool {
		if x.class != y.class {
			return false
		}
		switch ask {
		case AskDemands, AskDeepDemands:
			return x.demandsAs(ask, &y)
		case AskStatics:
			return x.statics.equal(&y.statics)
		case AskFollowed:
			return !x.followedApart && !y.followedApart && types.Equal(x.followed, y.followed)
		}
		return false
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
