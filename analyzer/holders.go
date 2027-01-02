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

// These keys follow the name of a variable as what a method gives does, so that they are
// forgotten as that is. No method can have a name that begins with a digit.
const (
	ownKey   = pathSeparator + "0own" + calledSuffix
	partsKey = pathSeparator + "0parts" + calledSuffix
	freshKey = pathSeparator + "0fresh" + calledSuffix
	newKey   = pathSeparator + "0new" + calledSuffix
)

// Holder is a class whose objects hold the items that a foreach over them goes over.
type Holder struct {
	Class string
	// Empty is the method that tells whether an object holds nothing, and Filled the one that
	// tells the opposite.
	Empty, Filled string
}

// Holding tells what a method of a Holder gives by the items of the object.
type Holding uint8

const (
	// HoldingUntold is of a method that gives anything else than the others, or of which nothing
	// is known for how it is called.
	HoldingUntold Holding = iota
	// HoldsSome gives an array or a new object, whose items may be left out or none.
	HoldsSome
	// HoldsSame gives an array or a new object with the same items.
	HoldsSame
	// HoldsAsMany gives an array or a new object that has items where this one has any.
	HoldsAsMany
	// HoldsParts gives a new object of new ones that each have items, and that has such parts
	// where this one has items.
	HoldsParts
	// HoldsPartsOrNone is HoldsParts for a size that may be one for which it has no parts.
	HoldsPartsOrNone
	// HoldsPartsOfNew is HoldsParts where the items are as a PassingExtension or a
	// GivingExtension of new objects gave them, and HoldsPartsOrNone where they may be others.
	HoldsPartsOfNew
	// HoldsGiven gives an array or a new object of what the callable that is the first argument
	// gives for each item, which it takes first.
	HoldsGiven
)

// ItemCode tells whether a method may run code of the items.
type ItemCode uint8

const (
	// RunsNoItemCode is of a method that calls nothing but the callables it is passed.
	RunsNoItemCode ItemCode = iota
	// RunsItemCode is of one that may run code of the items, as an accessor of one.
	RunsItemCode
	// RunsItemCodeUnlessNew is of one that runs nothing that may change an object, its arguments
	// included, where the items are as a PassingExtension or a GivingExtension of new objects gave
	// them, and that may run code of others.
	RunsItemCodeUnlessNew
)

// HolderExtension tells of the methods of a Holder which items what they give holds. The methods
// it names only read the object, hand it to nobody and give what their docblocks say. All that is
// said is of the methods as the named classes have them: nothing of it is used for an object of
// which a class of the project may have replaced one by another than these.
type HolderExtension interface {
	Targeted
	Holder() Holder
	// RunsItems and Holds are asked with the arguments as PHP makes sure of them.
	RunsItems(c Call) ItemCode
	Holds(c Call) Holding
}

// PassingExtension tells which parameter of a lambda that a method is passed always is a Holder
// that has items, by its place. Nothing else that runs meanwhile refers to it, nor to its items.
// The lambda is named by the parameter that takes it.
type PassingExtension interface {
	Targeted
	PassesItems(c Call, lambda string) (param int, ok bool)
}

// GivingExtension names the methods that give what their docblocks say, though PHP is not told.
type GivingExtension interface {
	Targeted
	// GivesNew tells whether nothing else refers to the object that they give, nor to its items.
	GivesNew() bool
	// GivesItemsOf names the class that all items are of, or those that a query gives which the
	// method gives. It gives an empty text where that is not known.
	GivesItemsOf(c Call) string
}

// ForwardingExtension names the __call and __callStatic of classes that pass a call on, and tells
// where to.
type ForwardingExtension interface {
	Targeted
	// Forwards is asked for a call of a method that the class does not have.
	Forwards(c Call) (Forwarded, bool)
}

// Forwarded is what a call leads to that a magic method passes on.
type Forwarded struct {
	// To is the method that runs in its place, with the same arguments, unless it has no name.
	To Callee
	// Gives is what the call surely gives, or nil where that is what To gives.
	Gives types.Type
}

// forwardedCall is what a ForwardingExtension told of a call.
type forwardedCall struct {
	to    declared
	gives types.Type
}

// heldItems is what is known of the items of a value.
type heldItems struct {
	itemFacts
	// of is the class of new items, where an extension told it.
	of string
}

type itemFacts uint8

