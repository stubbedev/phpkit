package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	inferredClassBytes = 1 << 17
	inferredNesting    = 8
	valueSlot          = 0
	firstParamSlot     = 1
)

// memberSlot is something of a private member that has one type for the whole
// class: what a property holds or a method returns, or what a parameter of the
// method is given.
type memberSlot struct {
	member codex.Member
	param  int
}

type slotValue struct {
	typ       types.Type
	overflows overflow
}

type inferredSlot struct {
	memberSlot
	slotValue
	open    bool
	changed uint32
}

// memberSite is a place in the class that writes a property or calls a method. One
// without a member writes any property of an object.
type memberSite struct {
	member codex.Member
	file   *codex.File
	at     ast.Span
}

type classBody struct {
	in        Input
	look      codex.Lookup
	evaluated bool
	skips     bool
	since     uint32
	reads     []int
}

// classReader finds the types of the private members of a class together, as
// what one holds depends on what the others do: it starts from nothing and reads
// the bodies again until none adds to what is known.
type classReader struct {
	a       *Analyzer
	class   codex.Class
	arena   *types.Arena
	slots   []inferredSlot
	bodies  []classBody
	sites   map[memberSite]bool
	reading int
	nested  int
	touches bool
	refers  bool
	changes uint32
	pass    uint32
}

// inferredIn gives the type of a slot of a class to code in the scope of it.
func (a *Analyzer) inferredIn(k codex.Class, slot memberSlot) (slotValue, bool) {
	if r := a.inferred.reader; r != nil && r.class.Name() == k.Name() {
		return r.read(slot)
	}
	if a.twin.analysed() {
		a.refusedTwin = true
	}
	level := uint8(inferredLevels)
	if a.inferred.level > 0 {
		if level = a.inferred.level; a.inferred.reader != nil {
			level--
		}
		if level == 0 {
			a.inferred.cut = true
			return slotValue{}, false
		}
	}
	all := a.inferences()
	key := inferredKey{class: k.Name()}
	found := all.of(key).at(level, func(made *inference) {
		reader := all.borrow(a)
		reader.inferred = inferring{shared: all, level: level, key: key}
		reader.inferClass(k, a.classInputs(k), made)
		all.giveBack(reader)
	})
	a.inferred.used(found, a.inferred.reader == nil)
	held, ok := found.slots[slot]
	return slotValue{typ: a.arena.Import(held.typ), overflows: held.overflows}, ok
}

// readsWhole tells whether it is certain that this code of the class runs and all
// of it can be read.
func (a *Analyzer) readsWhole(k codex.Class) bool {
	if !a.infersUndeclared() || k == (codex.Class{}) || k.Decl().Kind() == symbols.Trait || a.cb.Builtin(k.Decl().File()) || !a.readable(k.Decl().File()) || !a.cb.OnlyClass(k.Name()) {
		return false
	}
	for range k.Decl().Adaptations() {
		return false
	}
	size := k.Decl().Span().End - k.Decl().Span().Start
	for name := range k.Decl().Traits() {
		trait, ok := a.cb.Class(name)
		if !ok || trait.Decl().Kind() != symbols.Trait || a.cb.Builtin(trait.Decl().File()) || !a.readable(trait.Decl().File()) || !a.cb.OnlyClass(trait.Name()) {
			return false
		}
		for range trait.Decl().Traits() {
			return false
		}
		size += trait.Decl().Span().End - trait.Decl().Span().Start
	}
	return size <= inferredClassBytes
}

func (a *Analyzer) classInputs(k codex.Class) []Input {
	inputs := []Input{a.fileInput(k.Decl().File())}
	for name := range k.Decl().Traits() {
		trait, _ := a.cb.Class(name)
		inputs = append(inputs, a.fileInput(trait.Decl().File()))
	}
	return inputs
}

func (a *Analyzer) inferredProperty(look codex.Lookup) types.Type {
	k, ok := a.ownMember(look, codex.Class.Property)
	if !ok {
		return types.Type{}
	}
	held, ok := a.inferredIn(k, memberSlot{look.Member(), valueSlot})
	if !ok {
		return types.Type{}
	}
	a.sources.overflows |= held.overflows
	return held.typ
}

