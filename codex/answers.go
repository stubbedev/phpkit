package codex

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// ExtendedAnswer is what Codebase.Extended told of a class.
type ExtendedAnswer struct {
	Class string
	Is    bool
}

// UnsetAnswer is what Codebase.MayBeUnset told of a property, or Codebase.SubclassAccesses of a class where there is none.
type UnsetAnswer struct {
	Class, Property string
	Is              bool
}

// Answers are what a codebase told and compares with what it tells after a change. BodiesRead are the files, by their
// hostfs.Key, of which BodiesRead tells that. SumsUp is what all declarations add up to, which nobody has to go through
// again for that.
type Answers struct {
	Extended   []ExtendedAnswer
	Unset      []UnsetAnswer
	BodiesRead []string
	SumsUp     Sums
	// BuiltOn is what the classes of the files name to be built on.
	BuiltOn []Heir
}

// NamePair is of two names, of which the second may be none.
type NamePair struct{ Of, With string }

func (p NamePair) compare(other NamePair) int {
	return cmp.Or(strings.Compare(p.Of, other.Of), strings.Compare(p.With, other.With))
}

// Sums are what the declarations of a codebase tell of names, each sorted: the members that moved code names with the only
// class that has it, the methods of traits with the names that classes give them, the methods that take an argument by
// reference, the properties that are unset, the classes that have one of PropertyMethods or are above one that does, the builtin
// classes that others are a subtype of, and the names that classes are built on and nothing declares.
type Sums struct {
	Moved, Renamed                []NamePair
	ByReference, Unset, Accessing []string
	Extended, Undeclared          []string
}

// Answers gives what the codebase, of which these are the files, told, sorted, for another codebase of the same files that is to go on in place of this one.
func (c *Codebase) Answers(files []*File) (told Answers) {
	told.BuiltOn = heirsIn(files).all
	names, unsetting := c.d.memberNames(), c.d.unsetting()
	for name, by := range names.moved {
		told.SumsUp.Moved = append(told.SumsUp.Moved, NamePair{name, by.class})
	}
	for _, of := range names.renamed {
		told.SumsUp.Renamed = append(told.SumsUp.Renamed, NamePair{of.method, of.alias})
	}
	slices.SortFunc(told.SumsUp.Moved, NamePair.compare)
	slices.SortFunc(told.SumsUp.Renamed, NamePair.compare)
	told.SumsUp.ByReference = slices.Sorted(maps.Keys(names.byReference))
	told.SumsUp.Unset, told.SumsUp.Accessing = slices.Sorted(maps.Keys(unsetting.unset)), slices.Sorted(maps.Keys(unsetting.accessed))
	extended := c.d.extended()
	told.SumsUp.Extended, told.SumsUp.Undeclared = slices.Sorted(maps.Keys(extended.builtins)), slices.Sorted(slices.Values(extended.unknown))
	d := &c.d.derived
	d.lock.Lock()
	defer d.lock.Unlock()
	for _, class := range slices.Sorted(maps.Keys(d.extended)) {
		told.Extended = append(told.Extended, ExtendedAnswer{class, d.extended[class]})
	}
	for ask, is := range d.unset {
		told.Unset = append(told.Unset, UnsetAnswer{ask.class, ask.property, is})
	}
	slices.SortFunc(told.Unset, func(x, y UnsetAnswer) int {
		return cmp.Or(strings.Compare(x.Class, y.Class), strings.Compare(x.Property, y.Property))
	})
	told.BodiesRead = slices.Sorted(maps.Keys(d.read))
	return told
}

// GoOn has the codebase, of which these are the files, take answers of another one of the same files in this order for its own.
func (c *Codebase) GoOn(files []*File, told Answers) {
	names, unsetting := newMemberNames(), &unsetting{unset: setOf(told.SumsUp.Unset), accessed: setOf(told.SumsUp.Accessing)}
	names.byReference, names.supplying = setOf(told.SumsUp.ByReference), c.d.supplying
	for _, of := range told.SumsUp.Moved {
		names.moved[of.Of] = mover{of.With}
	}
	for _, of := range told.SumsUp.Renamed {
		names.renamed = append(names.renamed, renaming{of.Of, of.With})
	}
	c.d.derived.once(memberNamesKey{}, func() any { return names })
	c.d.derived.once(unsettingKey{}, func() any { return unsetting })
	c.d.derived.once(extendedKey{}, func() any {
		return &extended{builtins: setOf(told.SumsUp.Extended), unknown: told.SumsUp.Undeclared}
	})
	for _, of := range told.Extended {
		c.d.derived.noteExtended(of.Class, of.Is)
	}
	for _, of := range told.Unset {
		c.d.derived.noteUnset(unsetAsk{of.Class, of.Property}, of.Is)
	}
	for _, key := range told.BodiesRead {
		c.d.derived.noteRead(key)
	}
	c.d.declared.goOn(heirs{files, told.BuiltOn})
}

func setOf(names []string) map[string]struct{} {
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[name] = struct{}{}
	}
	return set
}
