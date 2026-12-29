package config

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
)

// state is the configuration as far as the code was followed.
type state struct {
	items consteval.Value
	rule  consteval.IndexRule
	// possibly has the keys that may not be there.
	possibly map[string]bool
	version  token.Version
}

func newState(version token.Version) state {
	s := state{rule: consteval.IndexRuleFor(version), possibly: map[string]bool{}, version: version}
	s.items = s.empty()
	return s
}

func (s *state) empty() consteval.Value {
	b := consteval.NewArrayBuilder(0, s.rule)
	return b.Value()
}

func split(key string) []string { return strings.Split(key, separator) }

func join(path []string) string { return strings.Join(path, separator) }

// item gives an item of an array, and one that is not known where the array may have it.
func item(of consteval.Value, key string) (v consteval.Value, found bool) {
	if v, found = of.Lookup(key); found {
		return v, true
	}
	if of.Kind() == consteval.Unknown || of.Kind() == consteval.Array && !of.Complete() {
		return consteval.UnknownValue(), false
	}
	return consteval.Value{}, false
}

// get gives the value at a key, of the Kind Unknown and not found where there may be one.
func (s *state) get(path []string) (v consteval.Value, found bool) {
	v = s.items
	for _, key := range path {
		if v, found = item(v, key); !found {
			return v, false
		}
	}
	return v, true
}

// with gives an array with a value at a path, and arrays above it where there are none.
func (s *state) with(in consteval.Value, path []string, v consteval.Value) consteval.Value {
	above := make([]consteval.Value, len(path))
	for i, key := range path {
		if in.Kind() != consteval.Array && in.Kind() != consteval.Unknown {
			in = s.empty()
		}
		above[i] = in
		in, _ = item(in, key)
	}
	for i, key := range slices.Backward(path) {
		b := consteval.NewArrayBuilderFrom(above[i], s.rule)
		b.Set(consteval.StringValue(key), v)
		v = b.Value()
	}
	return v
}

// surely forgets that the keys above one, and, where all of it is new, those below may not be
// there.
func (s *state) surely(path []string, below bool) {
	for i := range path {
		delete(s.possibly, join(path[:i+1]))
	}
	if !below {
		return
	}
	prefix := join(path) + separator
	for key := range s.possibly {
		if strings.HasPrefix(key, prefix) {
			delete(s.possibly, key)
		}
	}
}

func (s *state) set(path []string, v consteval.Value) {
	s.items = s.with(s.items, path, v)
	s.surely(path, true)
}

// maySet is set by code that may not run.
func (s *state) maySet(path []string, v consteval.Value) {
	was, found := s.get(path)
	switch {
	case found && same(was, v):
		return
	case found:
		s.items = s.with(s.items, path, consteval.UnknownValue())
		return
	case was.Kind() == consteval.Unknown:
		v = was
	}
	for i := range path {
		if _, there := s.get(path[:i+1]); !there {
			s.possibly[join(path[:i+1])] = true
			break
		}
	}
	s.possibly[join(path)] = true
	s.items = s.with(s.items, path, v)
}

func same(a, b consteval.Value) bool { return a.Known() && b.Known() && a.String() == b.String() }

// combine makes the array of the items of a file and those that are set already, which win.
type combine func(s *state, file, set consteval.Value) consteval.Value

func (s *state) merged(file, set consteval.Value) consteval.Value {
	if file.Kind() != consteval.Array || set.Kind() != consteval.Array {
		return consteval.UnknownValue()
	}
	b := consteval.NewArrayBuilder(file.Items().Len()+set.Items().Len(), s.rule)
	b.Merge(file)
	b.Merge(set)
	return b.Value()
}

func (s *state) replaced(file, set consteval.Value) consteval.Value {
	if file.Kind() != consteval.Array || set.Kind() != consteval.Array {
		return consteval.UnknownValue()
	}
	if !set.Complete() {
		return s.merged(file, set)
	}
	b := consteval.NewArrayBuilderFrom(file, s.rule)
	for _, over := range set.Items().All() {
		v := over.Value
		if key, ok := over.Key.StringCast(); ok && v.Kind() == consteval.Array {
			if under, found := file.Lookup(key); found && under.Kind() == consteval.Array {
				v = s.replaced(under, v)
			}
		}
		b.Set(over.Key, v)
	}
	return b.Value()
}

// add puts the items of a file below those that a key has.
func (s *state) add(path []string, file consteval.Value, by combine) {
	set, found := s.get(path)
	if !found && set.Kind() != consteval.Unknown {
		set = s.empty()
	}
	prefix := join(path) + separator
	for key := range s.possibly {
		below, under := strings.CutPrefix(key, prefix)
		if !under {
			continue
		}
		in := state{items: file}
		if v, there := in.get(split(below)); there {
			if was, _ := s.get(split(key)); !same(was, v) {
				set = s.with(set, split(below), consteval.UnknownValue())
			}
			delete(s.possibly, key)
		}
	}
	s.items = s.with(s.items, path, by(s, file, set))
	s.surely(path, false)
}

// mayAdd is add by code that may not run: it changes only what is not there.
func (s *state) mayAdd(path []string, file consteval.Value, by combine) {
	set, found := s.get(path)
	switch {
	case !found:
		s.maySet(path, file)
	case file.Kind() != consteval.Array || set.Kind() != consteval.Array || !file.Complete():
		s.items = s.with(s.items, path, consteval.UnknownValue())
	default:
		all := by(s, file, set)
		for _, over := range all.Items().All() {
			if key, ok := over.Key.StringCast(); ok {
				s.maySet(append(slices.Clip(path), key), over.Value)
			}
		}
	}
}
