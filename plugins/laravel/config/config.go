// Package config reads the configuration that a Laravel application has once its service
// providers have booted, without running it: what config()->all() gives. It follows the code of
// the providers in the order in which Laravel runs them, and tells where that is not enough.
package config

import (
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Config is the configuration of an application.
//
// These are taken for granted: an object is of the class that it is declared with, or is of the
// framework where that is one of its contracts; the framework itself writes what its public
// methods say; a package that requires neither the framework nor a part of it does not know of the
// configuration, unless a provider of it names that; neither __toString() nor a destructor writes
// any; and a property of a provider is written by its own code only. Environment variables are
// those of the Host, which has to give what a .env file adds.
type Config struct {
	state
	open      []Open
	origins   []origin
	providers []string
	code      *code
	arena     *types.Arena
}

// Place is an expression of a file that gives a key its value.
type Place struct {
	Path string
	Span ast.Span
	node ast.NodeID
	// whole tells that the expression is the value of the key, and not one that has it or is a part.
	whole bool
}

// Entry is a key with what is known of it. Value is of the Kind consteval.Unknown, or has parts
// that are, where it is not known. Is tells of the key: Unknown when it is not known
// whether it is there.
type Entry struct {
	Key   string
	Value consteval.Value
	Is    discovery.Presence
}

// Open is code that may set any key that begins with Key: it computes the rest, or it is not
// known, which Use.Why tells the reason of. Later is of code that something else is given to
// call, so that it may run at another time or never.
type Open struct {
	Place
	Key   string
	Use   analyzer.Use
	Later bool
}

// Providers gives the classes of the providers in the order in which they are registered, those
// of the framework left out. One that waits until something it provides is asked for is among them.
func (c *Config) Providers() []string { return slices.Clone(c.providers) }

// Open gives the code that may set more than is known.
func (c *Config) Open() []Open { return slices.Clone(c.open) }

func (o Open) covers(key string) bool {
	return strings.HasPrefix(key+separator, o.Key) || strings.HasPrefix(o.Key, key+separator)
}

// Change tells when code that is not known may set a key.
type Change uint8

const (
	// Kept tells that no such code does.
	Kept Change = iota
	// ChangedLater is of code that only something else runs, if at all.
	ChangedLater
	ChangedAtBoot
)

// MayChange tells whether any Open code may set a key or one below it.
func (c *Config) MayChange(key string) Change {
	change := Kept
	for _, o := range c.open {
		switch {
		case !o.covers(key):
		case !o.Later:
			return ChangedAtBoot
		default:
			change = ChangedLater
		}
	}
	return change
}

// Get gives a key as config($key) looks it up. What Open code may set besides is not in it,
// which MayChange tells.
func (c *Config) Get(key string) Entry {
	path := split(key)
	v, found := c.get(path)
	e := Entry{Key: key, Value: v, Is: discovery.Present}
	switch {
	case !found && v.Kind() != consteval.Unknown:
		e.Is = discovery.Missing
	case !found || c.maybe(path):
		e.Is = discovery.Unknown
	}
	return e
}

func (c *Config) maybe(path []string) bool {
	for i := range path {
		if c.possibly[join(path[:i+1])] {
			return true
		}
	}
	return false
}

// All tells whether the keys that are known below one, or of all where it is empty, are all that
// there are.
func (c *Config) All(key string) bool {
	of := c.items
	if key != token.TextNone {
		e := c.Get(key)
		if e.Is == discovery.Missing {
			return true
		}
		of = e.Value
	}
	return c.MayChange(key) == Kept && whole(of)
}

func whole(v consteval.Value) bool {
	if v.Kind() != consteval.Array {
		return v.Kind() != consteval.Unknown
	}
	if !v.Complete() {
		return false
	}
	for _, item := range v.Items().All() {
		if !whole(item.Value) {
			return false
		}
	}
	return true
}

// Entries gives the keys that hold no further ones: of what is no array, of an empty one, and of
// one of which no item is known.
func (c *Config) Entries() iter.Seq[Entry] {
	return func(yield func(Entry) bool) {
		c.entries(nil, c.items, yield)
	}
}

func (c *Config) entries(path []string, v consteval.Value, yield func(Entry) bool) bool {
	if v.Kind() != consteval.Array || v.Items().Len() == 0 {
		return len(path) == 0 || yield(c.Get(join(path)))
	}
	for _, item := range v.Items().All() {
		if key, ok := item.Key.StringCast(); ok && !c.entries(append(path, key), item.Value, yield) {
			return false
		}
	}
	return true
}