// privateReturn gives what a private method returns, and whether the class
// tells: else the body of the method is read on its own.
func (a *Analyzer) privateReturn(look codex.Lookup) (held slotValue, told bool) {
	k, ok := a.ownMember(look, codex.Class.Method)
	if !ok {
		return slotValue{}, false
	}
	held, _ = a.inferredIn(k, memberSlot{look.Member(), valueSlot})
	return held, true
}

// ownMember gives the class of the code that is read when the member is a
// private one of it.
func (a *Analyzer) ownMember(look codex.Lookup, find func(codex.Class, string) (codex.Lookup, bool)) (codex.Class, bool) {
	if !a.infersUndeclared() || look.Visibility() != symbols.Private || look.Member().Origin() != codex.Declared || !a.fn.inClass {
		return codex.Class{}, false
	}
	if own, ok := find(a.fn.class, look.Name()); !ok || own.Member() != look.Member() {
		return codex.Class{}, false
	}
	return a.fn.class, a.readsWhole(a.fn.class)
}

func (a *Analyzer) bindInferred(k codex.Class, look codex.Lookup, params []parameter, s *scope) {
	if !a.infersUndeclared() || !takesInferred(look) {
		return
	}
	for i := range params {
		if !undeclaredParam(params[i]) {
			continue
		}
		if !a.readsWhole(k) {
			return
		}
		if held, ok := a.inferredIn(k, memberSlot{look.Member(), firstParamSlot + i}); ok {
			s.set(params[i].name, documented(held.typ).overflowing(held.overflows))
			s.bind(params[i].name, boundByParameter)
		}
	}
}

func undeclaredParam(p parameter) bool {
	return p.typ.IsNil() && p.flags&(symbols.ByRef|symbols.Variadic) == 0
}

func takesInferred(look codex.Lookup) bool {
	m := look.Member()
	return look.Visibility() == symbols.Private && m.Origin() == codex.Declared && !strings.HasPrefix(m.Name(), token.TextMagicPrefix)
}

func (a *Analyzer) inferClass(k codex.Class, inputs []Input, made *inference) {
	r := &classReader{a: a, class: k, arena: types.NewArena(), sites: map[memberSite]bool{}}
	r.collect()
	if len(r.slots) > 0 {
		r.scan(inputs)
		a.inferred.reader = r
		r.solve()
		a.inferred.reader = nil
	}
	made.slots = r.held()
	made.depth, made.cut = a.inferred.depth+1, a.inferred.cut
}

func (r *classReader) collect() {
	a := r.a
	for look := range r.class.Members() {
		m := look.Member()
		if look.Visibility() != symbols.Private || m.Origin() != codex.Declared || !ownCode(r.class, look) {
			continue
		}
		switch m.Kind() {
		case symbols.Property:
			if m.Flags()&(symbols.Promoted|symbols.Abstract) == 0 && m.Body()&codex.HookedProperty == 0 && a.memberType(look).IsNil() {
				r.slots = append(r.slots, inferredSlot{memberSlot: memberSlot{m, valueSlot}})
			}
		case symbols.Method:
			if m.Flags()&symbols.Abstract != 0 || !takesInferred(look) {
				continue
			}
			if a.memberType(look).IsNil() {
				r.slots = append(r.slots, inferredSlot{memberSlot: memberSlot{m, valueSlot}})
			}
			for i, p := range a.lookupParams(r.class, look) {
				if undeclaredParam(p) {
					r.slots = append(r.slots, inferredSlot{memberSlot: memberSlot{m, firstParamSlot + i}})
				}
			}
		}
	}
}

func (r *classReader) find(slot memberSlot) int {
	return slices.IndexFunc(r.slots, func(s inferredSlot) bool { return s.memberSlot == slot })
}

func (r *classReader) read(slot memberSlot) (slotValue, bool) {
	at := r.find(slot)
	if at < 0 {
		return slotValue{}, false
	}
	body := &r.bodies[r.reading]
	if !slices.Contains(body.reads, at) {
		body.reads = append(body.reads, at)
	}
	s := &r.slots[at]
	if !s.open && s.typ.IsNil() && s.member.Kind() == symbols.Method && s.param == valueSlot {
		r.follow(s.member)
	}
	switch {
	case s.open:
		return slotValue{}, false
	case s.typ.IsNil():
		return slotValue{typ: r.a.arena.Never()}, true
	}
	return slotValue{typ: r.a.arena.Import(s.typ), overflows: s.overflows}, true
}