const (
	// hasItems tells that there is an item.
	hasItems itemFacts = 1 << iota
	// itemsHaveItems tells that each item is an object that has items itself.
	itemsHaveItems
	// isOwn tells that nothing else refers to the object.
	isOwn
	// partsAreOwn tells the same of its items, as long as nothing has read one.
	partsAreOwn
	// itemsAreNew tells that the items are those that an extension passed or gave with the object,
	// and that nothing has run since that may have changed one.
	itemsAreNew
)

// holderCall is what the last call that an extension vouches for gave: what it surely is, and
// what is known of its items.
type holderCall struct {
	by     ast.NodeID
	native types.Type
	held   heldItems
	// reads tells that neither this call nor those it is chained to run code that may change an
	// object.
	reads bool
}

func (a *Analyzer) followsHolders() bool {
	return a.features&FeatureFollowFilled != 0 && len(a.hooks.holderClasses) > 0
}

// forwardedBy gives where the magic method passes a call on that runs for want of the called one.
// A method that a class only has by a @method tag is none.
func (a *Analyzer) forwardedBy(d declared, native types.Type) *forwardedCall {
	if !a.followsHolders() || !a.hooks.forwarders.hooked(d.kind) || d.class == (codex.Class{}) || d.ok && d.member.Origin() != codex.PseudoMethod {
		return nil
	}
	magic := a.declaredMethod(d.kind, d.class, d.receiver, magicCalls[d.kind], d.at)
	magic.among = d.among
	magic.sure = a.surelyOn(native, magic)
	mark := len(a.hooks.forwarding)
	defer func() { a.hooks.forwarding = a.hooks.forwarding[:mark] }()
	a.hooks.forwarding = a.hooks.forwarders.appendCalled(a.hooks.forwarding, d.kind, d.class, a.hooks.lowered(magic.name))
	for _, e := range a.hooks.forwarding[mark:] {
		if !a.asNamed(e, magic) {
			continue
		}
		c := a.hookCall(Call{Kind: d.kind, Callee: Callee{Class: d.class.Name(), Name: d.name}, Receiver: d.receiver}, nil, d.at)
		told, ok := e.Forwards(c)
		a.dropCall(c)
		if ok {
			return &forwardedCall{to: a.surelyRuns(told.To, d.at), gives: told.Gives}
		}
	}
	return nil
}

func (a *Analyzer) surelyRuns(m Callee, at ast.Span) declared {
	k, ok := a.classNamed(m.Class)
	if !ok || m.Name == token.TextNone {
		return declared{}
	}
	d := a.declaredMethod(MethodCall, k, a.arena.Named(k.Name(), types.Exact), m.Name, at)
	d.sure = d.ok
	return d
}

// asNamed tells whether the method that runs surely is one that an extension names.
func (a *Analyzer) asNamed(e Targeted, d declared) bool {
	if !d.ok || !d.sure || d.kind == FunctionCall {
		return false
	}
	if !a.isNamedBy(e, d.class, d.member) {
		return false
	}
	if d.exact {
		return true
	}
	overrides, all := a.cb.Overrides(d.class.Name(), symbols.Method, d.member.Name())
	return all && !slices.ContainsFunc(overrides, func(look codex.Lookup) bool {
		k, ok := a.classNamed(look.Declaring().Name())
		return !ok || !a.isNamedBy(e, k, look.Member())
	})
}

// isNamedBy tells whether an extension names a method that a class has.
func (a *Analyzer) isNamedBy(e Targeted, class codex.Class, m codex.Member) bool {
	return slices.ContainsFunc(e.Callees(), func(c Callee) bool {
		if c.Name != token.TextNone && !strings.EqualFold(c.Name, m.Name()) || !class.Extends(c.Class) {
			return false
		}
		k, ok := a.classNamed(c.Class)
		if !ok {
			return false
		}
		look, ok := k.Method(m.Name())
		return ok && look.Member() == m
	})
}

func (a *Analyzer) replacedBelow(class, method string) bool {
	overrides, all := a.cb.Overrides(class, symbols.Method, method)
	return !all || len(overrides) > 0
}

// holderNatively gives the Holder that all a value may be is of, if its method surely tells whether
// it holds anything.
func (a *Analyzer) holderNatively(native types.Type) (Holder, bool) {
	if native.IsNil() || native.NumAtoms() != 1 || native.Atom(0).Kind() != types.KindNamed {
		return Holder{}, false
	}
	k, ok := a.classNamed(native.Atom(0).Class())
	if !ok {
		return Holder{}, false
	}
	at := slices.IndexFunc(a.hooks.holderClasses, func(h Holder) bool { return k.Extends(h.Class) })
	if at < 0 {
		return Holder{}, false
	}
	h := a.hooks.holderClasses[at]
	base, ok := a.classNamed(h.Class)
	if !ok {
		return Holder{}, false
	}
	return h, a.asInHolder(k, base, h.Empty)
}

