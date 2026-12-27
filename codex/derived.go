package codex

import (
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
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

// memberNames holds what is told of members by their names. Generic are those of the
// methods that return a template of their own, and those that a class gives to methods
// of traits. Supplying tells that there may be classes that are not read yet.
type memberNames struct {
	moved       map[string]mover
	byReference map[string]struct{}
	generic     map[string]struct{}
	supplying   bool
}

// mover is the only class of which moved code names a member that the class has
// itself, or none when there are others.
type mover struct{ class string }

type memberNamesKey struct{}

func (c *Codebase) memberNames() *memberNames {
	return c.Derived(memberNamesKey{}, func() any {
		names := &memberNames{moved: map[string]mover{}, byReference: map[string]struct{}{}, generic: map[string]struct{}{}, supplying: c.supplying}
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
		n.moved[token.ToLowerASCII(name)] = mover{}
	}
	n.addMovers(f)
	for class := range f.Classes() {
		for renamed := range class.Adaptations() {
			n.generic[token.ToLowerASCII(renamed.Alias())] = struct{}{}
		}
	}
	for i := range f.members {
		m := f.members[i]
		if m.kind != symbols.Method {
			continue
		}
		if (Member{f, uint32(i), classMembers}).ReturnsOwnTemplate() {
			n.generic[token.ToLowerASCII(f.str(m.name))] = struct{}{}
		}
		for _, p := range cut(f.params, m.params) {
			if p.flags&symbols.ByRef != 0 {
				n.byReference[token.ToLowerASCII(f.str(m.name))] = struct{}{}
				break
			}
		}
	}
}

// addMovers notes the members that moved code names in the class that has them. What
// a trait has is there in every class that uses it.
func (n *memberNames) addMovers(f *File) {
	for class := range f.Classes() {
		var by mover
		if class.Kind() != symbols.Trait {
			by.class = class.Name()
		}
		for m := range class.Members() {
			if m.Body()&NamedByMoved == 0 {
				continue
			}
			name := token.ToLowerASCII(m.Name())
			if known, ok := n.moved[name]; ok && known != by {
				n.moved[name] = mover{}
				continue
			}
			n.moved[name] = by
		}
	}
}

// MovedCodeReaches tells whether code outside of the class has a closure that writes
// or calls a member of the name, which may be bound to the scope of the class, or a
// callable that may be called in it.
func (c *Codebase) MovedCodeReaches(class, member string) bool {
	by, ok := c.memberNames().moved[token.ToLowerASCII(member)]
	return ok && (by == mover{} || !strings.EqualFold(by.class, class))
}

// TakesReferences tells whether any class has a method of the name that takes an
// argument by reference.
func (c *Codebase) TakesReferences(method string) bool {
	_, ok := c.memberNames().byReference[token.ToLowerASCII(method)]
	return ok
}

// ReturnsOwnTemplate tells whether a call may give a type with a template that the
// function or the method declares itself.
func (m Member) ReturnsOwnTemplate() bool {
	if m.NumTemplates() == 0 {
		return false
	}
	returned, global := m.Type(), m.GlobalReturn()
	return returned.IsNil() || types.HasTemplate(returned) || !global.IsNil() && types.HasTemplate(global)
}

// MethodReturnsOwnTemplate tells whether ReturnsOwnTemplate may hold for a method of
// the name in any class.
func (c *Codebase) MethodReturnsOwnTemplate(method string) bool {
	names := c.memberNames()
	_, ok := names.generic[token.ToLowerASCII(method)]
	return ok || names.supplying
}

type extendedKey struct{}

// extended are the builtin classes that others are a subtype of, by their lower-case name,
// and the names of parents that nothing declares, which may be aliases of builtin ones.
type extended struct {
	builtins map[string]struct{}
	unknown  []string
}

// Extended tells whether a class that is not builtin is a subtype of the builtin one, and
// so may have methods that run in place of the builtin ones.
func (c *Codebase) Extended(builtin string) bool {
	held := c.Derived(extendedKey{}, func() any { return c.extended() }).(*extended)
	if _, ok := held.builtins[token.ToLowerASCII(builtin)]; ok {
		return true
	}
	return slices.ContainsFunc(held.unknown, func(alias string) bool {
		k, ok := c.Class(alias)
		return ok && k.Extends(builtin)
	})
}

func (c *Codebase) extended() *extended {
	builtins := make(map[string]ClassLike, len(c.builtins.classes))
	for class := range c.builtins.Classes() {
		builtins[token.ToLowerASCII(class.Name())] = class
	}
	parents := map[string]string{}
	declared := map[string]struct{}{}
	for _, s := range c.files {
		if s.file == nil {
			continue
		}
		for class := range s.file.Classes() {
			declared[token.ToLowerASCII(class.Name())] = struct{}{}
			for name := range class.supertypes {
				parents[token.ToLowerASCII(name)] = name
			}
		}
	}
	held := &extended{builtins: map[string]struct{}{}}
	for key, name := range parents {
		_, known := declared[key]
		if class, ok := builtins[key]; ok {
			held.add(class, builtins)
		} else if !known {
			held.unknown = append(held.unknown, name)
		}
	}
	return held
}

func (e *extended) add(class ClassLike, builtins map[string]ClassLike) {
	name := token.ToLowerASCII(class.Name())
	if _, known := e.builtins[name]; known {
		return
	}
	e.builtins[name] = struct{}{}
	for parent := range class.supertypes {
		if above, ok := builtins[token.ToLowerASCII(parent)]; ok {
			e.add(above, builtins)
		}
	}
}

// supertypes gives the names of the parent and the interfaces a class is declared with.
func (c ClassLike) supertypes(yield func(string) bool) {
	if parent := c.Parent(); parent != token.TextNone && !yield(parent) {
		return
	}
	for name := range c.Interfaces() {
		if !yield(name) {
			return
		}
	}
}