// follow reads the body of a method that is called for the first time, for the
// code after the call to know what it returns.
func (r *classReader) follow(m codex.Member) {
	i := slices.IndexFunc(r.bodies, func(b classBody) bool { return b.look.Member() == m })
	if i < 0 || r.bodies[i].evaluated || r.missing(m) >= 0 || r.nested == inferredNesting {
		return
	}
	outer, reading := r.a, r.reading
	r.nested++
	r.a = outer.inferred.shared.borrow(outer)
	r.a.inferred = inferring{shared: outer.inferred.shared, level: outer.inferred.level, key: outer.inferred.key, reader: r}
	r.evaluate(i)
	outer.inferred.depth, outer.inferred.cut = max(outer.inferred.depth, r.a.inferred.depth), outer.inferred.cut || r.a.inferred.cut
	outer.inferred.shared.giveBack(r.a)
	r.nested--
	r.a, r.reading = outer, reading
}

func (r *classReader) change(at int) {
	r.changes++
	r.slots[at].changed = r.changes
}

func (r *classReader) opens(at int) {
	if s := &r.slots[at]; !s.open {
		s.open = true
		r.change(at)
	}
}

func (r *classReader) openMember(m codex.Member, first int) {
	for i := range r.slots {
		if s := &r.slots[i]; s.member == m && s.param >= first {
			r.opens(i)
		}
	}
}

func (r *classReader) openAll(kind symbols.MemberKind) {
	for i := range r.slots {
		if s := &r.slots[i]; s.member.Kind() == kind && (kind == symbols.Property || s.param >= firstParamSlot) {
			r.opens(i)
		}
	}
}

func (r *classReader) openEverything() {
	r.openAll(symbols.Property)
	r.openAll(symbols.Method)
}

func (r *classReader) join(at int, value valued) {
	a, s := r.a, &r.slots[at]
	if s.open || value.typ.Kind() == types.KindNever && !value.typ.IsNil() {
		return
	}
	if isUnknown(value.typ) || r.pass > inferredRounds {
		r.opens(at)
		return
	}
	t, before := value.typ, types.Type{}
	if !s.typ.IsNil() {
		before = a.arena.Import(s.typ)
		t = a.arena.Widen(before, t)
	}
	t = a.arena.Inferred(t)
	if r.pass > preciseRounds && !before.IsNil() {
		t = a.arena.Inferred(a.widened(before, t))
	}
	overflows := s.overflows | value.overflows&overflowsTyped
	switch {
	case isUnknown(t):
		r.opens(at)
	case before.IsNil() || !types.Equal(before, t) || overflows != s.overflows:
		s.slotValue = slotValue{typ: r.arena.Import(t), overflows: overflows}
		r.change(at)
	}
}

func (r *classReader) solve() {
	for r.settle(); r.concede(); r.settle() {
	}
}

func (r *classReader) settle() {
	for changed := true; changed; {
		r.pass++
		before := r.changes
		for i := range r.bodies {
			if r.outdated(i) {
				r.evaluate(i)
			}
		}
		changed = r.changes != before
	}
	r.pass = 0
}

func (r *classReader) outdated(i int) bool {
	b := &r.bodies[i]
	if !b.evaluated {
		return r.missing(b.look.Member()) < 0
	}
	return slices.ContainsFunc(b.reads, func(at int) bool { return r.slots[at].changed > b.since })
}

// missing gives a parameter that no call has given anything yet.
func (r *classReader) missing(m codex.Member) int {
	return slices.IndexFunc(r.slots, func(s inferredSlot) bool {
		return s.member == m && s.param >= firstParamSlot && !s.open && s.typ.IsNil()
	})
}

func (r *classReader) evaluate(i int) {
	b := &r.bodies[i]
	r.reading, b.evaluated, b.skips, b.since = i, true, false, r.changes
	r.a.arena.Reset()
	r.a.begin(b.in)
	returned, ok := r.a.returnedFrom(declared{member: b.look.Member(), look: b.look, class: r.class, name: b.look.Name(), kind: MethodCall, ok: true, exact: true})
	at := r.find(memberSlot{b.look.Member(), valueSlot})
	switch {
	case at < 0:
	case !ok:
		r.opens(at)
	default:
		r.join(at, returned)
	}
}

