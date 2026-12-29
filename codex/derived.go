package codex

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// derived holds what is made of all declarations. Extended is what Extended told of each
// class, and unset what was told of properties that are unset. Both outlive a change so that
// the change can tell whom it concerns.
type derived struct {
	lock     sync.Mutex
	held     map[any]any
	extended map[string]bool
	unset    map[unsetAsk]bool
	read     map[string]struct{}
}

// once gives what create made for the key, which lives until a declaration of the
// codebase changes.
func (d *derived) once(key any, create func() any) any {
	d.lock.Lock()
	defer d.lock.Unlock()
	held, ok := d.held[key]
	if !ok {
		if d.held == nil {
			d.held = map[any]any{}
		}
		held = create()
		d.held[key] = held
	}
	return held
}

func (d *derived) forget() {
	d.lock.Lock()
	defer d.lock.Unlock()
	clear(d.held)
}

// forget lets go before a change of what may be another after it.
func (c *declarations) forget() {
	c.derived.forget()
	c.answered = append(c.answered[:0], ofFiles.about(token.TextNone))
}

// Derived gives what create made for the key, which lives until a declaration of the codebase
// changes. Create is to ask only the view that it is given: whoever is given what it made is
// noted to have asked for all of that. What it made may not hold on to the view.
func (c *Codebase) Derived(key any, create func(view *Codebase) any) any {
	held := c.d.onceAsked(key, func() any {
		asks := NewAsks()
		return asked{create(c.View(asks)), asks}
	}).(asked)
	c.noteAll(held.asks)
	return held.gives
}

// asked is what was made and what the codebase was asked for that.
type asked struct {
	gives any
	asks  *Asks
}

// onceAsked is once for what asks the codebase itself.
func (c *declarations) onceAsked(key any, create func() any) any {
	return c.derived.once(key, func() any { return sync.OnceValue(create) }).(func() any)()
}

// OnlyFunction tells whether no other declaration of the function can run in
// place of the one the codebase chose.
func (c *Codebase) OnlyFunction(name string) bool {
	c.noteName(ofFunction, name)
	return c.d.index.OnlyFunction(name)
}

// OnlyClass is OnlyFunction for a class.
func (c *Codebase) OnlyClass(name string) bool {
	c.noteName(ofClass, name)
	_, _, anonymous := ParseAnonymousClassName(name)
	return anonymous || c.d.index.OnlyClass(name)
}

// memberNames holds what is told of members by their names. Renamed are the names
// that classes give to methods of traits. Supplying tells that there may be classes that
// are not read yet.
type memberNames struct {
	moved       map[string]mover
	byReference map[string]struct{}
	renamed     []renaming
	supplying   bool
}

type renaming struct{ method, alias string }

// mover is the only class of which moved code names a member that the class has
// itself, or none when there are others.
type mover struct{ class string }

// ReadsBodies makes the codebase the codex.BodyReader for who cannot tell for which file
// it reads. BodiesRead then tells it of the file for good.
func (c *Codebase) ReadsBodies(of *File) {
	c.d.derived.lock.Lock()
	defer c.d.derived.lock.Unlock()
	if c.d.derived.read == nil {
		c.d.derived.read = map[string]struct{}{}
	}
	c.d.derived.read[hostfs.Key(of.Path())] = struct{}{}
}

func (c *Codebase) BodiesRead(path string) bool {
	c.d.derived.lock.Lock()
	defer c.d.derived.lock.Unlock()
	_, read := c.d.derived.read[hostfs.Key(path)]
	return read
}

type memberNamesKey struct{}

func (c *declarations) memberNames() *memberNames {
	return c.derived.once(memberNamesKey{}, func() any {
		names := &memberNames{moved: map[string]mover{}, byReference: map[string]struct{}{}, supplying: c.supplying}
		names.add(c.builtins)
		for _, s := range c.files {
			if s.file != nil {
				names.add(s.file)
			}
		}
		names.rename()
		return names
	}).(*memberNames)
}

