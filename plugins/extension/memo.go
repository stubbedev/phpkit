package extension

import (
	"strings"

	"github.com/stubbedev/phpkit/codex"
)

type Member struct {
	Class, Name string
}

// Answers keeps what was found of the declarations that a view of the codebase gives. Whoever is
// given an answer is noted to have asked for all that it rests on, also where it was found before
// for another one.
type Answers[K comparable, V any] struct {
	cb   *codex.Codebase
	held map[K]answer[V]
}

type answer[V any] struct {
	gives V
	rests *codex.Asks
}

func NewAnswers[K comparable, V any](cb *codex.Codebase) Answers[K, V] {
	return Answers[K, V]{cb, map[K]answer[V]{}}
}

// Get gives what find gave for the key. One that asks for itself finds the zero value.
func (a Answers[K, V]) Get(key K, find func() V) V {
	if held, ok := a.known(key); ok {
		return held
	}
	return a.find(key, find)
}

func (a Answers[K, V]) known(key K) (V, bool) {
	held, ok := a.held[key]
	if held.rests != nil {
		a.cb.RestsOn(held.rests)
	}
	return held.gives, ok
}

func (a Answers[K, V]) find(key K, find func() V) V {
	var found answer[V]
	a.held[key] = found
	found.rests = a.cb.Noted(func() { found.gives = find() })
	a.held[key] = found
	return found.gives
}

// Memo is Answers by a text that need not outlive the question.
type Memo[V any] struct{ Answers[string, V] }

func NewMemo[V any](cb *codex.Codebase) Memo[V] { return Memo[V]{NewAnswers[string, V](cb)} }

func (m Memo[V]) Get(key string, find func() V) V {
	if held, ok := m.known(key); ok {
		return held
	}
	return m.find(strings.Clone(key), find)
}

// Members is Memo by a member.
type Members[V any] struct{ Answers[Member, V] }

func NewMembers[V any](cb *codex.Codebase) Members[V] { return Members[V]{NewAnswers[Member, V](cb)} }

func (m Members[V]) Get(class, name string, find func() V) V {
	if held, ok := m.known(Member{class, name}); ok {
		return held
	}
	return m.find(Member{strings.Clone(class), strings.Clone(name)}, find)
}

// Once is an answer to one question.
type Once[V any] struct{ Answers[struct{}, V] }

func NewOnce[V any](cb *codex.Codebase) Once[V] { return Once[V]{NewAnswers[struct{}, V](cb)} }

func (o Once[V]) Get(find func() V) V { return o.Answers.Get(struct{}{}, find) }
