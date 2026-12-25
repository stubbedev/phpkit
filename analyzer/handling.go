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
	givenKey = "\\given\\"

	msgSpentLeft    = "%s is left holding %s, and whatever reads it next cannot use that"
	msgSpentHanded  = "%s hands on %s"
	msgSpentAgain   = "%s holds %s when the closure runs again"
	msgSpentInstead = "%s leaves its parameter $%s holding %s, which %s does not do"

	usedGenerator = "a generator that may have been iterated"
	shutResource  = "a resource that may be closed"
)

// handling is what code does with a generator or a resource that it is given. It
// is unsure if the type does not say that the value is one.
type handling uint16

const (
	rewinds handling = 1 << iota
	delegates
	advances
	finishes
	operates
	closes
	unsure
	keeps
	keepsUntyped
)

const (
	traverses        = rewinds | advances | finishes
	handlesGenerator = traverses | delegates
	handlesResource  = operates | closes
	handlesAnyhow    = handlesGenerator | handlesResource
	spends           = advances | finishes | closes
)

// of gives what is done with a value for which only so much can be done.
func (h handling) of(can handling) handling {
	if h &= can; h != 0 {
		h |= can & unsure
	}
	return h
}

func (h handling) spent() string {
	if h&closes != 0 {
		return shutResource
	}
	return usedGenerator
}

type givenValue struct {
	name string
	does handling
}

// givenValues tells what a body does with the values it was given.
type givenValues struct{ all []givenValue }

func (g *givenValues) note(name string, does handling) {
	if i := slices.IndexFunc(g.all, func(v givenValue) bool { return v.name == name }); i >= 0 {
		g.all[i].does |= does
		return
	}
	g.all = append(g.all, givenValue{name: name, does: does})
}

func (g *givenValues) handled(name string) handling {
	i := slices.IndexFunc(g.all, func(v givenValue) bool { return v.name == name })
	if i < 0 {
		return 0
	}
	return g.all[i].does
}

func (s *scope) give(name string) { s.giveAs(name, name) }

func (s *scope) giveAs(key, name string) {
	s.put(variable{name: s.arena.Text(givenKey, token.TextVariablePrefix, key), valued: certain(s.arena.StringLit(name)), path: true})
}

func (s *scope) givenAs(key string) (string, bool) {
	i := s.findLabelled(givenKey, rootOf(key))
	if i < 0 {
		return token.TextNone, false
	}
	return s.vars[i].typ.Literal(), true
}

func (a *Analyzer) followsValues() bool { return a.enabled.has(SpentValue) }

// handleValue follows what is done with the value that a key names, for every
// variable that holds the same value.
func (a *Analyzer) handleValue(key string, does handling, s *scope) {
	if a.peeking() || does&handlesAnyhow == 0 {
		return
	}
	var sharingBuf [aliasBuffer]string
	for _, alias := range s.appendSharing(sharingBuf[:0], key) {
		if name, given := s.givenAs(alias); given && a.fn.given != nil {
			a.fn.given.note(name, does&^s.met(alias)&^unsure)
		}
		if does&unsure != 0 {
			continue
		}
		for _, state := range valueStates {
			if does&state.entered != 0 {
				s.enterState(state.key, alias)
			}
		}
	}
}

// met gives what the value was not given for any more, since the function did
// something to it before.
func (s *scope) met(key string) handling {
	met := handling(0)
	for _, state := range valueStates {
		if s.reached(state.key, key) {
			met |= state.breaks
		}
	}
	return met
}

// handleable tells what can be done with a value of the type: with itself, or
// with what is held so many arrays deep in it.
func (a *Analyzer) handleable(t types.Type) (does handling, depth int) {
	if t.IsNil() {
		return handlesAnyhow | unsure, 0
	}
	guessed := handling(0)
	for atom := range t.Atoms() {
		switch {
		case isUnknown(atom), atom.Kind() == types.KindObject:
			guessed = handlesAnyhow | unsure
		case isTemplate(atom):
			bound, _ := a.handleable(atom.Bound())
			if bound&unsure != 0 {
				guessed = bound
			} else {
				does |= bound
			}
		case a.mayGenerate(atom):
			does |= handlesGenerator
		case isResource(atom):
			does |= handlesResource
		case isArray(atom):
			_, value := a.keyValue(atom)
			if held, nested := a.handleable(value); held != 0 && held&unsure == 0 {
				does, depth = does|held, max(depth, nested+1)
			}
		}
	}
	if does == 0 {
		return guessed, 0
	}
	return does, depth
}

