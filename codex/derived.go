package codex

import "sync"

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