// asInHolder tells whether the objects of a class surely have a method as the Holder has it.
func (a *Analyzer) asInHolder(k, holder codex.Class, method string) bool {
	look, found := k.Method(method)
	own, held := holder.Method(method)
	return found && held && look.Member() == own.Member() && !a.replacedBelow(k.Name(), method)
}

func (h Holder) emptyKey(path string) string {
	return path + pathSeparator + h.Empty + calledSuffix
}

func (h Holder) filledKey(path string) string {
	return path + pathSeparator + h.Filled + calledSuffix
}

// iteratesItems tells whether a foreach over a value surely goes over the items of a Holder, which
// runs no other code.
func (a *Analyzer) iteratesItems(native types.Type) bool {
	if !a.followsHolders() {
		return false
	}
	h, ok := a.holderNatively(native)
	if !ok {
		return false
	}
	k, _ := a.classNamed(native.Atom(0).Class())
	base, _ := a.classNamed(h.Class)
	return a.asInHolder(k, base, methodGetIterator)
}

// onlyReads tells whether a method that a HolderExtension names runs nothing that may change an
// object.
func (a *Analyzer) onlyReads(runs ItemCode, before itemFacts, args []argument) bool {
	switch runs {
	case RunsNoItemCode:
		return !slices.ContainsFunc(args, func(g argument) bool { return a.mayBeRun(g.typ) || a.mayBeRun(g.native) })
	case RunsItemCodeUnlessNew:
		return before&itemsAreNew != 0
	}
	return false
}

// mayBeRun tells whether a value may be a callable that is not pure.
func (a *Analyzer) mayBeRun(t types.Type) bool {
	return t.IsNil() || !a.allOf(t, func(atom types.Type) bool {
		return isScalar(atom) && !isString(atom) || isNull(atom) || pureCallable(atom)
	})
}

// itemsKnown gives what is known of the items of a value that was just evaluated.
func (a *Analyzer) itemsKnown(e ast.Expr, v valued, s *scope) heldItems {
	if !a.followsHolders() || e.IsNil() || v.doubted || v.missable {
		return heldItems{}
	}
	if t, ok := ast.As[ast.Ternary](e); ok && !t.Then().IsNil() {
		return heldItems{itemFacts: a.itemsKnown(t.Then(), v, s).itemFacts & a.itemsKnown(t.Else(), v, s).itemFacts}
	}
	h, ok := a.holderNatively(v.native)
	if !ok {
		return heldItems{}
	}
	if a.handedItems.by == e.ID() && e.Kind() == ast.KindMethodCall {
		return a.handedItems.held
	}
	if e.Kind() != ast.KindVariable {
		return heldItems{}
	}
	return a.itemsOfVariable(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](e)), h, s)
}

func (a *Analyzer) itemsOfVariable(name string, h Holder, s *scope) (held heldItems) {
	tells := func(key string, kind types.Kind) bool {
		v, ok := s.get(key)
		return ok && !v.maybe && !v.doubted && !v.missable && v.typ.Kind() == kind
	}
	if tells(h.emptyKey(name), types.KindFalse) || tells(h.filledKey(name), types.KindTrue) {
		held.itemFacts |= hasItems
	}
	if tells(name+partsKey, types.KindTrue) {
		held.itemFacts |= itemsHaveItems
	}
	if tells(name+ownKey, types.KindTrue) {
		held.itemFacts |= isOwn
	}
	if tells(name+freshKey, types.KindTrue) {
		held.itemFacts |= partsAreOwn
	}
	switch {
	case tells(name+newKey, types.KindTrue):
		held.itemFacts |= itemsAreNew
	case tells(name+newKey, types.KindClassStringLit):
		of, _ := s.get(name + newKey)
		held.itemFacts |= itemsAreNew
		held.of = of.typ.Class()
	}
	return held
}

// keepItems notes what is known of the items of what a variable was just given.
func (a *Analyzer) keepItems(name string, h Holder, held heldItems, s *scope) {
	if s.find(name) < 0 || s.reachedElsewhere(name) {
		return
	}
	note := func(key string, t types.Type) { s.narrowPath(strings.Clone(key), certain(t)) }
	if held.itemFacts&hasItems != 0 {
		note(h.emptyKey(name), a.arena.False())
	}
	if held.itemFacts&itemsHaveItems != 0 {
		note(name+partsKey, a.arena.True())
	}
	if held.itemFacts&isOwn != 0 {
		note(name+ownKey, a.arena.True())
	}
	if held.itemFacts&partsAreOwn != 0 {
		note(name+freshKey, a.arena.True())
	}
	if held.itemFacts&itemsAreNew != 0 {
		if held.of == token.TextNone {
			note(name+newKey, a.arena.True())
			return
		}
		note(name+newKey, a.arena.ClassStringLit(held.of))
	}
}

