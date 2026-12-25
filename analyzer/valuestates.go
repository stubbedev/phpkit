package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// A value state is what happened to the generator or the resource that a
// variable holds. It stays with the variable until that is written.
const (
	advancedKey = "\\advanced\\"
	finishedKey = "\\finished\\"
	closedKey   = "\\closed\\"
)

// valueStateKind is a state, what enters it and what cannot be done with a value
// that is in it.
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
	return strings.HasPrefix(name, givenKey) || strings.HasPrefix(name, sharedValueKey) || strings.HasPrefix(name, advancedKey) || strings.HasPrefix(name, finishedKey) || strings.HasPrefix(name, closedKey)
}

func valueState(name string) (state valueStateKind, key string, ok bool) {
	for _, state := range valueStates {
		if key, ok := strings.CutPrefix(name, state.key+token.TextVariablePrefix); ok {
			return state, key, true
		}
	}
	return valueStateKind{}, token.TextNone, false
}

func (s *scope) enterState(state, key string) {
	s.put(variable{name: s.arena.Text(state, token.TextVariablePrefix, key), path: true})
}

func (s *scope) leaveState(state, key string) {
	if i := s.find(state + token.TextVariablePrefix + key); i >= 0 {
		s.vars = slices.Delete(s.vars, i, i+1)
	}
}

func (s *scope) inState(state, key string) bool {
	return s.find(state+token.TextVariablePrefix+key) >= 0
}

// reached tells whether a value may be in the state, or an item of the array
// that it is read from.
func (s *scope) reached(state, key string) bool {
	if s.inState(state, key) {
		return true
	}
	array, _, ok := splitItem(key)
	if !ok {
		return false
	}
	prefix := state + token.TextVariablePrefix
	return slices.ContainsFunc(s.vars, func(v variable) bool {
		held, ok := strings.CutPrefix(v.name, prefix)
		return ok && strings.HasPrefix(held, array) && mayHoldOne(held, key)
	})
}

func (s *scope) leaveStates(key string) {
	s.forgetWhere(func(held string) bool {
		_, label, ok := strings.Cut(held, token.TextVariablePrefix)
		return ok && label == key && isValueStateKey(held)
	})
}

// capturedReplaced leaves the states of the variables that a closure of the
// function captures by reference, since it may have given them another value.
func (a *Analyzer) capturedReplaced(s *scope) {
	if !slices.ContainsFunc(s.vars, func(v variable) bool { return isValueStateKey(v.name) }) {
		return
	}
	a.capturedWrites()
	for _, name := range a.fn.capturedByReference {
		s.leaveStates(name)
		if i := s.find(name); i >= 0 {
			s.vars[i].valued = s.vars[i].each(func(t types.Type) types.Type {
				return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
					return a.arena.Resource(types.AnyResource), closedResource(atom)
				})
			})
		}
	}
}