func (n *memberNames) add(f *File) {
	for name := range f.MovedNames() {
		n.moved[token.ToLowerASCII(name)] = mover{}
	}
	n.addMovers(f)
	for class := range f.Classes() {
		for adapted := range class.Adaptations() {
			if adapted.Alias() != token.TextNone {
				n.renamed = append(n.renamed, renaming{method: token.ToLowerASCII(adapted.Method()), alias: token.ToLowerASCII(adapted.Alias())})
			}
		}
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

// rename tells of each alias what is told of the method, which may be an alias too.
func (n *memberNames) rename() {
	for grown := true; grown; {
		known := len(n.byReference)
		for _, r := range n.renamed {
			if _, ok := n.byReference[r.method]; ok {
				n.byReference[r.alias] = struct{}{}
			}
		}
		grown = len(n.byReference) > known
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
		for m := range class.members() {
			if m.Stated()&NamedByMoved == 0 {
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
	c.noteName(ofMovedCode, member)
	by, ok := c.d.memberNames().moved[token.ToLowerASCII(member)]
	return ok && (by == mover{} || !strings.EqualFold(by.class, class))
}

// TakesReferences tells whether any class may have a method of the name that takes an
// argument by reference.
func (c *Codebase) TakesReferences(method string) bool {
	c.noteName(ofReferences, method)
	names := c.d.memberNames()
	_, ok := names.byReference[token.ToLowerASCII(method)]
	return ok || names.supplying
}

type heirsKey struct{}

// heirs are the classes that each class is the parent of, all by their lower-case names,
// and how many there are below those that were asked for.
type heirs struct {
	lock  sync.Mutex
	of    map[string][]string
	below map[string]int
}

// Heirs counts the classes that extend a class, directly or not. It is not known where
// classes are supplied on demand, which may not be read yet.
func (c *Codebase) Heirs(class string) (count int, known bool) {
	if c.d.supplying {
		return 0, false
	}
	c.note(ofHeirs.of(ofClass.about(class)))
	held := c.d.derived.once(heirsKey{}, func() any { return c.d.heirs(ClassLike.extended) }).(*heirs)
	key := token.ToLowerASCII(class)
	held.lock.Lock()
	defer held.lock.Unlock()
	count, counted := held.below[key]
	if !counted {
		count = held.count(key)
		held.below[key] = count
	}
	return count, true
}

func (c *declarations) heirs(above func(ClassLike, func(string) bool)) *heirs {
	held := &heirs{of: map[string][]string{}, below: map[string]int{}}
	for _, s := range c.files {
		if s.file != nil {
			held.add(s.file, above)
		}
	}
	return held
}

func (h *heirs) add(f *File, above func(ClassLike, func(string) bool)) {
	for class := range f.Classes() {
		above(class, func(parent string) bool {
			key := token.ToLowerASCII(parent)
			h.of[key] = append(h.of[key], class.Name())
			return true
		})
	}
}

func (c ClassLike) extended(yield func(string) bool) {
	if parent := c.Parent(); parent != token.TextNone {
		yield(parent)
	}
}

func (h *heirs) count(class string) int {
	seen := map[string]struct{}{class: {}}
	below := []string{class}
	for i := 0; i < len(below); i++ {
		for _, heir := range h.of[below[i]] {
			heir = token.ToLowerASCII(heir)
			if _, known := seen[heir]; !known {
				seen[heir] = struct{}{}
				below = append(below, heir)
			}
		}
	}
	return len(below) - 1
}

type (
	subtypesKey      struct{}
	builtinHeirsKey  struct{}
	implicitHeirsKey struct{ name string }
)

// hierarchy is what extends or implements what. Aliases are the lower-case names that
// class_alias() gives to each class.
type hierarchy struct {
	below   *heirs
	aliases map[string][]string
}

// hierarchy is not noted: who asks for the subtypes of a class is told when these are others.
func (c *Codebase) hierarchy() hierarchy {
	return c.d.onceAsked(subtypesKey{}, func() any {
		return hierarchy{below: c.d.heirs(ClassLike.supertypes), aliases: c.d.view().aliasesOf()}
	}).(hierarchy)
}

// Subtypes gives the classes, interfaces and enums that extend or implement a class or an
// interface, directly or not, by name, and whether these are all of the project: classes
// that are supplied on demand may not be read yet.
func (c *Codebase) Subtypes(class string) (subtypes []Class, all bool) {
	asked, ok := c.Class(class)
	if !ok {
		return nil, false
	}
	return c.hierarchy().subtypes(c, asked), !c.d.supplying
}

func (h hierarchy) subtypes(c *Codebase, asked Class) []Class {
	c.note(ofSubtypes.of(ofClass.about(asked.Name())))
	builtin := c.d.declaresBuiltin(asked)
	if !builtin && len(h.aliases[asked.Name()]) == 0 && len(h.below.of[token.ToLowerASCII(asked.Name())]) == 0 {
		return nil
	}
	seen := map[string]struct{}{asked.Name(): {}}
	below := []Class{asked}
	add := func(heirs []string) {
		for _, heir := range heirs {
			k, ok := c.Class(heir)
			if !ok || !k.Extends(asked.Name()) {
				continue
			}
			if _, known := seen[k.Name()]; !known {
				seen[k.Name()] = struct{}{}
				below = append(below, k)
			}
		}
	}
	for next := 0; next < len(below); {
		k := below[next]
		next++
		for _, name := range append(slices.Clip(h.aliases[k.Name()]), token.ToLowerASCII(k.Name())) {
			add(h.below.of[name])
		}
		switch {
		case c.d.declaresBuiltin(k):
			add(c.d.builtinHeirs().of[token.ToLowerASCII(k.Name())])
			add(c.d.implicitHeirs(k.Name()))
		case builtin && k.Decl().Kind() == symbols.Trait:
			for _, user := range c.TraitUsers(k.Name()) {
				add([]string{user.Class.Name()})
			}
		}
	}
	below = slices.DeleteFunc(below[1:], func(k Class) bool {
		return c.d.declaresBuiltin(k) || k.Decl().Kind() == symbols.Trait
	})
	slices.SortFunc(below, byClassName)
	return below
}

func (c *declarations) declaresBuiltin(k Class) bool { return k.Decl().File() == c.builtins }

func (c *declarations) builtinHeirs() *heirs {
	return c.derived.once(builtinHeirsKey{}, func() any {
		held := &heirs{of: map[string][]string{}}
		held.add(c.builtins, ClassLike.supertypes)
		return held
	}).(*heirs)
}

// implicitHeirs gives the classes and traits of the project that PHP itself makes implement a
// builtin interface, as it does with an enum.
func (c *declarations) implicitHeirs(name string) []string {
	switch name {
	case token.TextUnitEnum, token.TextBackedEnum, token.TextStringable:
	default:
		return nil
	}
	return c.derived.once(implicitHeirsKey{name}, func() any {
		var heirs []string
		for _, s := range c.files {
			if s.file == nil {
				continue
			}
			for class := range s.file.Classes() {
				if slices.Contains(implicitInterfaces(class, token.Latest), name) {
					heirs = append(heirs, class.Name())
				}
			}
		}
		return heirs
	}).([]string)
}

func byClassName(x, y Class) int { return strings.Compare(x.Name(), y.Name()) }

// aliasesOf gives the lower-case names that class_alias() gives to each class.
func (c *Codebase) aliasesOf() map[string][]string {
	c.d.mu.Lock()
	names := slices.Collect(maps.Keys(c.d.aliases))
	c.d.mu.Unlock()
	of := make(map[string][]string, len(names))
	for _, alias := range names {
		if original, ok := c.Aliased(alias); ok {
			of[original] = append(of[original], alias)
		}
	}
	return of
}

// Overrides gives the methods with a body that run in place of the one that Class.Method
// finds, when the object is of a subtype: those of the subtypes or of the traits they use.
// It tells whether these are all of the project, as Subtypes does.
func (c *Codebase) Overrides(class, method string) (overrides []Lookup, all bool) {
	subtypes, all := c.Subtypes(class)
	seen := map[Member]struct{}{}
	if k, ok := c.Class(class); ok {
		if own, ok := k.Method(method); ok {
			seen[own.Member()] = struct{}{}
		}
	}
	for _, sub := range subtypes {
		look, ok := sub.Method(method)
		if !ok || look.Member().Flags()&symbols.Abstract != 0 || look.Declaring().Kind() == symbols.Interface {
			continue
		}
		if _, known := seen[look.Member()]; !known {
			seen[look.Member()] = struct{}{}
			overrides = append(overrides, look)
		}
	}
	return overrides, all
}

type havingKey struct{ method string }

// Having gives the classes and enums of the project whose objects have a method, their
// own, from a trait or inherited, by name, and whether these are all, as Subtypes does.
func (c *Codebase) Having(method string) (classes []Class, all bool) {
	key := token.ToLowerASCII(method)
	held := c.Derived(havingKey{key}, func(view *Codebase) any { return view.having(key) }).([]*class)
	classes = make([]Class, len(held))
	for i, k := range held {
		classes[i] = Class{k, c}
	}
	return classes, !c.d.supplying
}

func (c *Codebase) having(method string) []*class {
	h := c.hierarchy()
	var classes []*class
	seen := map[string]struct{}{}
	add := func(k Class) {
		if _, known := seen[k.Name()]; !known && k.Decl().Kind() != symbols.Interface {
			seen[k.Name()] = struct{}{}
			classes = append(classes, k.c)
		}
	}
	below := func(class string) {
		if k, ok := c.Class(class); ok {
			add(k)
			for _, sub := range h.subtypes(c, k) {
				add(sub)
			}
		}
	}
	for _, class := range c.declaring(method) {
		if class.Kind() != symbols.Trait {
			below(class.Name())
			continue
		}
		for _, user := range c.TraitUsers(class.Name()) {
			below(user.Class.Name())
		}
	}
	slices.SortFunc(classes, func(x, y *class) int { return strings.Compare(x.decl.Name(), y.decl.Name()) })
	return classes
}

// declaring gives what declares a method, by its lower-case name.
func (c *Codebase) declaring(method string) []ClassLike {
	c.noteName(ofDeclaring, method)
	var found []ClassLike
	for _, s := range c.d.files {
		if s.file == nil || c.Builtin(s.file) {
			continue
		}
		for class := range s.file.Classes() {
			for m := range class.members() {
				if m.Kind() == symbols.Method && token.EqualFoldASCII(m.Name(), method) {
					found = append(found, class)
				}
			}
		}
	}
	return found
}

type extendedKey struct{}

// extended are the builtin classes that others are a subtype of, by their lower-case name,
// and the names of parents that nothing declares, which may be aliases of builtin ones.
type extended struct {
	builtins map[string]struct{}
	unknown  []string
}

// Extended tells whether a class that is not builtin may be a subtype of the builtin one,
// and so have methods that run in place of the builtin ones. Classes that are supplied on
// demand may not be read yet. Set and Remove name the builtin class when they change that.
func (c *Codebase) Extended(builtin string) bool {
	if c.d.supplying {
		return true
	}
	key := token.ToLowerASCII(builtin)
	held := c.d.derived.once(extendedKey{}, func() any { return c.d.extended() }).(*extended)
	_, is := held.builtins[key]
	is = is || slices.ContainsFunc(held.unknown, func(alias string) bool {
		k, ok := c.Class(alias)
		return ok && k.Extends(builtin)
	})
	c.note(ofExtended.of(ofClass.about(key)))
	c.d.derived.noteExtended(key, is)
	return is
}

func (d *derived) noteExtended(key string, is bool) {
	d.lock.Lock()
	defer d.lock.Unlock()
	if d.extended == nil {
		d.extended = map[string]bool{}
	}
	d.extended[key] = is
}

func (c *declarations) extended() *extended {
	builtins := c.builtinClasses()
	parents := map[string]string{}
	declared := map[string]struct{}{}
	for _, s := range c.files {
		if s.file == nil {
			continue
		}
		for class := range s.file.Classes() {
			declared[token.ToLowerASCII(class.Name())] = struct{}{}
		}
		s.file.addSupertypes(parents)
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

func (c *declarations) builtinClasses() map[string]ClassLike {
	builtins := make(map[string]ClassLike, len(c.builtins.classes))
	for class := range c.builtins.Classes() {
		builtins[token.ToLowerASCII(class.Name())] = class
	}
	return builtins
}

// invalidateExtended adds the builtin classes of which Extended may tell something else
// once a file changed: those that its classes begin or cease to be a subtype of. An alias
// may stand for any.
func (c *declarations) invalidateExtended(old, now source, changed []string) []string {
	if len(c.derived.extended) == 0 {
		return changed
	}
	before, after := map[string]string{}, map[string]string{}
	old.file.addSupertypes(before)
	now.file.addSupertypes(after)
	aliased := len(old.aliases)+len(now.aliases) > 0
	if !aliased && maps.Equal(before, after) {
		return changed
	}
	gained, lost := c.builtinsAbove(after, before), c.builtinsAbove(before, after)
	var concerned []string
	for key, is := range c.derived.extended {
		by := gained
		if is {
			by = lost
		}
		if _, ok := by[key]; ok || aliased {
			concerned = append(concerned, key)
		}
	}
	slices.Sort(concerned)
	for _, key := range concerned {
		delete(c.derived.extended, key)
		c.answered = append(c.answered, ofExtended.of(ofClass.about(key)))
		changed = c.invalidate(key, changed)
	}
	return changed
}

// builtinsAbove gives the builtin classes that those of the names which are not among the
// others are or are a subtype of.
func (c *declarations) builtinsAbove(names, others map[string]string) map[string]struct{} {
	above := &extended{builtins: map[string]struct{}{}}
	var builtins map[string]ClassLike
	for key, name := range names {
		if _, ok := others[key]; ok {
			continue
		}
		if class, ok := c.decl(name); ok && c.builtin(class.File()) {
			if builtins == nil {
				builtins = c.builtinClasses()
			}
			above.add(class, builtins)
		}
	}
	return above.builtins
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

// addSupertypes adds the names of the parents and the interfaces of the classes in the file.
func (f *File) addSupertypes(names map[string]string) {
	if f == nil {
		return
	}
	for class := range f.Classes() {
		for name := range class.supertypes {
			names[token.ToLowerASCII(name)] = name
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