// itemsHandedOn is what a variable is known to hold once a value is assigned to it. Of a value
// that another variable holds it is not the only name.
func (a *Analyzer) itemsHandedOn(as ast.Assign, v valued, s *scope) heldItems {
	if as.ByRef() || as.Target().Kind() != ast.KindVariable {
		return heldItems{}
	}
	held := a.itemsKnown(as.Value(), v, s)
	if as.Value().Kind() != ast.KindMethodCall {
		held.itemFacts &^= isOwn | partsAreOwn
	}
	return held
}

// itemsAssigned notes what is known of the items of a value once a variable holds it.
func (a *Analyzer) itemsAssigned(target ast.Expr, v valued, held heldItems, s *scope) {
	if held.itemFacts == 0 || target.Kind() != ast.KindVariable {
		return
	}
	if h, ok := a.holderNatively(v.native); ok {
		a.keepItems(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](target)), h, held, s)
	}
}

// itemPassed notes for the walk over the body of a foreach that the item at hand has items.
func (a *Analyzer) itemPassed(f ast.Foreach, e *exit, body *scope) {
	if e.parts&itemsHaveItems == 0 || f.ByRef() || f.Value().Kind() != ast.KindVariable {
		return
	}
	held := hasItems
	switch {
	case e.parts&partsAreOwn == 0:
		h, ok := a.holderNatively(e.iteratedNatively)
		if !ok || f.Subject().Kind() != ast.KindVariable || a.itemsOfVariable(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](f.Subject())), h, body).itemFacts&itemsHaveItems == 0 {
			return
		}
	case f.Subject().Kind() != ast.KindVariable:
		held |= isOwn
	}
	name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](f.Value()))
	class, ok := a.holderNatively(a.plainly(e.value.typ, false))
	if !ok {
		return
	}
	item, _ := body.get(name)
	if item.native.IsNil() || isUnknown(item.native) {
		body.renew(name, normalized(item.typ, a.plainly(e.value.typ, false)))
	}
	a.keepItems(name, class, heldItems{itemFacts: held}, body)
}

// partsPassed gives what is known of the items that a foreach goes over. It hands each to its
// body, so that none is fresh from there on. The ones to come stay so where the body has no way
// to the object that holds them.
func (a *Analyzer) partsPassed(f ast.Foreach, held itemFacts, s *scope) itemFacts {
	parts := held & (itemsHaveItems | partsAreOwn)
	if parts&partsAreOwn == 0 || f.Subject().Kind() != ast.KindVariable {
		return parts
	}
	name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](f.Subject()))
	s.itemsHandedOut(name)
	if held&isOwn == 0 || !a.onlyRead(name) || a.usedIn(f.Body(), name) {
		parts &^= partsAreOwn
	}
	return parts
}

// chainRead is a variable with an object that a chain of calls begins with, and what was known of
// its items before.
type chainRead struct {
	variable string
	holder   Holder
	before   heldItems
}

// chainOver finds the object whose items the subject of a foreach leads to by a chain of calls.
func (a *Analyzer) chainOver(f ast.Foreach, s *scope) chainRead {
	if !a.followsHolders() || f.Subject().Kind() != ast.KindMethodCall {
		return chainRead{}
	}
	from := f.Subject()
	for from.Kind() == ast.KindMethodCall {
		from = ast.Narrow[ast.MethodCall](from).Object()
	}
	if from.Kind() != ast.KindVariable {
		return chainRead{}
	}
	name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](from))
	v, ok := s.get(name)
	if !ok {
		return chainRead{}
	}
	h, ok := a.holderNatively(v.native)
	if !ok {
		return chainRead{}
	}
	return chainRead{variable: name, holder: h, before: a.itemsOfVariable(name, h, s)}
}

