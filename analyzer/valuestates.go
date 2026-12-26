package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	advancedKey = "\\advanced\\"
	finishedKey = "\\finished\\"
	closedKey   = "\\closed\\"
	repeatedKey = "\\repeated\\"
)

type valueStateKind struct {
	key             string
	entered, breaks handling
}

var valueStates = [...]valueStateKind{
	{advancedKey, advances, rewinds},
	{finishedKey, finishes, delegates},
	{closedKey, closes, operates},
}

func isValueStateKey(name string) bool {
	return strings.HasPrefix(name, givenKey) || strings.HasPrefix(name, sharedValueKey) || strings.HasPrefix(name, advancedKey) || strings.HasPrefix(name, finishedKey) || strings.HasPrefix(name, closedKey) || strings.HasPrefix(name, repeatedKey)
}

func valueState(name string) (state valueStateKind, key string, ok bool) {
	for _, state := range valueStates {
		if key, ok := labelled(name, state.key); ok {
			return state, key, true
		}
	}
	return valueStateKind{}, token.TextNone, false
}

func (s *scope) enterState(state, key string) {
	s.put(variable{name: s.arena.Text(state, token.TextVariablePrefix, key), path: true})
}

func (s *scope) enterStateInPart(state, key string) {
	if !s.inState(state, key) {
		s.put(variable{name: s.arena.Text(state, token.TextVariablePrefix, key), path: true, partly: true})
	}
}

func (s *scope) enterStatesInPart(key string, spent handling) {
	for _, state := range valueStates {
		if spent&state.entered != 0 {
			s.enterStateInPart(state.key, key)
		}
	}
}

func (s *scope) takeGained(before *scope) []variable {
	var gained []variable
	s.vars = slices.DeleteFunc(s.vars, func(v variable) bool {
		if !isValueStateKey(v.name) && !isObjectAliasKey(v.name) || before.find(v.name) >= 0 {
			return false
		}
		gained = append(gained, v)
		return true
	})
	return gained
}

func (s *scope) gain(gained []variable, surely bool) {
	for _, v := range gained {
		if s.find(v.name) < 0 {
			v.maybe = v.maybe || !surely
			s.vars = append(s.vars, v)
		}
	}
}

func (s *scope) forgetParts(array string) {
	opened := token.TextVariablePrefix + array + dimOpen
	s.vars = slices.DeleteFunc(s.vars, func(v variable) bool {
		_, _, ok := valueState(v.name)
		return ok && v.partly && strings.Contains(v.name, opened)
	})
}

func holdsMany(key string) bool { return strings.Contains(key, itemSuffix) }

func (s *scope) leaveState(state, key string) {
	if i := s.findLabelled(state, key); i >= 0 {
		s.vars = slices.Delete(s.vars, i, i+1)
	}
}

func (s *scope) inState(state, key string) bool {
	return s.findLabelled(state, key) >= 0
}

func (s *scope) reached(state, key string) bool {
	return s.inState(state, key) || s.anyInState(state, key, func(string) bool { return true })
}

func (s *scope) reachedWhole(state, key string) bool {
	many := holdsMany(key)
	return s.anyInState(state, key, func(held string) bool { return !many || holdsMany(held) })
}

func (s *scope) anyInState(state, key string, counts func(held string) bool) bool {
	if i := s.findLabelled(state, key); i >= 0 && !s.vars[i].partly {
		return true
	}
	if _, _, ok := splitItem(key); !ok {
		return false
	}
	return slices.ContainsFunc(s.vars, func(v variable) bool {
		held, ok := labelled(v.name, state)
		return ok && !v.partly && mayHoldOne(held, key) && counts(held)
	})
}

func (s *scope) leaveStates(key string) {
	s.forgetWhere(func(held string) bool {
		_, label, ok := strings.Cut(held, token.TextVariablePrefix)
		return ok && label == key && isValueStateKey(held)
	})
}

func (a *Analyzer) capturedReplaced(s *scope) {
	if !slices.ContainsFunc(s.vars, func(v variable) bool { return isValueStateKey(v.name) || a.anyOf(v.typ, closedResource) }) {
		return
	}
	a.capturedWrites()
	for _, name := range a.fn.capturedByReference {
		s.leaveStates(name)
	}
	a.handlesReplaced(a.fn.capturedByReference, s)
}
