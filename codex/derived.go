package codex

import (
	"sync"

	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

type derived struct {
	lock sync.Mutex
	held map[any]any
}

func (d *derived) forget() {
	d.lock.Lock()
	defer d.lock.Unlock()
	clear(d.held)
}

// Derived gives what create made for the key, which lives until a declaration of
// the codebase changes.
func (c *Codebase) Derived(key any, create func() any) any {
	c.derived.lock.Lock()
	defer c.derived.lock.Unlock()
	held, ok := c.derived.held[key]
	if !ok {
		if c.derived.held == nil {
			c.derived.held = map[any]any{}
		}
		held = create()
		c.derived.held[key] = held
	}
	return held
}

// OnlyFunction tells whether no other declaration of the function can run in
// place of the one the codebase chose.
func (c *Codebase) OnlyFunction(name string) bool { return len(c.index.Functions(name)) == 1 }

// OnlyClass is OnlyFunction for a class.
func (c *Codebase) OnlyClass(name string) bool {
	_, _, anonymous := ParseAnonymousClassName(name)
	return anonymous || len(c.index.Classes(name)) == 1
}

type memberNames struct {
	moved       map[string]struct{}
	byReference map[string]struct{}
}

type memberNamesKey struct{}

func (c *Codebase) memberNames() *memberNames {
	return c.Derived(memberNamesKey{}, func() any {
		names := &memberNames{moved: map[string]struct{}{}, byReference: map[string]struct{}{}}
		names.add(c.builtins)
		for _, s := range c.files {
			if s.file != nil {
				names.add(s.file)
			}
		}
		return names
	}).(*memberNames)
}

func (n *memberNames) add(f *File) {
	for name := range f.MovedNames() {
		n.moved[token.ToLowerASCII(name)] = struct{}{}
	}
	for i := range f.members {
		m := f.members[i]
		if m.kind != symbols.Method {
			continue
		}
		for _, p := range cut(f.params, m.params) {
			if p.flags&symbols.ByRef != 0 {
				n.byReference[token.ToLowerASCII(f.str(m.name))] = struct{}{}
				break
			}
		}
	}
}

// MovedCodeReaches tells whether a closure that may be bound to the scope of any
// class, or a callable that may be called in it, writes or calls a member of the
// name.
func (c *Codebase) MovedCodeReaches(member string) bool {
	_, ok := c.memberNames().moved[token.ToLowerASCII(member)]
	return ok
}

// TakesReferences tells whether any class has a method of the name that takes an
// argument by reference.
func (c *Codebase) TakesReferences(method string) bool {
	_, ok := c.memberNames().byReference[token.ToLowerASCII(method)]
	return ok
}