// itemsLetGo notes that nothing has the items that a chain of calls led to once the foreach over what
// it gave is over: no call of the chain changed one, what is passed to them has no way to one, and
// neither the body nor any code after it does anything with the item at hand.
func (a *Analyzer) itemsLetGo(f ast.Foreach, c chainRead, s *scope) {
	if c.before.itemFacts&isOwn == 0 || c.before.itemFacts&partsAreOwn == 0 || a.handedItems.by != f.Subject().ID() || !a.handedItems.reads ||
		f.ByRef() || f.Value().Kind() != ast.KindVariable {
		return
	}
	name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](f.Value()))
	found := a.usesOf(name)
	if s.reachedElsewhere(name) || found.untold || len(found.uses) != 1 || a.usesWithin(f.Subject().Span(), c.variable) != 1 {
		return
	}
	a.keepItems(c.variable, c.holder, c.before, s)
}

// itemsHandedOut forgets that nothing else has the items of what a variable holds.
func (s *scope) itemsHandedOut(name string) {
	s.dropPath(name + freshKey)
	s.dropPath(name + newKey)
}

// lambdaPassed notes what is known of the items of a parameter of a lambda. What the docblock of
// the caller says that it is passed is what PHP makes sure of where the parameter has no type.
func (a *Analyzer) lambdaPassed(params ast.Nodes[ast.Param], place int, s *scope) {
	if place >= params.Len() || params.At(place).ByRef() || params.At(place).Variadic() {
		return
	}
	name := ast.VariableName(a.src.Text, params.At(place).Var())
	held, ok := s.get(name)
	if !ok {
		return
	}
	if passed := a.plainly(held.typ, false); held.native.IsNil() || isUnknown(held.native) || a.check.Contains(held.native, passed) {
		held.native = passed
		s.renew(name, held.valued)
	}
	if h, ok := a.holderNatively(held.native); ok {
		a.keepItems(name, h, heldItems{itemFacts: hasItems | isOwn | partsAreOwn | itemsAreNew}, s)
	}
}

// plainly gives of a type what is left without what docblocks say of the items.
func (a *Analyzer) plainly(t types.Type, filled bool) types.Type {
	if t.IsNil() {
		return t
	}
	size := types.MaybeEmpty
	if filled {
		size = types.NonEmptySize
	}
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		switch {
		case atom.Kind() == types.KindNamed:
			return a.arena.Named(atom.Class(), types.Exact), true
		case isArray(atom):
			return a.arena.MixedArray(size), true
		}
		return atom, true
	})
}

// holdingOf gives what a HolderExtension tells of a call on an object of which all items are of a
// class, if an extension told that.
func (a *Analyzer) holdingOf(d declared, args []argument, of string) (holding Holding, runs ItemCode, ok bool) {
	e, ok := a.holderExtension(d)
	if !ok {
		return HoldingUntold, RunsItemCode, false
	}
	sure := make([]argument, len(args))
	for i, arg := range args {
		arg.typ = a.orMixed(arg.native)
		sure[i] = arg
	}
	c := a.hookCall(Call{Kind: d.kind, Callee: d.callee(), Receiver: d.receiver, Items: of}, sure, d.at)
	defer a.dropCall(c)
	return e.Holds(c), e.RunsItems(c), true
}

// holderExtension gives the one that names the method that surely runs.
func (a *Analyzer) holderExtension(d declared) (HolderExtension, bool) {
	if !a.followsHolders() || !a.hooks.holders.hooked(d.kind) || d.class == (codex.Class{}) {
		return nil, false
	}
	mark := len(a.hooks.held)
	defer func() { a.hooks.held = a.hooks.held[:mark] }()
	a.hooks.held = a.hooks.holders.appendCalled(a.hooks.held, d.kind, d.class, a.hooks.lowered(d.name))
	for _, e := range a.hooks.held[mark:] {
		if a.asNamed(e, d) {
			return e, true
		}
	}
	return nil, false
}

// vouchedFor is what an extension vouches for that gives what the docblock of a method says. The
// object is one that an extension told to lead to items of a class, if any.
func (a *Analyzer) vouchedFor(d declared, args []argument, of string) calledHolder {
	if d.forwarded != nil {
		if gives := d.forwarded.gives; !gives.IsNil() {
			return calledHolder{known: true, typed: true, native: gives}
		}
		d = d.forwarded.to
	}
	if !a.followsHolders() || !a.hooks.givers.hooked(d.kind) || d.class == (codex.Class{}) {
		return calledHolder{}
	}
	mark := len(a.hooks.giving)
	defer func() { a.hooks.giving = a.hooks.giving[:mark] }()
	a.hooks.giving = a.hooks.givers.appendCalled(a.hooks.giving, d.kind, d.class, a.hooks.lowered(d.name))
	for _, e := range a.hooks.giving[mark:] {
		if !a.asNamed(e, d) {
			continue
		}
		c := a.hookCall(Call{Kind: d.kind, Callee: d.callee(), Receiver: d.receiver, Items: of}, args, d.at)
		given := calledHolder{known: true, typed: true, gives: heldItems{of: e.GivesItemsOf(c)}}
		a.dropCall(c)
		if e.GivesNew() {
			given.gives.itemFacts = isOwn | partsAreOwn | itemsAreNew
		}
		return given
	}
	return calledHolder{}
}