func (a *Analyzer) mayGenerate(atom types.Type) bool {
	switch atom.Kind() {
	case types.KindIterable:
		return true
	case types.KindNamed:
		return strings.EqualFold(atom.Class(), token.TextGenerator) || a.cb.Extends(token.TextGenerator, atom.Class())
	}
	return false
}

// valuesHanded follows the generators and resources among the arguments of a call.
func (a *Analyzer) valuesHanded(d declared, args []argument, s *scope) {
	if !a.followsValues() {
		return
	}
	for i, arg := range args {
		if arg.unpack {
			a.traversedWhole(arg.value, arg.typ, s)
			continue
		}
		can, depth := a.handleable(arg.typ)
		if can == 0 {
			continue
		}
		var keyBuf [aliasBuffer]string
		for _, key := range a.appendHolders(keyBuf[:0], arg.value, depth, s) {
			does := a.handling(d, args, i).of(can)
			if a.refusesClosed(d, args, i) {
				does &^= operates
			}
			a.valueHanded(key, does, arg.span, d, s)
		}
	}
	a.itemsMoved(d, args, s)
}

func (a *Analyzer) valueHanded(key string, does handling, at ast.Span, d declared, s *scope) {
	met := s.met(key) & does
	if met&rewinds != 0 {
		a.noteThrow(a.arena.Named(token.TextException, types.Exact), thrownTagged, at)
	}
	if met&delegates != 0 && does&rewinds == 0 {
		a.provenCaught(a.arena.Named(token.TextError, types.Exact), at)
	}
	if met&operates != 0 {
		a.unprovenCall(subject{name: d.subject()}, d.at)
	}
	a.handleValue(key, does, s)
}

// appendHolders adds what holds the value, or what is so many arrays deep in it.
func (a *Analyzer) appendHolders(keys []string, value ast.Expr, depth int, s *scope) []string {
	switch value.Kind() {
	case ast.KindArray:
		if depth == 0 {
			return keys
		}
		for _, item := range ast.Narrow[ast.Array](value).Items().All() {
			switch {
			case item.IsNil():
			case item.Unpack():
				keys = a.appendHolders(keys, item.Value(), depth, s)
			default:
				keys = a.appendHolders(keys, item.Value(), a.depthOf(item.Value(), depth-1, s), s)
			}
		}
		return keys
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](value)
		then := t.Then()
		if then.IsNil() {
			then = t.Cond()
		}
		return a.appendHolders(a.appendHolders(keys, then, depth, s), t.Else(), depth, s)
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](value)
		if b.Op() == token.Coalesce || b.Op() == token.Plus && depth > 0 {
			return a.appendHolders(a.appendHolders(keys, b.Left(), depth, s), b.Right(), depth, s)
		}
	case ast.KindCall:
		return a.appendPassedOn(keys, ast.Narrow[ast.Call](value), depth, s)
	}
	if key, ok := a.valueHolder(value); ok {
		keys = append(keys, itemsAt(key, depth))
	}
	return keys
}

func (a *Analyzer) depthOf(item ast.Expr, depth int, s *scope) int {
	if v, ok := ast.As[ast.Variable](item); ok {
		if held, ok := s.get(ast.VariableName(a.src.Text, v)); ok {
			_, depth = a.handleable(held.typ)
		}
	}
	return depth
}

func itemsAt(key string, depth int) string { return key + strings.Repeat(itemSuffix, depth) }

func (d declared) subject() string {
	switch {
	case !d.ok:
		return d.name
	case d.kind == FunctionCall:
		return d.member.Name()
	}
	return subject{class: d.class.Name(), name: d.look.Name()}.String()
}

// valueHolder names what holds a value. A call may give another one each time.
func (a *Analyzer) valueHolder(e ast.Expr) (string, bool) {
	key, ok := a.stateKey(e)
	if ok && !strings.Contains(key, token.TextLeftParen) {
		return key, true
	}
	if d, item := ast.As[ast.ArrayDimFetch](e); item {
		if array, ok := a.valueHolder(d.Array()); ok {
			if d.Dim().IsNil() {
				return array + itemSuffix, true
			}
			return a.arena.Text(array, dimOpen, someItem, dimClose), true
		}
	}
	return token.TextNone, false
}

