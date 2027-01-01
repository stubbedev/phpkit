package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Where only the issues of a trait are asked for, a user stands in for others that have the same
// answers to all that the analysis of a method asked about it, whatever else they declare. The method
// is analysed for two such users, which have to give the same, before the others take that over.

const (
	// standInsSoughtFirst are the first users in a row for which a method is analysed in search of two
	// that have the same answers. Where these are all unlike, one more is looked at each time that
	// there were standInsSoughtAfter times as many users, which costs little however many there are.
	standInsSoughtFirst = 6
	standInsSoughtAfter = 2
)

// standIns are those of the methods of a trait for its users. Group gives for each user the
// methods of those that it is Kindred with, or noGroup, and sighted tells whether the user at hand was
// named before it was its turn.
type standIns struct {
	users   []codex.Class
	group   []int
	groups  [][]standIn
	watch   *types.Watch
	witness *codex.Witness
	sighted bool
	at      int
	in      renamer
	from    codex.Class
}

const noGroup = -1

// standIn is the last user that a method was analysed for to stand in for others, what that
// asked, and the issues it gave. It is trusted once another user gave the same.
type standIn struct {
	method    ast.NodeID
	shared    bool
	trusted   bool
	turns     int
	due       int
	class     codex.Class
	testimony codex.Testimony
	asks      []twinAsk
	gave      issueRange
}

// standInsOf gives none where the codebase is not asked by this analyzer alone, where too few users
// are alike, or where what a constructor leaves to the other methods tells them apart.
func (a *Analyzer) standInsOf(trait codex.Class, users []codex.Class, decl symbols.ClassDecl) *standIns {
	if a.rec != nil || a.asks.tell == nil || len(users) < a.leastTwins {
		return nil
	}
	if _, constructs := trait.Method(token.TextConstructor); constructs {
		return nil
	}
	in := &standIns{users: users, group: make([]int, len(users))}
	var first []codex.Class
	var sizes []int
	for i, user := range users {
		in.group[i] = noGroup
		if !a.mayShare(user) || !a.cb.Alone(user.Decl()) {
			continue
		}
		at := 0
		for at < len(first) && !codex.Kindred(first[at].Decl(), user.Decl()) {
			at++
		}
		if at == len(first) {
			first, sizes = append(first, user), append(sizes, 0)
		}
		in.group[i] = at
		sizes[at]++
	}
	var methods []twinMethod
	in.groups = make([][]standIn, len(first))
	for at, size := range sizes {
		if size < a.leastTwins {
			continue
		}
		if methods == nil {
			methods = a.twinMethods(decl)
		}
		in.groups[at] = make([]standIn, len(methods))
		for i, m := range methods {
			in.groups[at][i] = standIn{method: m.id, shared: m.shared}
		}
	}
	if methods == nil {
		return nil
	}
	in.watch, in.witness = types.NewWatch(namesOf(users)), codex.NewWitness()
	return in
}

// turnedTo gives the methods that others may stand in for the user at a place, if there are any.
func (in *standIns) turnedTo(user int) *standIns {
	if in == nil || in.group[user] == noGroup || in.groups[in.group[user]] == nil {
		return nil
	}
	in.at, in.from = user, codex.Class{}
	in.sighted = in.watch.Sighted(user) || in.witness.Met(in.users[user].Decl())
	return in
}

func (in *standIns) of(m ast.Method) *standIn {
	methods := in.groups[in.group[in.at]]
	for i := range methods {
		if methods[i].method == m.ID() {
			return &methods[i]
		}
	}
	return nil
}

func (in *standIns) user() codex.Class { return in.users[in.at] }

// renamed gives what renames the class that stands in to the user.
func (in *standIns) renamed(a *types.Arena, from codex.Class) *renamer {
	if in.from != from {
		in.from, in.in = from, renamerOf(a, from, in.user())
	}
	return &in.in
}

func (a *Analyzer) standInMethod(k, trait codex.Class, m ast.Method) {
	in := a.standIns
	s := in.of(m)
	if s == nil || !s.shared {
		a.method(k, trait, m)
		return
	}
	alike := s.class != (codex.Class{}) && !in.sighted && a.cb.AnswersAlike(s.testimony, k.Decl()) &&
		a.extensionsAlike(s.asks, in.renamed(a.arena, s.class), s.class, k)
	switch {
	case s.trusted && alike:
		a.takeIssues(s.gave, in.renamed(a.arena, s.class))
		return
	case s.trusted, !alike && !s.seeks():
		a.method(k, trait, m)
		return
	}
	before := *s
	a.testify(s, trait, m)
	if alike {
		back := renamerOf(a.arena, k, before.class)
		s.trusted = s.class == k && sameIssues(a.issues[before.gave.from:before.gave.to], a.issues[s.gave.from:s.gave.to], in.renamed(a.arena, before.class), &back)
		s.shared = s.trusted
	}
}

// seeks tells whether it is the turn of a user to be the one that others are compared with.
func (s *standIn) seeks() bool {
	s.turns++
	if s.turns > standInsSoughtFirst && s.turns < s.due {
		return false
	}
	s.due = standInsSoughtAfter * s.turns
	return true
}

// testify analyses a method for the user at hand and keeps what that asked about it. Nobody
// stands in by a method of which not all is told.
func (a *Analyzer) testify(s *standIn, trait codex.Class, m ast.Method) {
	in, k := a.standIns, a.standIns.user()
	a.forgetTypes()
	a.forgetBodies()
	in.witness.Turn(k.Decl())
	a.twin = &twin{group: &twinGroup{classes: []codex.Class{k}}, in: renamerOf(a.arena, k, in.users[(in.at+1)%len(in.users)])}
	a.refusedTwin = false
	told, watch := a.cb.Tell(in.witness), a.arena.Watch(in.watch)
	from := len(a.issues)
	a.method(k, trait, m)
	a.arena.Watch(watch)
	a.cb.Tell(told)
	s.class, s.testimony, s.asks, s.gave = k, in.witness.Testimony(), a.twin.group.passes[0].asks, issueRange{from, len(a.issues)}
	if a.refusedTwin || !s.testimony.Known() {
		s.class = codex.Class{}
	}
	a.twin = nil
}