// passedItems gives the parameter of a lambda, counted from one, that always has items, or 0.
func (a *Analyzer) passedItems(d declared, i int, args []argument) int {
	if d.forwarded != nil {
		d = d.forwarded.to
	}
	if !a.followsHolders() || !d.ok {
		return 0
	}
	takes, ok := memberParam(d.member, i, args[i].name)
	if !ok {
		return 0
	}
	param, ok := extendedClosure(a, &a.hooks.passers, &a.hooks.passing, d, args[:i], func(e PassingExtension, c Call) (int, bool) {
		if !a.asNamed(e, d) {
			return 0, false
		}
		return e.PassesItems(c, takes.Name())
	})
	if !ok {
		return 0
	}
	return param + 1
}

// receivedOn is the object of a method call, and what is known of its items if a call gave it.
type receivedOn struct {
	valued
	held heldItems
}

func (a *Analyzer) receivedOn(object ast.Expr, t types.Type, s *scope) receivedOn {
	if !a.followsHolders() {
		return receivedOn{typ: t}
	}
	v := a.after(object, t)
	v.typ = t
	on := receivedOn{valued: v}
	if object.Kind() == ast.KindMethodCall {
		on.held = a.itemsKnown(object, v, s)
	}
	return on
}

// passedFilled is the parameter of a lambda, counted from one, that always has items.
type passedFilled struct {
	to    ast.NodeID
	param int
}

func (a *Analyzer) takePassed(lambda ast.Expr) (param int) {
	passes := a.passes
	a.passes = passedFilled{}
	if passes.to != lambda.ID() {
		return 0
	}
	return passes.param
}

// calledHolder is what is known as a method of a Holder is called: of the object, with the
// variable that has it if any, and of what the method gives.
type calledHolder struct {
	variable string
	holder   Holder
	before   heldItems
	gives    heldItems
	known    bool
	// reads tells that the method runs no code that may change an object, and chained the same of
	// the calls that gave the object.
	reads, chained bool
	// apart tells that nothing the method gives leads to an item.
	apart bool
	// typed tells that the call surely gives the classes and the arrays that the docblock says.
	typed bool
	// native is what the call surely gives where an extension tells that itself.
	native types.Type
}

// callsHolder asks what a method gives, with its arguments evaluated and before it runs.
func (a *Analyzer) callsHolder(m ast.MethodCall, on receivedOn, d declared, args []argument, s *scope) calledHolder {
	var c calledHolder
	h, ok := a.holderNatively(on.native)
	switch {
	case !ok || m.Nullsafe():
	case m.Object().Kind() == ast.KindVariable:
		c.variable = ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](m.Object()))
		c.before, c.chained = a.itemsOfVariable(c.variable, h, s), true
	case a.handedItems.by == m.Object().ID():
		c.chained = a.handedItems.reads
		if on.held.itemFacts&isOwn != 0 {
			c.before = on.held
		}
	}
	holding, runs, known := a.holdingOf(d, args, c.before.of)
	switch {
	case known:
		c.reads = a.onlyReads(runs, c.before.itemFacts, args)
	case m.Nullsafe():
		return calledHolder{}
	default:
		var of string
		if a.handedItems.by == m.Object().ID() {
			of = a.handedItems.held.of
		}
		return a.vouchedFor(d, args, of)
	}
	if !ok || m.Nullsafe() {
		return calledHolder{reads: c.reads}
	}
	c.holder, c.known = h, true
	var of string
	if holding == HoldsGiven {
		holding, of, c.apart = a.heldOfGiven(args)
	}
	c.typed = holding != HoldingUntold
	c.gives = c.givenAs(holding)
	if of != token.TextNone && c.gives.itemFacts&itemsAreNew != 0 {
		c.gives.of = of
	}
	return c
}