// handling tells what a call may do with one of its arguments.
func (a *Analyzer) handling(d declared, args []argument, i int) handling {
	if !d.ok {
		callee, ok := a.knownCallee(d.callable)
		if !ok {
			return handlesAnyhow
		}
		d = callee.declared()
	}
	p, ok := memberParam(d.member, i, args[i].name)
	if a.cb.Builtin(d.member.File()) {
		return a.builtinHandling(d, args, i, p)
	}
	if !ok {
		return handlesAnyhow
	}
	given := a.givenHandling(d)
	if given == nil {
		return handlesAnyhow
	}
	return given.handled(p.Name())
}

func (a *Analyzer) builtinHandling(d declared, args []argument, i int, p codex.Param) handling {
	typ := a.arena.Import(p.Type())
	switch {
	case d.kind == FunctionCall && i == firstArg && traversingFunctions[d.member.Name()]:
		return traverses
	case d.kind == FunctionCall && i == closedArg && closesResource[d.member.Name()]:
		return handlesResource
	case a.anyOf(typ, closedResource):
		return 0
	case a.anyOf(typ, isResource):
		return operates
	case d.kind != FunctionCall && a.anyOf(typ, a.mayGenerate):
		return handlesGenerator
	case !a.anyOf(typ, isCallable) && a.givenCallback(d, args):
		return handlesAnyhow
	}
	return 0
}

func (a *Analyzer) givenCallback(d declared, args []argument) bool {
	for i, arg := range args {
		p, ok := memberParam(d.member, i, arg.name)
		if ok && a.anyOf(a.arena.Import(p.Type()), isCallable) && !a.allOf(arg.typ, isNull) {
			return true
		}
	}
	return false
}

// givenHandling follows the body of a function to see what it does with its
// parameters. It gives nil for one whose body cannot be read.
func (a *Analyzer) givenHandling(d declared) *givenValues {
	key := followedKey{member: d.member}
	if d.kind != FunctionCall {
		key.class = d.class.Name()
	}
	if given, ok := a.given[key]; ok {
		return given
	}
	a.given[key] = &givenValues{}
	given := a.followGiven(d)
	a.given[key] = given
	return given
}

func (a *Analyzer) followGiven(d declared) *givenValues {
	if d.member.Flags()&symbols.Abstract != 0 || !a.readable(d.member.File()) {
		return nil
	}
	defer a.enterFile(d.member.File())()
	defer a.leaveFollowed(a.enterFollowed())
	f, body, s, ok := a.followedEntry(d)
	if !ok {
		return nil
	}
	defer a.release(s)
	defer a.performAgain()()
	f.given = &givenValues{}
	for p := range d.member.Params() {
		s.give(p.Name())
		if p.Flags()&symbols.ByRef != 0 {
			s.bindParameter(p.Name())
		}
		if p.Flags()&symbols.Promoted != 0 {
			f.given.note(p.Name(), a.propertyHandling(f.class, p.Name()))
		}
	}
	a.body(f, body, s)
	return f.given
}

// overrideHandling reports a parameter that a method spends and the method it
// overrides does not, since a call of that one is judged by its own body.
func (a *Analyzer) overrideHandling(o *overriding) {
	if !a.followsValues() || a.quiet > 0 || constructor(o.look.Member()) || o.look.Declaring().Name() != o.k.Name() || o.prototype.look.Member().Flags()&symbols.Abstract != 0 || o.prototype.look.Visibility() == symbols.Private {
		return
	}
	m, inherited := o.look.Member(), o.prototype.look.Member()
	if a.cb.Builtin(inherited.File()) || !anyParam(m, func(p codex.Param) bool {
		does, _ := a.handleable(a.arena.Import(p.Type()))
		return does != 0
	}) {
		return
	}
	own := a.givenHandling(declared{member: m, look: o.look, class: o.k, kind: MethodCall, ok: true})
	theirs := a.givenHandling(declared{member: inherited, look: o.prototype.look, class: o.owner, kind: MethodCall, ok: true})
	if own == nil || theirs == nil {
		return
	}
	for i := range min(m.NumParams(), inherited.NumParams()) {
		p := m.Param(i)
		can, _ := a.handleable(a.arena.Import(p.Type()))
		if more := own.handled(p.Name()) & can &^ theirs.handled(inherited.Param(i).Name()); more&spends != 0 {
			a.breach(SpentValue, o.head, msgSpentInstead, subject{class: o.k.Name(), name: o.look.Name()}, p.Name(), more.spent(), subject{class: o.owner.Name(), name: o.prototype.look.Name()})
		}
	}
}

