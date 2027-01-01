package codex

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// Witness is told what a view of the codebase is asked about one class, and which classes it is
// asked about at all, so that it is known whether another class has the same answers.
type Witness struct {
	met     *Asks
	of      ClassLike
	class   ask
	asked   []question
	unset   []unsetAnswer
	unknown bool
}

type unsetAnswer struct {
	property string
	is       bool
}

// Testimony is what was asked about a class. It is unknown where that is not told, as the bodies of
// its file were read.
type Testimony struct {
	of      ClassLike
	asked   []question
	unset   []unsetAnswer
	unknown bool
}

func NewWitness() *Witness { return &Witness{met: NewAsks()} }

// Turn has the witness begin a testimony about a class.
func (w *Witness) Turn(to ClassLike) {
	w.of, w.class, w.asked, w.unset, w.unknown = to, ofClass.about(to.Name()), w.asked[:0], w.unset[:0], false
}

// Testimony gives what the witness was told since the last Turn.
func (w *Witness) Testimony() Testimony {
	return Testimony{of: w.of, asked: slices.Clone(w.asked), unset: slices.Clone(w.unset), unknown: w.unknown}
}

// Met tells whether the witness was ever told of the class.
func (w *Witness) Met(class ClassLike) bool { return w.met.has(ofClass.about(class.Name())) }

// Known tells whether all that was asked is told.
func (t Testimony) Known() bool { return !t.unknown }

func (w *Witness) hear(q question, class ask) {
	switch {
	case class != w.class:
		w.met.add(class)
	case !slices.Contains(w.asked, q):
		w.asked = append(w.asked, q)
	}
}

func (w *Witness) hearUnset(ask unsetAsk, is bool) {
	answer := unsetAnswer{property: ask.property, is: is}
	if ofClass.about(ask.class) == w.class && !slices.Contains(w.unset, answer) {
		w.unset = append(w.unset, answer)
	}
}

// hearAll hears what was asked for what several are given. Of one that asked for the class it is not
// told apart which members that was for.
func (w *Witness) hearAll(asks *Asks) {
	w.met.share(asks.Shared()...)
	w.met.share(asks)
	if asks.has(w.class) {
		w.hear(ofMembers, w.class)
	}
}

// Tell has the view tell a witness from now on, or nobody, and gives whom it told before.
func (c *Codebase) Tell(w *Witness) *Witness {
	outer := c.witness
	c.witness = w
	return outer
}

// TellFile tells the witness that bodies of a file are read.
func (c *Codebase) TellFile(f *File) {
	if w := c.witness; w != nil && f == w.of.f {
		w.unknown = true
	}
}

// TellRest tells the witness that something is given which was made before for a class, or for types
// that are written as the text.
func (c *Codebase) TellRest(class, text string) {
	if w := c.witness; w != nil && (class == w.of.Name() || strings.Contains(text, w.of.Name())) {
		w.unknown = true
	}
}

// Alone tells whether a class is the only one of its name, has no other name, and nothing extends it.
func (c *Codebase) Alone(class ClassLike) bool {
	k, ok := c.Class(class.Name())
	if !ok || k.Decl() != class || !c.OnlyClass(class.Name()) {
		return false
	}
	heirs, known := c.Heirs(class.Name())
	return known && heirs == 0 && len(c.hierarchy().aliases[classKey(class.Name())]) == 0
}

// Kindred tells whether two classes only differ in their names, in attributes that are not PHP's, and
// in members by which the types of their objects are not compared.
func Kindred(x, y ClassLike) bool {
	t := twins{x.f, y.f}
	_, stringable := x.declaredMethod(token.TextToString)
	_, too := y.declaredMethod(token.TextToString)
	return t.files() && t.classes(*x.r(), *y.r()) && stringable == too && x.KeepsConstructor() == y.KeepsConstructor() &&
		attributesAlike(x, y, ofPHP) && membersAlike(x, y, comparesObjects)
}

func comparesObjects(m Member) bool {
	return m.Kind() == symbols.Property && m.Visibility() == symbols.Public || m.Kind() == symbols.Method && token.EqualFoldASCII(m.Name(), token.TextInvoke)
}

func ofPHP(a Attribute) bool { return !strings.Contains(a.Name(), token.TextNamespaceSeparator) }

// attributesAlike and membersAlike tell whether those of two classes that is accepts are the same.
func attributesAlike(x, y ClassLike, is func(Attribute) bool) bool {
	t := twins{x.f, y.f}
	return alikeWhere(x.r().attributes, y.r().attributes, func(i uint32) Attribute { return Attribute{x.f, i} }, func(i uint32) Attribute { return Attribute{y.f, i} }, is, func(a, b Attribute) bool {
		return t.text(a.r().name, b.r().name) && t.typ(a.r().args, b.r().args)
	})
}

func membersAlike(x, y ClassLike, is func(Member) bool) bool {
	return alikeWhere(x.r().members, y.r().members, func(i uint32) Member { return Member{x.f, i, classMembers} }, func(i uint32) Member { return Member{y.f, i, classMembers} }, is, sameMember)
}

func alikeWhere[T any](x, y list, mine, theirs func(i uint32) T, is func(T) bool, same func(x, y T) bool) bool {
	next := y.first
	following := func() (held T, ok bool) {
		for next < y.first+y.count {
			held = theirs(next)
			next++
			if is(held) {
				return held, true
			}
		}
		return held, false
	}
	for i := x.first; i < x.first+x.count; i++ {
		v := mine(i)
		if !is(v) {
			continue
		}
		if w, ok := following(); !ok || !same(v, w) {
			return false
		}
	}
	_, more := following()
	return !more
}

// AnswersAlike tells whether a class that is Kindred and Alone has the answers that a testimony is
// about. If so, the view notes that it was asked for them.
func (c *Codebase) AnswersAlike(t Testimony, class ClassLike) bool {
	whole := slices.Contains(t.asked, ofMembers)
	asked := func(m Member) bool {
		return whole || slices.Contains(t.asked, membersOf(m.Kind())) || slices.Contains(t.asked, question(hashMember(m.Kind(), m.Name())))
	}
	if !membersAlike(t.of, class, asked) || slices.ContainsFunc(t.unset, func(u unsetAnswer) bool {
		return c.askUnset(unsetAsk{class: class.Name(), property: u.property}) != u.is
	}) {
		return false
	}
	about := ofClass.about(class.Name())
	c.note(about)
	for _, q := range t.asked {
		c.noteOf(q, about)
	}
	return true
}