// givenAs is what is known of the items of what a method gives.
func (c calledHolder) givenAs(holding Holding) (gives heldItems) {
	before := c.before.itemFacts
	switch holding {
	case HoldingUntold:
		return heldItems{}
	case HoldsSame:
		gives.itemFacts = before & (hasItems | itemsHaveItems)
		if c.reads {
			gives.itemFacts |= before & itemsAreNew
			gives.of = c.before.of
		}
	case HoldsAsMany:
		gives.itemFacts = before & hasItems
	case HoldsParts:
		gives.itemFacts = before&hasItems | itemsHaveItems | partsAreOwn
	case HoldsPartsOrNone:
		gives.itemFacts = itemsHaveItems | partsAreOwn
	case HoldsPartsOfNew:
		gives.itemFacts = itemsHaveItems | partsAreOwn
		if before&itemsAreNew != 0 {
			gives.itemFacts |= before & hasItems
		}
	}
	gives.itemFacts |= isOwn
	return gives
}

// heldOfGiven tells what a HoldsGiven method holds by the callable that it is passed, the class of
// which PHP makes sure for each item that is given on, and whether none is, nor an array or an
// object that may lead to one.
func (a *Analyzer) heldOfGiven(args []argument) (holding Holding, of string, apart bool) {
	if len(args) != 1 || args[0].unpack || args[0].native.Kind() != types.KindCallable {
		return HoldsAsMany, token.TextNone, false
	}
	given := args[0].native.Return()
	if !givesItsFirst(args[0].value, a.src.Text) || !a.allOf(given, func(atom types.Type) bool { return atom.Kind() == types.KindNamed || atom.Kind() == types.KindMixed }) {
		return HoldsAsMany, token.TextNone, a.allOf(given, isPlainValue)
	}
	if given.Kind() == types.KindNamed {
		of = given.Class()
	}
	return HoldsSame, of, false
}

// givesItsFirst tells whether a lambda does nothing but give the first argument that it is passed.
func givesItsFirst(lambda ast.Expr, src string) bool {
	var params ast.Nodes[ast.Param]
	var given ast.Expr
	if arrow, ok := ast.As[ast.ArrowFunction](lambda); ok {
		params, given = arrow.Params(), arrow.Body()
	} else if closure, ok := ast.As[ast.Closure](lambda); ok {
		params = closure.Params()
		given, _ = onlyReturned(closure)
	}
	if given.IsNil() || params.Len() == 0 || params.At(0).ByRef() || params.At(0).Variadic() {
		return false
	}
	v, ok := ast.As[ast.Variable](given)
	return ok && ast.VariableName(src, v) == ast.VariableName(src, params.At(0).Var())
}

// calledOnHolder notes what the call gave, and what is still known of the object: a method that
// only reads leaves it as it was where nothing else refers to it.
func (a *Analyzer) calledOnHolder(call ast.Expr, c calledHolder, t types.Type, s *scope) types.Type {
	if !c.known {
		return t
	}
	if c.gives.itemFacts&hasItems != 0 {
		t = a.filledArrays(t)
	}
	if c.typed {
		native := c.native
		if native.IsNil() {
			native = a.plainly(t, c.gives.itemFacts&hasItems != 0)
		}
		a.handedItems = holderCall{by: call.ID(), native: native, held: c.gives, reads: c.reads && c.chained}
	}
	if c.variable == token.TextNone {
		return t
	}
	if !c.reads || !c.apart && !a.allOf(t, isScalar) {
		s.itemsHandedOut(c.variable)
	}
	if c.before.itemFacts&isOwn != 0 && a.onlyRead(c.variable) {
		a.keepItems(c.variable, c.holder, heldItems{itemFacts: c.before.itemFacts &^ (itemsHaveItems | partsAreOwn | itemsAreNew)}, s)
	}
	return t
}

// staysHeld tells whether a path is of what is known of an object to which only a variable of the
// body refers that does nothing but read it.
func (a *Analyzer) staysHeld(root, rest string, s *scope) bool {
	if !a.followsHolders() {
		return false
	}
	held, ok := s.get(root)
	if !ok {
		return false
	}
	h, ok := a.holderNatively(held.native)
	if !ok || root+rest != h.emptyKey(root) && root+rest != h.filledKey(root) && rest != ownKey && rest != freshKey && rest != partsKey && rest != newKey {
		return false
	}
	known := a.itemsOfVariable(root, h, s).itemFacts
	return known&isOwn != 0 && (rest != partsKey && rest != newKey || known&partsAreOwn != 0) && a.onlyRead(root)
}

type readVariable struct {
	body ast.NodeID
	name string
}

// holderUse is a place where a body names a variable, and the outermost loop around it if any.
type holderUse struct {
	at, loop ast.Span
	// lends tells that the use may give the object of the variable to other code.
	lends bool
}