// spentHanded reports a value that the function gives away although it, or the
// code it called, has used it up.
func (a *Analyzer) spentHanded(e ast.Expr, held types.Type, s *scope) {
	if !a.followsValues() {
		return
	}
	can, depth := a.handleable(held)
	if can == 0 {
		return
	}
	var keyBuf [aliasBuffer]string
	holders := a.appendHolders(keyBuf[:0], e, depth, s)
	for _, key := range holders {
		if spent := s.spent(key) & can; spent != 0 {
			a.breach(SpentValue, e.Span(), msgSpentHanded, a.fn.subject, spent.spent())
		}
	}
	for _, key := range holders {
		a.handleValue(key, can, s)
	}
}

func (s *scope) spent(key string) handling {
	spent := handling(0)
	for _, state := range valueStates {
		if s.reached(state.key, key) {
			spent |= state.entered
		}
	}
	return spent
}

// spentLeft reports the values that are used up in what outlives the function.
func (a *Analyzer) spentLeft(at ast.Span, s *scope) {
	if !a.followsValues() || a.fn.closure || a.peeking() || strings.EqualFold(a.fn.subject.name, token.TextDestructor) {
		return
	}
	for _, v := range s.vars {
		state, key, ok := valueState(v.name)
		if ok && a.outlives(key) && (state.key != advancedKey || !a.onlyStepped(key)) && !a.reportedWithin(at, codes(SpentValue), at) {
			a.breach(SpentValue, at, msgSpentLeft, token.TextVariablePrefix+rootOf(key), state.entered.spent())
		}
	}
}

func rootOf(key string) string {
	for {
		array, _, ok := splitItem(key)
		if !ok {
			return key
		}
		key = array
	}
}

func (a *Analyzer) outlives(key string) bool {
	if name, _ := splitLabel(key); readsMember(key[len(name):]) || strings.Contains(key, token.TextDoubleColon) {
		return true
	}
	name := rootOf(key)
	return slices.Contains(a.fn.globals, name) || slices.ContainsFunc(a.fn.statics, func(v staticVar) bool { return v.name == name }) ||
		a.fn.references != nil && slices.ContainsFunc(a.fn.references.params, func(r reference) bool { return r.name == name })
}

// itemsHandled passes what a loop did with an item on to the array it is from.
func (a *Analyzer) itemsHandled(f ast.Foreach, held types.Type, s *scope) {
	_, depth := a.handleable(held)
	if !a.followsValues() || a.peeking() || depth == 0 {
		return
	}
	array, _ := a.valueHolder(f.Subject())
	if spent := a.itemSpent(f, array, depth-1, s); spent != 0 {
		var heldBuf [aliasBuffer]string
		for _, held := range a.appendHolders(heldBuf[:0], f.Subject(), depth, s) {
			a.handleValue(held, spent, s)
		}
	}
}

func (a *Analyzer) itemSpent(f ast.Foreach, array string, depth int, s *scope) handling {
	var spent handling
	if v, ok := ast.As[ast.Variable](f.Value()); ok {
		spent |= s.spent(itemsAt(ast.VariableName(a.src.Text, v), depth))
	}
	if key, ok := ast.As[ast.Variable](f.Key()); ok && array != token.TextNone {
		spent |= s.spent(itemsAt(a.variableDim(array, key), depth))
	}
	return spent
}