// concede gives up what the bodies did not tell: parameters no call was found
// for, members written or called where reading them did not get to, and what
// holds nothing yet and may be filled in ways that are not seen.
func (r *classReader) concede() bool {
	before := r.changes
	for i := range r.bodies {
		if at := r.missing(r.bodies[i].look.Member()); !r.bodies[i].evaluated && at >= 0 {
			r.opens(at)
			return true
		}
	}
	for i := range r.bodies {
		if at := r.find(memberSlot{r.bodies[i].look.Member(), valueSlot}); r.bodies[i].skips && at >= 0 {
			r.opens(at)
		}
	}
	for site, seen := range r.sites {
		switch {
		case seen:
		case site.member == (codex.Member{}):
			r.openAll(symbols.Property)
		default:
			r.openMember(site.member, siteSlot(site.member))
		}
	}
	for i := range r.slots {
		if s := &r.slots[i]; (s.member.Kind() == symbols.Property || s.param >= firstParamSlot) && !s.open && !s.typ.IsNil() && r.a.allOf(s.typ, tellsNothing) {
			r.opens(i)
		}
	}
	return r.changes != before
}

func siteSlot(m codex.Member) int {
	if m.Kind() == symbols.Property {
		return valueSlot
	}
	return firstParamSlot
}

func tellsNothing(t types.Type) bool { return isNull(t) || types.IsEmptyShape(t) }

func (r *classReader) held() map[memberSlot]slotValue {
	held := make(map[memberSlot]slotValue, len(r.slots))
	kept := types.NewArena()
	for i := range r.slots {
		s := &r.slots[i]
		switch {
		case s.open:
		case !s.typ.IsNil():
			held[s.memberSlot] = slotValue{typ: kept.Import(s.typ), overflows: s.overflows}
		case s.param == valueSlot && s.member.Kind() == symbols.Method:
			held[s.memberSlot] = slotValue{typ: kept.Never()}
		}
	}
	kept.Freeze()
	return held
}

// ofAnyObject gives a type as code sees it that works on another object of the class:
// what is of the same object there is of any here.
func (a *Analyzer) ofAnyObject(v valued) valued {
	if v.typ.IsNil() {
		return v
	}
	v.typ = a.arena.Map(a.unwrapped(v.typ), func(atom types.Type) (types.Type, bool) {
		switch {
		case isTemplate(atom):
			if bound := atom.Bound(); !bound.IsNil() && !types.HasTemplate(bound) {
				return bound, true
			}
			return a.arena.Mixed(types.MixedAny), true
		case isStaticObject(atom):
			return a.arena.Named(atom.Class(), types.Exact, slices.Collect(atom.Elems())...), true
		}
		return types.Type{}, false
	})
	return v
}

func (a *Analyzer) inferredAssigned(target ast.Expr, value valued, s *scope) {
	r := a.inferred.reader
	if r == nil || unreached(s) || a.observesClosures() {
		return
	}
	root := codex.OffsetsRemoved(target)
	at := r.propertyAt(root)
	if at < 0 {
		return
	}
	if a.mayBelong(root, s) {
		if root.ID() != target.ID() {
			value = valued{}
			if a.pathHeldIn(root, s) {
				value = a.quietly(root, s)
			}
		}
		r.join(at, a.ofAnyObject(value))
	}
	r.saw(r.slots[at].member, target.Span())
}

// skipsReturn tells whether a return is not reached with what is known so far.
func (a *Analyzer) skipsReturn(s *scope) bool {
	r := a.inferred.reader
	if r == nil || a.inClosure() || !unreached(s) {
		return false
	}
	r.bodies[r.reading].skips = true
	return true
}

func (r *classReader) saw(m codex.Member, at ast.Span) {
	if site := (memberSite{m, r.a.file, at}); !r.sites[site] {
		if _, known := r.sites[site]; known {
			r.sites[site] = true
		}
	}
}

// propertyAt finds the property that a fetch may be one of.
func (r *classReader) propertyAt(fetch ast.Expr) int {
	name, ok := fetchedName(fetch, r.a.src.Text)
	if !ok {
		return -1
	}
	return r.propertyNamed(name)
}

func (r *classReader) propertyNamed(name string) int {
	return slices.IndexFunc(r.slots, func(s inferredSlot) bool { return s.member.Kind() == symbols.Property && s.member.Name() == name })
}