func (u holderUse) repeatsWith(at ast.Span) bool {
	return u.loop.Start <= at.Start && at.End <= u.loop.End
}

// holderUses are the uses of a variable in a body, or untold where it may be used unnamed.
type holderUses struct {
	uses   []holderUse
	untold bool
}

// onlyRead tells whether the body at hand has used a variable, once the statement at hand is over,
// for nothing but to call methods on it that a HolderExtension names, to go over it and to give it
// another value. The body of an arrow function has no statement, so there every use counts.
func (a *Analyzer) onlyRead(name string) bool {
	found, at := a.usesOf(name), a.flow.stmt
	return !found.untold && !slices.ContainsFunc(found.uses, func(u holderUse) bool {
		return u.lends && (at == ast.Span{} || u.at.Start < at.End || u.repeatsWith(at))
	})
}

func (a *Analyzer) usedIn(st ast.Stmt, name string) bool { return a.usesWithin(st.Span(), name) > 0 }

func (a *Analyzer) usesWithin(at ast.Span, name string) (uses int) {
	for _, u := range a.usesOf(name).uses {
		if at.Start <= u.at.Start && u.at.End <= at.End {
			uses++
		}
	}
	return uses
}

func (a *Analyzer) usesOf(name string) holderUses {
	if a.fn.body.IsNil() {
		return holderUses{untold: true}
	}
	at := readVariable{a.fn.body.ID(), name}
	found, known := a.holderUses[at]
	if !known {
		found = a.findUses(a.fn.body.Node(), name)
		if a.holderUses == nil {
			a.holderUses = map[readVariable]holderUses{}
		}
		a.holderUses[at] = found
	}
	return found
}

func (a *Analyzer) findUses(body ast.Node, name string) (found holderUses) {
	var loop ast.Span
	var reads []ast.NodeID
	is := func(e ast.Expr) bool {
		v, ok := ast.As[ast.Variable](e)
		return ok && ast.VariableName(a.src.Text, v) == name
	}
	ast.Walk(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindFor, ast.KindForeach, ast.KindWhile, ast.KindDoWhile:
			if n.Span().Start >= loop.End {
				loop = n.Span()
			}
		}
		switch n.Kind() {
		case ast.KindVariable:
			if v := ast.Narrow[ast.Variable](n); ast.VariableName(a.src.Text, v) == name {
				use := holderUse{at: n.Span(), lends: !slices.Contains(reads, n.ID())}
				if n.Span().Start < loop.End {
					use.loop = loop
				}
				found.uses = append(found.uses, use)
			}
		case ast.KindVariableVariable, ast.KindInclude, ast.KindEval, ast.KindGoto:
			found.untold = true
		case ast.KindCall:
			c := ast.Narrow[ast.Call](n)
			found.untold = found.untold || slices.ContainsFunc(scopeBoundFunctions[:], func(function string) bool { return a.callsNamed(c, function) })
		case ast.KindMethodCall:
			m := ast.Narrow[ast.MethodCall](n)
			if method, ok := codex.MemberName(m.Name(), a.src.Text); ok && is(m.Object()) && !m.Args().RestPlaceholder() && a.hooks.holders.methods[token.ToLowerASCII(method)] != nil {
				reads = append(reads, m.Object().ID())
			}
		case ast.KindForeach:
			f := ast.Narrow[ast.Foreach](n)
			if !f.ByRef() {
				reads = append(reads, f.Subject().ID(), f.Value().ID())
			}
		case ast.KindAssign:
			if as := ast.Narrow[ast.Assign](n); as.Op() == token.Equals && !as.ByRef() {
				reads = append(reads, as.Target().ID())
			}
		}
		return !found.untold
	})
	return found
}

// forgetCaptured forgets in a lambda what is known of the items of what it captures: it may run
// once they are gone.
func (a *Analyzer) forgetCaptured(s *scope) {
	if !a.followsHolders() {
		return
	}
	var held []string
	for _, v := range s.vars.all() {
		if v.path && strings.HasSuffix(v.name, calledSuffix) {
			held = append(held, v.name)
		}
	}
	for _, name := range held {
		s.dropPath(name)
	}
}

// surelyOn tells whether PHP makes sure that the object a method is called on is of the class
// whose method was found.
func (a *Analyzer) surelyOn(native types.Type, d declared) bool {
	if !a.followsHolders() || !d.ok || d.among || native.IsNil() || native.NumAtoms() != 1 || native.Atom(0).Kind() != types.KindNamed {
		return false
	}
	return a.cb.Extends(native.Atom(0).Class(), d.class.Name())
}