// itemsHeld gives what was done with the items of an array before a loop over it.
func (a *Analyzer) itemsHeld(f ast.Foreach, held types.Type, s *scope) handling {
	_, depth := a.handleable(held)
	if !a.followsValues() || depth == 0 {
		return 0
	}
	var heldBuf [aliasBuffer]string
	keys := a.appendHolders(heldBuf[:0], f.Subject(), depth, s)
	spent := handling(0)
	for _, item := range keys {
		spent |= s.spent(item)
		if s.reached(repeatedKey, item) {
			spent |= spends
		}
	}
	if array, ok := a.valueHolder(f.Subject()); ok {
		keys = s.appendLinkedItems(keys[:0], array)
	}
	if s.heldTwice(keys) {
		spent |= spends
	}
	return spent
}

// itemTaken gives the variable of a loop the states that the items had before it.
func (a *Analyzer) itemTaken(f ast.Foreach, value types.Type, s *scope) {
	key, ok := a.valueHolder(f.Value())
	if !ok || !a.followsValues() {
		return
	}
	if array, ok := a.valueHolder(f.Subject()); ok && a.fn.given != nil {
		var sharingBuf [aliasBuffer]string
		for _, holder := range s.appendSharing(sharingBuf[:0], itemsAt(array, 1)) {
			if name, given := s.givenAs(holder); given {
				s.giveAs(key, name)
				break
			}
		}
	}
	if held := a.exits[len(a.exits)-1].held; held != 0 {
		_, depth := a.handleable(value)
		for _, state := range valueStates {
			if held&state.entered != 0 {
				s.enterState(state.key, itemsAt(key, depth))
			}
		}
	}
}

// valueStored ties a generator or a resource to the property or the array that
// it is written to.
func (a *Analyzer) valueStored(target, value ast.Expr, held types.Type, s *scope) {
	if !a.followsValues() || !a.anyOf(held, a.followedValue) {
		return
	}
	switch target.Kind() {
	case ast.KindArray, ast.KindList:
		a.itemsTaken(target, value, s)
		return
	}
	to, ok := a.valueHolder(target)
	if !ok {
		return
	}
	_, depth := a.handleable(held)
	if from, ok := a.valueHolder(value); ok && depth > 0 {
		a.itemsShared(from, to, held, depth, s)
		return
	}
	if depth > 0 || target.Kind() != ast.KindVariable || value.Kind() != ast.KindVariable {
		a.valueKept(to, value, depth, s)
	}
}

func (a *Analyzer) valueKept(to string, value ast.Expr, depth int, s *scope) {
	if array, ok := ast.As[ast.Array](value); ok && depth > 0 {
		eachItem(array.Items(), func(item ast.ArrayItem, position int) {
			if item.Unpack() {
				a.holdersKept(itemsAt(to, depth), item.Value(), depth, s)
				return
			}
			a.valueKept(s.itemKey(to, item, position, a.src.Text), item.Value(), a.depthOf(item.Value(), depth-1, s), s)
		})
		return
	}
	a.holdersKept(itemsAt(to, depth), value, depth, s)
}

func (a *Analyzer) holdersKept(to string, value ast.Expr, depth int, s *scope) {
	var fromBuf [aliasBuffer]string
	holders := a.appendHolders(fromBuf[:0], value, depth, s)
	for _, from := range holders {
		if a.outlives(to) {
			a.givenAway(from, a.keptIn(to), s)
		}
		s.share(from, to, len(holders) == 1)
	}
	if depth > 0 && a.repeatsValue(value) {
		s.enterState(repeatedKey, to)
	}
}

func (a *Analyzer) followedValue(atom types.Type) bool {
	if isArray(atom) {
		_, value := a.keyValue(atom)
		return a.anyOf(value, a.followedValue)
	}
	return a.mayGenerate(atom) || isResource(atom)
}

// givenAway notes that a value the function was given is kept where any other
// code can use it.
func (a *Analyzer) givenAway(key string, does handling, s *scope) {
	if name, given := s.givenAs(key); given && a.fn.given != nil && !a.peeking() {
		a.fn.given.note(name, does)
	}
}

// captured starts to follow the values that a closure captures.
func (a *Analyzer) captured(c ast.Closure, inner *scope) *givenValues {
	if !a.followsValues() || c.Uses().Len() == 0 {
		return nil
	}
	for _, use := range c.Uses().All() {
		inner.give(ast.VariableName(a.src.Text, use.Var()))
	}
	return &givenValues{}
}

