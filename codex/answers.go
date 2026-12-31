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
// hostfs.Key, of which BodiesRead tells that.
type Answers struct {
	Extended   []ExtendedAnswer
	Unset      []UnsetAnswer
	BodiesRead []string
}

// Answers gives what the codebase told, sorted, for another codebase of the same files that is to go on in place of this one.
func (c *Codebase) Answers() (told Answers) {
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

// GoOn has the codebase take answers of another one for its own.
func (c *Codebase) GoOn(told Answers) {
	for _, of := range told.Extended {
		c.d.derived.noteExtended(of.Class, of.Is)
	}
	for _, of := range told.Unset {
		c.d.derived.noteUnset(unsetAsk{of.Class, of.Property}, of.Is)
	}
	for _, key := range told.BodiesRead {
		c.d.derived.noteRead(key)
	}
}