func (r *classReader) methodCalled(name string) (codex.Member, bool) {
	at := slices.IndexFunc(r.slots, func(s inferredSlot) bool {
		return s.param >= firstParamSlot && strings.EqualFold(s.member.Name(), name)
	})
	if at < 0 {
		return codex.Member{}, false
	}
	return r.slots[at].member, true
}

func fetchedName(fetch ast.Expr, src string) (string, bool) {
	switch fetch.Kind() {
	case ast.KindPropertyFetch:
		return codex.MemberName(ast.Narrow[ast.PropertyFetch](fetch).Name(), src)
	case ast.KindStaticPropertyFetch:
		if v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](fetch).Name()); ok {
			return ast.VariableName(src, v), true
		}
	}
	return token.TextNone, false
}

func (a *Analyzer) mayBelong(fetch ast.Expr, s *scope) bool {
	p, ok := ast.As[ast.PropertyFetch](fetch)
	if !ok {
		ref, named := codex.ClassOf(ast.Narrow[ast.StaticPropertyFetch](fetch).Class(), a.src)
		return !named || a.inferred.reader.mayBe(ref.Name)
	}
	return isThis(p.Object(), a.src.Text) || a.mayBeOwn(a.quietly(p.Object(), s).typ)
}

// mayBe tells whether an object of the class that is read can be one of the named
// class.
func (r *classReader) mayBe(name string) bool {
	k, ok := r.a.classNamed(name)
	own := r.class.Name()
	return !ok || k.Extends(own) || r.class.Extends(k.Name()) || k.Decl().Kind() == symbols.Interface && !r.a.cb.Final(own)
}

// mayBeOwn tells whether a value can be an object of the class that is read.
func (a *Analyzer) mayBeOwn(object types.Type) bool {
	return isUnknown(object) || a.anyOf(object, func(atom types.Type) bool {
		if atom.Kind() == types.KindNamed {
			return a.inferred.reader.mayBe(atom.Class())
		}
		return !cannotHoldObject(atom)
	})
}

// inferredReceiver looks at a call of a method on another object than the own
// one, which calls the private method when the object is of the same class.
func (a *Analyzer) inferredReceiver(call ast.MethodCall, name string, object types.Type, s *scope) {
	r := a.inferred.reader
	if r == nil || unreached(s) || a.observesClosures() || isThis(call.Object(), a.src.Text) {
		return
	}
	m, ok := r.methodCalled(name)
	switch {
	case !ok:
	case !a.mayBeOwn(object):
		r.saw(m, call.Span())
	case isUnknown(object) || !a.allOf(object, func(atom types.Type) bool {
		return isNull(atom) || atom.Kind() == types.KindNamed && (strings.EqualFold(atom.Class(), r.class.Name()) || !a.mayBeOwn(atom))
	}):
		r.openMember(m, firstParamSlot)
	}
}

func (a *Analyzer) inferredCalled(look codex.Lookup, params []parameter, args []argument, at ast.Span) {
	r := a.inferred.reader
	if r == nil || a.inferred.unreached || a.observesClosures() {
		return
	}
	m := look.Member()
	if first := slices.IndexFunc(r.slots, func(s inferredSlot) bool { return s.member == m && s.param >= firstParamSlot }); first < 0 {
		return
	}
	defer r.saw(m, at)
	if slices.ContainsFunc(args, func(arg argument) bool { return arg.unpack }) {
		r.openMember(m, firstParamSlot)
		return
	}
	mark := len(a.pairs)
	defer func() { a.pairs = a.pairs[:mark] }()
	for _, given := range a.pair(callee{params: params, member: m}, args) {
		i := slices.IndexFunc(params, func(p parameter) bool { return p.name == given.param.name })
		if slot := r.find(memberSlot{m, firstParamSlot + i}); slot >= 0 {
			if given.arg.shared {
				r.opens(slot)
			}
			r.join(slot, a.ofAnyObject(given.arg.valued))
		}
	}
}

func (a *Analyzer) inferredUnset(target ast.Expr, s *scope) {
	if target.Kind() == ast.KindArrayDimFetch {
		a.inferredAssigned(target, valued{}, s)
	}
}

// unreached tells whether what is known so far keeps code from running, which it
// may do once more is known.
func unreached(s *scope) bool { return s.exited || s.dead > 0 || s.nativeDead > 0 }