// capturesHandled reports what a closure captures and uses up, since it may run
// again, and takes it for used up in the function that made the closure.
func (a *Analyzer) capturesHandled(c ast.Closure, given *givenValues, s *scope) {
	if given == nil || a.peeking() {
		return
	}
	for _, use := range c.Uses().All() {
		a.captureHandled(ast.VariableName(a.src.Text, use.Var()), c.Span(), given, s)
	}
}

func (a *Analyzer) captureHandled(name string, at ast.Span, given *givenValues, s *scope) {
	held, ok := s.get(name)
	if !ok {
		return
	}
	can, depth := a.handleable(held.typ)
	key := itemsAt(name, depth)
	does := given.handled(name).of(can)
	if spent := s.spent(key) & can; spent != 0 {
		a.breach(SpentValue, at, msgSpentHanded, a.fn.subject, spent.spent())
	} else if does&spends != 0 && does&unsure == 0 {
		a.breach(SpentValue, at, msgSpentAgain, token.TextVariablePrefix+name, does.spent())
	}
	a.handleValue(key, does, s)
}

// arrowHandled does for an arrow function, which goes on with the variables of
// the function that makes it, what capturesHandled does for a closure.
func (a *Analyzer) arrowHandled(f ast.ArrowFunction, inner, s *scope) {
	if !a.followsValues() || a.peeking() {
		return
	}
	for _, v := range inner.vars {
		state, key, ok := valueState(v.name)
		if !ok || s.inState(state.key, key) {
			continue
		}
		root, _ := splitLabel(key)
		if a.takes(f.Params(), root) || s.find(root) < 0 {
			continue
		}
		s.enterState(state.key, key)
		if !a.reportedWithin(f.Span(), codes(SpentValue), f.Span()) {
			a.breach(SpentValue, f.Span(), msgSpentAgain, token.TextVariablePrefix+root, state.entered.spent())
		}
	}
}

func (c namedCallee) declared() declared {
	d := declared{member: c.member, look: c.look, class: c.class, name: c.member.Name(), kind: FunctionCall, ok: true}
	if c.class != (codex.Class{}) {
		d.kind = MethodCall
	}
	return d
}

// itemStates gives what is known about the items of an array, which stays with
// them when others are added.
func (s *scope) itemStates(array string) []variable {
	var held []variable
	for _, v := range s.vars {
		if (isValueStateKey(v.name) || isObjectAliasKey(v.name)) && indexedWhere(v.name, array, func(rest string) bool { return strings.HasPrefix(rest, dimOpen) }) {
			held = append(held, v)
		}
	}
	return held
}

// end is the brace that a function which does not return comes to.
func (f function) end() ast.Span {
	body := f.body.Span()
	return ast.Span{Start: body.End - 1, End: body.End}
}

// onlyStepped tells whether the class never rewinds the generator in a private
// property, but goes on with it by hand wherever it reads it.
func (a *Analyzer) onlyStepped(key string) bool {
	object, name, ok := splitPropertyPath(key)
	if !ok || object != token.TextThis || a.walking.trait != (codex.Class{}) || !a.fn.inClass || a.walking.class != a.fn.class {
		return false
	}
	look, ok := a.fn.class.Property(name)
	if !ok || look.Visibility() != symbols.Private {
		return false
	}
	reads, steps := 0, 0
	names := func(e ast.Expr) bool {
		fetch, ok := ast.As[ast.PropertyFetch](e)
		if !ok {
			return false
		}
		read, literal := codex.MemberName(fetch.Name(), a.src.Text)
		return !literal || read == name
	}
	for _, m := range a.walking.members.All() {
		ast.Walk(m.Node(), func(n ast.Node) bool {
			switch n.Kind() {
			case ast.KindPropertyFetch:
				if names(ast.Narrow[ast.PropertyFetch](n).Expr()) {
					reads++
				}
			case ast.KindMethodCall:
				call := ast.Narrow[ast.MethodCall](n)
				method, literal := codex.MemberName(call.Name(), a.src.Text)
				if literal && !strings.EqualFold(method, methodRewind) && names(call.Object()) {
					steps++
				}
			case ast.KindAssign:
				if names(ast.Narrow[ast.Assign](n).Target()) {
					steps++
				}
			}
			return true
		})
	}
	return reads == steps
}
