package codex

import (
	"cmp"
	"iter"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// FileVersion is what one version of a file declares, or nothing where there is no such version.
type FileVersion struct {
	Table *symbols.Table
	Scan  *File
}

// FileVersion gives the version of a file that the codebase has.
func (c *Codebase) FileVersion(path string) FileVersion {
	table, _ := c.d.index.Table(path)
	return FileVersion{Table: table, Scan: c.d.files[hostfs.Key(path)].file}
}

// DeclaresAs tells whether another version of the file declares the same.
func (d FileVersion) DeclaresAs(other FileVersion) bool {
	return d.Table != nil && other.Table != nil && d.Table.DeclaresAs(other.Table) && d.Scan.DeclaresAs(other.Scan)
}

// Changed tells of which asks a codebase answers something else since a file changed.
type Changed struct {
	any  bool
	asks []ask
	// named are the hashes of the members of which something else is told in any class, and above the classes that are others
	// themselves, or on which these are built or were. Both are sorted.
	named []uint32
	above []ask
}

// Any tells that it may be any.
func (c Changed) Any() bool { return c.any }

// Concerns tells whether one of the asks may be answered with something else.
func (c Changed) Concerns(asks *Asks) bool {
	return c.any || slices.ContainsFunc(c.asks, asks.has)
}

// Overriding tells whether Codebase.Overrides may give something else.
func (c Changed) Overriding(class string, kind symbols.MemberKind, name string) bool {
	if c.any || c.has(kind, name) {
		return true
	}
	_, above := slices.BinarySearch(c.above, ofClass.about(class))
	return above
}

// Having tells whether Codebase.Having may give something else, or a method of one of those.
func (c Changed) Having(method string) bool {
	return c.any || len(c.above) > 0 || c.has(symbols.Method, method)
}

func (c Changed) has(kind symbols.MemberKind, name string) bool {
	_, named := slices.BinarySearch(c.named, hashMember(kind, name))
	return named
}

// JoinChanged gives what any of the changes did.
func JoinChanged(changes []Changed) Changed {
	if slices.ContainsFunc(changes, Changed.Any) {
		return Changed{any: true}
	}
	return Changed{
		asks:  joined(changes, func(c Changed) []ask { return c.asks }),
		named: joined(changes, func(c Changed) []uint32 { return c.named }),
		above: joined(changes, func(c Changed) []ask { return c.above }),
	}
}

func joined[T cmp.Ordered](changes []Changed, of func(Changed) []T) (all []T) {
	for _, c := range changes {
		all = append(all, of(c)...)
	}
	slices.Sort(all)
	return slices.Compact(all)
}

// Changed gives what the last Set or Remove changed, which gave the file at the path another
// version.
func (c *Codebase) Changed(path string, was, is FileVersion) Changed {
	replaced := was.Table != nil && is.Table != nil
	if replaced && was.Table.LinksAs(is.Table) && was.DeclaresAs(is) {
		asks := slices.Clone(c.d.answered)
		if c.d.answersOthers() {
			asks = append(asks, ofObjects.about(token.TextNone))
		}
		return Changed{asks: asks}
	}
	if replaced && !was.Table.LinksAs(is.Table) || !replaced && (was.links() || is.links()) {
		return Changed{any: true}
	}
	d := difference{d: c.d, changed: map[ask]struct{}{}, classes: map[ask]struct{}{}, members: map[ask][]changedMember{}, named: map[uint32]struct{}{}, above: map[ask]struct{}{}, telling: map[ask]struct{}{}}
	for _, k := range c.d.answered {
		d.add(k)
	}
	d.classLikes(was, is)
	d.functions(was, is)
	d.constants(was, is)
	d.byName(was.Scan, is.Scan)
	d.kin(was.Scan, is.Scan)
	d.below()
	d.builtOn(was.Scan)
	if d.links {
		return Changed{any: true}
	}
	if c.d.answersOthers() {
		d.add(ofObjects.about(token.TextNone))
	}
	d.objects(was.Scan, is.Scan)
	return d.asks()
}

func (d *difference) asks() Changed {
	return Changed{asks: slices.Sorted(maps.Keys(d.changed)), named: slices.Sorted(maps.Keys(d.named)), above: slices.Sorted(maps.Keys(d.above))}
}

func (d FileVersion) links() bool {
	return d.Table != nil && d.Table.NumIncludes()+d.Table.NumAliases() > 0
}

type memberName struct {
	kind symbols.MemberKind
	name string
}

// changedMember is a member that is another. Marked tells that it has or had an attribute.
type changedMember struct {
	memberName
	marked bool
}

// mayTellOfObjects tells whether the member may be of what NoteObjects names.
func (m memberName) mayTellOfObjects() bool {
	return m.kind == symbols.Property || m.kind == symbols.Method && strings.HasPrefix(m.name, token.TextMagicPrefix) && m.name != token.TextConstructor
}

func nameOfMember(m Member) memberName {
	if m.Kind() == symbols.Method {
		return memberName{m.Kind(), token.ToLowerASCII(m.Name())}
	}
	return memberName{m.Kind(), m.Name()}
}

func (m memberName) names(version Member) bool { return nameOfMember(version) == m }

// mayHoldObjects tells whether the types of a property let it hold more than scalars, as far as it says itself.
func (m Member) mayHoldObjects() bool {
	return m.Kind() == symbols.Property && (!m.DocType().IsNil() || !m.Native().ScalarOrNull())
}

// holdsAlike tells whether two versions of a property have the same types.
func holdsAlike(x, y Member) bool {
	t := twins{x.f, y.f}
	return x.Flags() == y.Flags() && x.Doc() == y.Doc() && t.typ(x.r().native, y.r().native) && t.typ(x.r().docType, y.r().docType)
}

// tellsOfObjects tells whether a member of a class that is another is of what NoteObjects names, in one of its versions.
func (d *difference) tellsOfObjects(class string, m memberName, had, has []Member) bool {
	if m.kind != symbols.Property {
		return m.mayTellOfObjects()
	}
	other := func(version Member) bool { return !m.names(version) }
	had, has = slices.DeleteFunc(slices.Clone(had), other), slices.DeleteFunc(slices.Clone(has), other)
	if slices.EqualFunc(had, has, holdsAlike) {
		return false
	}
	if slices.ContainsFunc(had, Member.mayHoldObjects) || slices.ContainsFunc(has, Member.mayHoldObjects) {
		return true
	}
	view := d.d.view()
	k, ok := view.Class(class)
	return !ok || k.Decl().Kind() == symbols.Trait || view.inheritsProperty(k, m.name)
}

// inheritsProperty tells whether the class would have a property by the name if it did not declare one.
func (c *Codebase) inheritsProperty(k Class, name string) bool {
	has := func(above string) bool {
		class, ok := c.Class(above)
		if ok {
			_, ok = class.Property(name)
		}
		return ok
	}
	for above := range k.Ancestors() {
		if has(above.Name()) {
			return true
		}
	}
	for trait := range k.Decl().Traits() {
		if has(trait) {
			return true
		}
	}
	return false
}

// answersOthers tells whether something else is answered since the last change than what is
// asked of the files themselves.
func (c *declarations) answersOthers() bool { return len(c.answered) > 1 }

// difference collects what two versions of a file tell apart. Classes are those that are
// others themselves, and members are of those of which only that is another. Links tells that
// files may include others than before, and telling are the classes with a member of what NoteObjects names.
type difference struct {
	d       *declarations
	changed map[ask]struct{}
	classes map[ask]struct{}
	members map[ask][]changedMember
	named   map[uint32]struct{}
	above   map[ask]struct{}
	telling map[ask]struct{}
	links   bool
}

func (d *difference) add(k ask) { d.changed[k] = struct{}{} }

// unlike gives the keys for which two versions do not have the same in the same order.
func unlike[K comparable, T any](was, is []T, key func(T) K, same func(x, y T) bool) []K {
	group := func(of []T) (keys []K, held map[K][]T) {
		held = map[K][]T{}
		for _, v := range of {
			k := key(v)
			if _, known := held[k]; !known {
				keys = append(keys, k)
			}
			held[k] = append(held[k], v)
		}
		return keys, held
	}
	keys, before := group(was)
	added, after := group(is)
	for _, k := range added {
		if _, known := before[k]; !known {
			keys = append(keys, k)
		}
	}
	return slices.DeleteFunc(keys, func(k K) bool { return slices.EqualFunc(before[k], after[k], same) })
}

func collected[T any](f *File, of func(*File) iter.Seq[T]) []T {
	if f == nil {
		return nil
	}
	return slices.Collect(of(f))
}

type flagged interface {
	Name() string
	Flags() symbols.Flags
}

// flags adds the names of which the symbols of the index have other flags, which decide what
// of several declarations runs.
func flags[S flagged](was, is FileVersion, of func(*symbols.Table) iter.Seq[S], add func(name string)) {
	in := func(v FileVersion) []S {
		if v.Table == nil {
			return nil
		}
		return slices.Collect(of(v.Table))
	}
	for _, name := range unlike(in(was), in(is), func(s S) string { return token.ToLowerASCII(s.Name()) }, func(x, y S) bool { return x.Flags() == y.Flags() }) {
		add(name)
	}
}

func (d *difference) isOther(class ask) bool {
	_, other := d.classes[class]
	return other
}

func (d *difference) class(name string) { d.classes[ofClass.about(name)] = struct{}{} }

func (d *difference) classLikes(was, is FileVersion) {
	before, after := collected(was.Scan, (*File).Classes), collected(is.Scan, (*File).Classes)
	key := func(c ClassLike) string { return classKey(c.Name()) }
	for _, name := range unlike(before, after, key, sameClass) {
		d.class(name)
	}
	for _, name := range unlike(before, after, key, sameMembers) {
		members := func(of []ClassLike) (all []Member) {
			for _, c := range of {
				if key(c) == name {
					all = slices.AppendSeq(all, c.members())
				}
			}
			return all
		}
		had, has := members(before), members(after)
		others := unlike(had, has, nameOfMember, sameMember)
		for _, m := range others {
			d.named[hashMember(m.kind, m.name)] = struct{}{}
			if m.kind == symbols.Method {
				d.add(ofDeclaring.about(m.name))
			}
			if d.tellsOfObjects(name, m, had, has) {
				d.telling[ofClass.about(name)] = struct{}{}
			}
		}
		if class := ofClass.about(name); !d.isOther(class) {
			for _, m := range others {
				isMarked := func(version Member) bool { return m.names(version) && version.marked() }
				d.members[class] = append(d.members[class], changedMember{m, slices.ContainsFunc(had, isMarked) || slices.ContainsFunc(has, isMarked)})
			}
		}
	}
}

// sameClass tells whether two versions of a class are the same but for their members.
func sameClass(x, y ClassLike) bool {
	_, stringable := x.declaredMethod(token.TextToString)
	_, too := y.declaredMethod(token.TextToString)
	return stringable == too && x.f.strictTypes == y.f.strictTypes && x.KeepsConstructor() == y.KeepsConstructor() && twins{x.f, y.f}.sameClass(*x.r(), *y.r())
}

func sameMembers(x, y ClassLike) bool {
	return slices.EqualFunc(slices.Collect(x.members()), slices.Collect(y.members()), sameMember)
}

func sameMember(x, y Member) bool { return twins{x.f, y.f}.sameMember(x, y) }

func (d *difference) functions(was, is FileVersion) {
	add := func(name string) { d.add(ofFunction.about(name)) }
	flags(was, is, (*symbols.Table).Functions, add)
	for _, name := range unlike(collected(was.Scan, (*File).Functions), collected(is.Scan, (*File).Functions), func(m Member) string { return token.ToLowerASCII(m.Name()) }, sameMember) {
		add(name)
	}
}

func (d *difference) constants(was, is FileVersion) {
	add := func(name string) {
		d.add(ofConstant.about(name))
		d.add(ofAllConstants.about(token.TextNone))
		d.links = d.links || d.d.index.IncludesBy(name)
	}
	flags(was, is, (*symbols.Table).Constants, add)
	for _, name := range unlike(collected(was.Scan, (*File).Constants), collected(is.Scan, (*File).Constants), Constant.Name, func(x, y Constant) bool {
		t := twins{x.f, y.f}
		return x.Doc() == y.Doc() && t.typ(x.r().value, y.r().value) && t.typ(x.r().docType, y.r().docType)
	}) {
		add(name)
	}
}

// byName adds what is told of members by their names alone.
func (d *difference) byName(was, is *File) {
	names := func(f *File) *memberNames {
		n := &memberNames{moved: map[string]mover{}, byReference: map[string]struct{}{}}
		if f != nil {
			n.add(f)
		}
		return n
	}
	before, after := names(was), names(is)
	for _, name := range unlikeKeys(before.moved, after.moved) {
		d.add(ofMovedCode.about(name))
	}
	referring := map[string]struct{}{}
	for _, name := range unlikeKeys(before.byReference, after.byReference) {
		referring[name] = struct{}{}
	}
	for _, r := range unlike(before.renamed, after.renamed, func(r renaming) renaming { return r }, func(renaming, renaming) bool { return true }) {
		referring[r.alias] = struct{}{}
	}
	if len(referring) > 0 {
		(&memberNames{byReference: referring, renamed: d.d.memberNames().renamed}).rename()
	}
	for name := range referring {
		d.add(ofReferences.about(name))
	}
}

func unlikeKeys[V comparable](x, y map[string]V) []string {
	var keys []string
	for k, v := range x {
		if w, ok := y[k]; !ok || v != w {
			keys = append(keys, k)
		}
	}
	for k := range y {
		if _, ok := x[k]; !ok {
			keys = append(keys, k)
		}
	}
	return keys
}

// kin adds the asks of what is built on the classes on which something came to be built, or
// ceased to be. A class that is declared by the name of an alias takes what is built on that from
// the class that the alias stands for.
func (d *difference) kin(was, is *File) {
	x, y := was.kin(), is.kin()
	var hidden []ask
	if len(d.classes) > 0 {
		held := d.d.lineageOf()
		for _, k := range d.d.standing {
			if !d.isOther(k.below) {
				continue
			}
			for range held.under(k.below) {
				hidden = append(hidden, k.below)
				break
			}
		}
	}
	all := sync.OnceValue(func() []kin { return d.d.lineageOf().all() })
	above := func(as kinship, asked question) {
		classes := map[ask]struct{}{}
		for _, alias := range hidden {
			classes[alias] = struct{}{}
		}
		for _, k := range unlike(x, y, func(k kin) kin { return k }, func(kin, kin) bool { return true }) {
			if k.as&as != 0 {
				classes[k.above] = struct{}{}
			}
		}
		if len(classes) == 0 {
			return
		}
		over(all(), classes, as)
		for class := range classes {
			d.add(asked.of(class))
		}
	}
	above(extending, ofHeirs)
	above(subtyping|using, ofSubtypes)
	above(subtyping|using, ofBelow)
	above(using, ofTraitUsers)
}

// below adds all that is asked of the classes and members, and of the classes built on them. A
// class that adapts a trait may have its members by another name.
func (d *difference) below() {
	if len(d.classes)+len(d.members) == 0 {
		return
	}
	held := d.d.lineageOf()
	for class, members := range d.members {
		var starts []question
		marked := false
		for _, m := range members {
			if m.kind != symbols.Method {
				continue
			}
			marked = marked || m.marked
			for length := range min(len(m.name), startAsked) + 1 {
				starts = append(starts, methodsStarting(m.name[:length]))
			}
		}
		slices.Sort(starts)
		starts = slices.Compact(starts)
		held.descend([]ask{class}, func(k ask, adapts bool) bool {
			if adapts {
				d.classes[k] = struct{}{}
				return false
			}
			d.add(ofMembers.of(k))
			for _, m := range members {
				d.add(k.member(m.kind, m.name))
				d.add(membersOf(m.kind).of(k))
			}
			for _, start := range starts {
				d.add(start.of(k))
			}
			if marked {
				d.add(ofMarkedMethods.of(k))
			}
			return true
		})
	}
	others := make([]ask, 0, len(d.classes))
	for class := range d.classes {
		others = append(others, class)
	}
	held.descend(others, func(k ask, _ bool) bool {
		d.add(k)
		return true
	})
}

// ChangedSupply gives what the changes since it was asked last changed of the classes that are supplied on demand.
func (c *Codebase) ChangedSupply() []Changed {
	if !c.d.supplying {
		return nil
	}
	var changed []Changed
	for _, one := range c.d.index.SuppliedAnew() {
		if one.Was.Table != nil && one.Is.Table != nil {
			return []Changed{{any: true}}
		}
		changed = append(changed, c.Changed(one.Path, suppliedVersion(one.Was), suppliedVersion(one.Is)))
	}
	return changed
}

func suppliedVersion(of project.SuppliedVersion) FileVersion {
	if of.Table == nil {
		return FileVersion{}
	}
	return FileVersion{Table: of.Table, Scan: of.File.(*File)}
}

// builtOn finds what the classes that are others, and those built on them, are built on now or were.
func (d *difference) builtOn(was *File) {
	if len(d.classes) == 0 {
		return
	}
	held := d.d.lineageOf()
	held.descend(slices.Collect(maps.Keys(d.classes)), func(k ask, _ bool) bool {
		d.above[k] = struct{}{}
		return true
	})
	for _, k := range was.kin() {
		if d.isOther(k.below) {
			d.above[k.above] = struct{}{}
		}
	}
	over(held.all(), d.above, subtyping|using)
}

// objects adds what NoteObjects notes of the classes that are others or have a member that tells of it, of those built on
// them, and of all that these are built on or were.
func (d *difference) objects(was, is *File) {
	held := d.d.lineageOf()
	for class := range d.classes {
		if d.addsNothing(class, was, is, held) {
			d.add(ofObjects.of(class))
		} else {
			d.telling[class] = struct{}{}
		}
	}
	if len(d.telling) == 0 {
		return
	}
	held.descend(slices.Collect(maps.Keys(d.telling)), func(k ask, _ bool) bool {
		d.telling[k] = struct{}{}
		return true
	})
	for _, k := range was.kin() {
		if _, other := d.telling[k.below]; other {
			d.telling[k.above] = struct{}{}
		}
	}
	over(held.all(), d.telling, subtyping|using)
	for k := range d.telling {
		d.add(ofObjects.of(k))
	}
}

// addsNothing tells whether the class is one that only one version has, of which the objects hold and do nothing else than
// those of the class that it extends, and that nothing is built on.
func (d *difference) addsNothing(class ask, was, is *File, held lineage) bool {
	named := func(k ClassLike) bool { return ofClass.about(k.Name()) == class }
	all := slices.Concat(slices.DeleteFunc(collected(was, (*File).Classes), not(named)), slices.DeleteFunc(collected(is, (*File).Classes), not(named)))
	if len(all) != 1 || !all[0].onlyExtends() {
		return false
	}
	for range held.under(class) {
		return false
	}
	view, k := d.d.view(), all[0]
	_, there := view.Class(k.Name())
	if there != (k.f == is) || there && !view.OnlyClass(k.Name()) {
		return false
	}
	above, known := view.Class(k.Parent())
	if !known || view.Builtin(above.Decl().File()) || above.Decl().Kind() != symbols.Class {
		return false
	}
	if _, destructed := above.Method(token.TextDestructor); destructed {
		return false
	}
	for m := range k.members() {
		if m.Kind() == symbols.Property || nameOfMember(m).mayTellOfObjects() {
			return false
		}
	}
	return true
}

func not[T any](is func(T) bool) func(T) bool { return func(v T) bool { return !is(v) } }

// onlyExtends tells whether a class extends another, and has nothing that the types of its members could be others by.
func (c ClassLike) onlyExtends() bool {
	r := c.r()
	return r.kind == symbols.Class && r.parent != (text{}) && r.interfaces.count+r.traits.count+r.templates.count+r.inherits.count+r.mixins.count+r.attributes.count == 0
}

// descend visits the classes and what is built on them, as long as visit tells to go on below.
func (l lineage) descend(classes []ask, visit func(class ask, adapts bool) bool) {
	seen := map[ask]struct{}{}
	for _, class := range classes {
		if seen[class] = struct{}{}; !visit(class, false) {
			return
		}
	}
	for i := 0; i < len(classes); i++ {
		for k := range l.under(classes[i]) {
			if _, known := seen[k.below]; known {
				continue
			}
			seen[k.below] = struct{}{}
			if visit(k.below, k.adapts && k.as == using) {
				classes = append(classes, k.below)
			}
		}
	}
}

func (t twins) sameClass(x, y classRecord) bool {
	return t.header(x, y) && t.templates(x.templates, y.templates) && t.attributes(x.attributes, y.attributes) &&
		slices.EqualFunc(cut(t.f.aliases(), x.aliases), cut(t.g.aliases(), y.aliases), func(x, y aliasRecord) bool {
			return x.imported == y.imported && t.text(x.name, y.name) && t.typ(x.typ, y.typ) && t.templates(x.templates, y.templates)
		}) &&
		slices.EqualFunc(cut(t.f.adaptations(), x.adaptations), cut(t.g.adaptations(), y.adaptations), t.adaptation)
}

// header tells whether two classes are built on the same.
func (t twins) header(x, y classRecord) bool {
	alike := t.text(x.parent, y.parent) && t.names(x.interfaces, y.interfaces) && t.names(x.traits, y.traits) && t.types(x.mixins, y.mixins) && t.typ(x.backing, y.backing) &&
		slices.EqualFunc(cut(t.f.inherits(), x.inherits), cut(t.g.inherits(), y.inherits), func(x, y inheritRecord) bool {
			return x.kind == y.kind && t.text(x.name, y.name) && t.types(x.args, y.args)
		})
	for _, r := range [...]*classRecord{&x, &y} {
		r.withoutPlaces()
	}
	return alike && x == y
}

// withoutPlaces leaves of a class what it has itself, and nothing that lies elsewhere.
func (r *classRecord) withoutPlaces() {
	r.name, r.parent, r.backing, r.span, r.nameSpan = text{}, text{}, 0, ast.Span{}, ast.Span{}
	r.interfaces, r.traits, r.inherits, r.mixins, r.attributes, r.members = list{}, list{}, list{}, list{}, list{}, list{}
	r.templates, r.aliases, r.adaptations = list{}, list{}, list{}
}

func (t twins) adaptation(x, y adaptationRecord) bool {
	alike := t.text(x.trait, y.trait) && t.text(x.method, y.method) && t.text(x.alias, y.alias) && t.names(x.insteadOf, y.insteadOf)
	for _, r := range [...]*adaptationRecord{&x, &y} {
		r.trait, r.method, r.alias, r.insteadOf = text{}, text{}, text{}, list{}
	}
	return alike && x == y
}

func (t twins) templates(x, y list) bool {
	return slices.EqualFunc(cut(t.f.templates(), x), cut(t.g.templates(), y), func(x, y templateRecord) bool {
		alike := t.text(x.name, y.name) && t.typ(x.bound, y.bound) && t.typ(x.lower, y.lower) && t.typ(x.def, y.def)
		for _, r := range [...]*templateRecord{&x, &y} {
			r.name, r.bound, r.lower, r.def = text{}, 0, 0, 0
		}
		return alike && x == y
	})
}

func (t twins) attributes(x, y list) bool {
	return slices.EqualFunc(cut(t.f.attributes(), x), cut(t.g.attributes(), y), func(x, y attributeRecord) bool {
		return t.text(x.name, y.name) && t.typ(x.args, y.args)
	})
}

func (t twins) sameMember(x, y Member) bool {
	r, s := *x.r(), *y.r()
	alike := t.text(r.name, s.name) && t.typ(r.native, s.native) && t.typ(r.docType, s.docType) && t.typ(r.value, s.value) && t.attributes(r.attributes, s.attributes) &&
		slices.EqualFunc(cut(t.f.params, r.params), cut(t.g.params, s.params), t.param) && t.wholeSignature(x.signature(), y.signature()) &&
		slices.EqualFunc(x.aliases(), y.aliases(), func(x, y functionAliasRecord) bool { return t.text(x.name, y.name) && t.typ(x.typ, y.typ) })
	for _, r := range [...]*memberRecord{&r, &s} {
		r.withoutPlaces()
		r.bodyFlags = 0
	}
	return alike && r == s
}

// withoutPlaces leaves of a member what it has itself, and nothing that lies elsewhere.
func (r *memberRecord) withoutPlaces() {
	r.name, r.native, r.docType, r.value, r.span, r.nameSpan = text{}, 0, 0, 0, ast.Span{}, ast.Span{}
	r.attributes, r.params, r.signature, r.body = list{}, list{}, 0, 0
}

// aliases gives the names that the member itself gives to types.
func (m Member) aliases() []functionAliasRecord {
	all, owner := m.f.fnAliases(), m.NameSpan().Start
	return slices.DeleteFunc(slices.Clone(all), func(r functionAliasRecord) bool { return r.owner != owner })
}

func (t twins) wholeSignature(x, y signatureRecord) bool {
	alike := t.templates(x.templates, y.templates) && t.types(x.throws, y.throws) && t.typ(x.selfOut, y.selfOut) && t.typ(x.ifThisIs, y.ifThisIs) && t.typ(x.globalReturn, y.globalReturn) &&
		slices.EqualFunc(cut(t.f.asserts(), x.asserts), cut(t.g.asserts(), y.asserts), func(x, y assertRecord) bool {
			alike := t.text(x.target, y.target) && t.text(x.member, y.member) && t.typ(x.typ, y.typ)
			for _, r := range [...]*assertRecord{&x, &y} {
				r.target, r.member, r.typ = text{}, text{}, 0
			}
			return alike && x == y
		})
	for _, r := range [...]*signatureRecord{&x, &y} {
		r.templates, r.throws, r.asserts, r.selfOut, r.ifThisIs, r.globalReturn = list{}, list{}, list{}, 0, 0, 0
	}
	return alike && x == y
}
