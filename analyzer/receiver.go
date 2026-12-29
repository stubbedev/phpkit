package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type receiverEffect uint8

const (
	keepsReceiver receiverEffect = iota
	mayWriteReceiver
	writesReceiver
)

type lentWrites func(k codex.Class, method codex.Lookup) calleeWrites

type ownUse struct {
	properties []string
	replaced   []string
	letOut     []string
	escapes    bool
	unknown    bool
}

func (w ownUse) writes(property string) bool {
	return slices.Contains(w.properties, property) || slices.Contains(w.letOut, property)
}

func (w ownUse) writesItself(rest string) bool {
	property, isProperty := propertyOf(rest)
	return isProperty && slices.Contains(w.properties, property)
}

type ownWalk struct {
	pending    []ownCall
	visited    map[codex.Member]uint32
	walk       uint32
	properties []string
	replaced   []string
}

func receiverEffectOf(m codex.Member) receiverEffect {
	returns := m.Type()
	switch {
	case returns.Kind() == types.KindVoid && !anyParam(m, callablePure):
		return writesReceiver
	case m.Doc()&codex.Pure != 0:
		return keepsReceiver
	case m.Doc()&codex.Impure != 0, m.Stated()&codex.StatesWritingThis != 0, isThisType(returns), statesWritingReceiver(m):
		return writesReceiver
	}
	return mayWriteReceiver
}

// receiverEffect counts a method that is found to give nothing as one declared void:
// it is called for what it changes.
func (a *Analyzer) receiverEffect(d declared) receiverEffect {
	effect := receiverEffectOf(d.member)
	if effect != mayWriteReceiver || !a.infersUndeclared() || !d.member.Type().IsNil() {
		return effect
	}
	if d.exact = d.exact || runsExactly(d); isNull(a.returnedBy(d)) {
		return writesReceiver
	}
	return effect
}

func statesWritingReceiver(m codex.Member) bool {
	const stated = codex.Restricted | codex.WritesOwnProperties
	return m.Capabilities()&stated == stated
}

func callablePure(p codex.Param) bool { return p.Doc()&codex.PureUnlessCallableIsImpure != 0 }

func (a *Analyzer) receiverWritten(object ast.Expr, d declared, s *scope) {
	eachCarried(object, true, func(object ast.Expr, _ bool) { a.objectWritten(object, d, s) })
}

func (a *Analyzer) objectWritten(object ast.Expr, d declared, s *scope) {
	if codex.IsThis(object, a.src.Text) && a.fn.inClass {
		return
	}
	if a.trustsDeclaredWrites() {
		if key, ok := a.stateKey(object); ok {
			a.declaredWritten(key, d, s)
		}
		return
	}
	key, keyed := a.stateKey(object)
	switch a.receiverEffect(d) {
	case writesReceiver:
		if keyed {
			a.stateWritten(key, s)
		}
		a.untracedReceiverWritten(object, s, token.TextNone)
	case mayWriteReceiver:
		own := a.seenWritten(d.class, d.look)
		if keyed {
			a.seenWrittenOn(key, d.class, d.look, s)
		}
		a.untracedReceiverWritten(object, s, own.properties...)
	}
}

// namelessWritten forgets what is known of an object once a method ran on it that no single
// name tells.
func (a *Analyzer) namelessWritten(m ast.MethodCall, s *scope) {
	if m.Args().RestPlaceholder() || a.trustsDeclaredWrites() {
		return
	}
	eachCarried(m.Object(), true, func(object ast.Expr, _ bool) {
		if key, ok := a.stateKey(object); ok {
			a.stateWritten(key, s)
		}
	})
}

// fluentWritten forgets what a method writes on the object that the calls before it in a
// chain gave.
func (a *Analyzer) fluentWritten(key string, d declared, s *scope) {
	switch {
	case key == token.TextThis && a.fn.inClass:
		a.thisWritten(d, runsExactly(d), s)
	case a.trustsDeclaredWrites():
		a.declaredWritten(key, d, s)
	case a.receiverEffect(d) == writesReceiver:
		a.stateWritten(key, s)
	case a.receiverEffect(d) == mayWriteReceiver:
		a.seenWrittenOn(key, d.class, d.look, s)
	}
}

func (a *Analyzer) thisWritten(d declared, exactly bool, s *scope) {
	d.exact = exactly
	if a.trustsDeclaredWrites() {
		a.declaredWritten(token.TextThis, d, s)
		return
	}
	switch a.receiverEffect(d) {
	case writesReceiver:
		a.ownPropertiesWritten(a.ownWrites(d, exactly), s)
	case mayWriteReceiver:
		a.seenWrittenOn(token.TextThis, a.fn.class, d.look, s)
	}
}

// ownWritesKnown tells whether a call to a method of $this is known to write no other
// properties than those named.
func (a *Analyzer) ownWritesKnown(d declared, exactly bool) bool {
	d.exact = exactly
	switch {
	case a.receiverEffect(d) == keepsReceiver:
		return true
	case a.trustsDeclaredWrites():
		return !a.declaredWrites(d.class, d.look).unknown
	}
	return !a.ownWrites(d, exactly).unknown
}

// seenWrittenOn forgets what a method is seen to write on an object, and doubts what is known
// of the rest where it may write more. What the method gave before is kept.
func (a *Analyzer) seenWrittenOn(key string, class codex.Class, look codex.Lookup, s *scope) {
	own := a.seenWritten(class, look)
	a.namedWritten(key, class, look.Name(), own, s)
	if own.escapes {
		a.doubtWrites(key, func(rest string) bool {
			if method, ok := resultOf(rest); ok {
				return !strings.EqualFold(method, look.Name())
			}
			property, _ := propertyOf(rest)
			held, ok := class.Property(property)
			return !ok || !readonlyMember(held)
		}, s)
	}
}

// seenWritten gives the properties that a method is seen to write on its object, by the code
// that its class inherits too. It escapes where the method may write others.
func (a *Analyzer) seenWritten(class codex.Class, look codex.Lookup) ownUse {
	look, ok := runBy(class, look)
	if !ok || !walkable(class, look) && !a.inheritedCode(look) {
		return ownUse{escapes: true}
	}
	return a.methodUses.found[a.useOf(class, look, useAsk{kind: propertiesSeenWritten, in: a.file})].ownUse
}

// namedWritten forgets the properties a call writes, and the results of other methods
// that read them. What the called method gave before is kept: most that write what they
// read fill it in once.
func (a *Analyzer) namedWritten(key string, class codex.Class, called string, own ownUse, s *scope) {
	if len(own.properties) > 0 {
		s.mutateObject(key, a.touchedBy(class, called, own))
	}
}

func (a *Analyzer) touchedBy(class codex.Class, called string, own ownUse) func(rest string) bool {
	return func(rest string) bool {
		if own.writesItself(rest) {
			return true
		}
		method, ok := resultOf(rest)
		return ok && !strings.EqualFold(method, called) && a.readsAny(class, method, own.properties)
	}
}

// namesMethod tells whether an expression is written like [$object, 'method'].
func namesMethod(callable ast.Expr) bool {
	array, ok := ast.As[ast.Array](callable)
	return ok && array.Items().Len() == codex.CallablePairItems
}

// callableWritten treats a call of [$object, 'method'] as one of the method.
func (a *Analyzer) callableWritten(callable ast.Expr, typ types.Type, s *scope) {
	if !namesMethod(callable) {
		return
	}
	object := ast.Narrow[ast.Array](callable).Items().At(0)
	if d, known := a.calleeOf(typ); known && d.kind == MethodCall && !object.IsNil() && !object.Unpack() {
		a.receiverWritten(object.Value(), d, s)
	}
}

func (a *Analyzer) trustsDeclaredWrites() bool {
	return a.infersAsPsalm() && a.fn.exit == nil
}

func (a *Analyzer) declaredWritten(key string, d declared, s *scope) {
	effect := a.receiverEffect(d)
	if effect == keepsReceiver {
		return
	}
	own := a.declaredWrites(d.class, d.look)
	own.writtenTo(key, effect == writesReceiver || len(own.properties) > 0, s)
	if effect == writesReceiver {
		s.forgetFactsOn(key)
	}
	if own.unknown && a.withinHierarchyOf(d.class) {
		a.forgetStaticState(d.class, s)
	}
}

func (w ownUse) writtenTo(key string, results bool, s *scope) {
	if !results && len(w.properties) == 0 {
		return
	}
	s.mutateObject(key, func(rest string) bool {
		property, isProperty := propertyOf(rest)
		if !isProperty {
			return results
		}
		return slices.Contains(w.replaced, property)
	})
	for _, property := range w.properties {
		if !slices.Contains(w.replaced, property) {
			s.mutateObject(s.arena.Text(key, pathSeparator, property), everyPath)
		}
	}
}

func (a *Analyzer) staticStateWritten(k codex.Class, look codex.Lookup, s *scope) {
	if receiverEffectOf(look.Member()) != writesReceiver || !a.withinHierarchyOf(k) {
		return
	}
	if !a.trustsDeclaredWrites() || a.declaredWrites(k, look).unknown {
		a.forgetStaticState(k, s)
	}
}

func (a *Analyzer) stateWritten(key string, s *scope) {
	s.mutateWhole(key)
	if key == token.TextThis && a.fn.inClass {
		a.forgetStaticState(a.fn.class, s)
	}
}

func (a *Analyzer) outsideCalled(callable types.Type, s *scope) {
	defer s.followAgain(s.valuesFollowed())
	if !a.allOf(callable, pureCallable) {
		s.dropPath(bufferKey)
		a.anythingRan(s)
		if a.strict&StrictAliases == 0 {
			a.keptWritten(s)
		}
		a.capturedWritten(s)
	}
	if !a.fn.inClass || a.features&FeatureTrustCallables != 0 || a.allOf(callable, func(atom types.Type) bool { return pureCallable(atom) || a.runsElsewhere(atom) }) {
		return
	}
	a.ownPropertiesWritten(a.outsideWrites(), s)
}

func (a *Analyzer) handedOver(s *scope) {
	defer s.followAgain(s.valuesFollowed())
	a.anythingRan(s)
	if a.fn.inClass && a.infersAsPsalm() {
		a.ownPropertiesWritten(a.outsideWrites(), s)
	}
}

func (a *Analyzer) runsElsewhere(callable types.Type) bool {
	origin, ok := callable.Origin()
	if !ok || origin.Class == token.TextNone {
		return ok
	}
	k, ok := a.cb.Class(origin.Class)
	return ok && !a.withinHierarchyOf(k)
}

func (a *Analyzer) unknownMethodCalled(s *scope) {
	var present []string
	for _, v := range s.vars.of(pathVariable) {
		if v.path && v.bound == boundByPresence && a.undeclaredOfThis(v.name) {
			present = append(present, v.name)
		}
	}
	a.ownPropertiesWritten(a.outsideWrites(), s)
	for _, key := range present {
		s.narrowPresent(key, documented(a.arena.Mixed(types.MixedAny)))
	}
}

func (a *Analyzer) undeclaredOfThis(key string) bool {
	rest, ok := strings.CutPrefix(key, token.TextThis)
	if !ok {
		return false
	}
	property, tail, ok := splitMember(rest)
	if !ok || tail != token.TextNone {
		return false
	}
	_, declared := a.fn.class.Property(property)
	return !declared
}

func (a *Analyzer) ownPropertiesWritten(own ownUse, s *scope) {
	if own.unknown {
		a.stateWritten(token.TextThis, s)
		return
	}
	s.mutateObject(token.TextThis, func(rest string) bool {
		property, isProperty := propertyOf(rest)
		return !isProperty || own.writes(property) || !a.preservable(property, own.escapes)
	})
	a.forgetStaticState(a.fn.class, s)
}

// outsideWrites gives what code this method does not call itself may write: the
// class's closures and every method that can be reached from outside of it.
func (a *Analyzer) outsideWrites() ownUse {
	class := a.fn.class
	if !a.ownFollowed() {
		return ownUse{unknown: true}
	}
	c := a.classScan()
	if c.outsideKnown {
		return c.outside
	}
	c.outsideKnown = true
	if c.closures.unknown {
		c.outside.unknown = true
		return c.outside
	}
	walk := &a.ownWalk
	walk.begin()
	walk.call(class, c.closures.calls)
	walk.call(class, c.handedOut)
	walk.reachable(class)
	own := ownUse{properties: slices.Clone(c.closures.writes)}
	a.callsWrite(class, walk.pending, nil, &own)
	own.escapes = true
	handed, unnamed := a.handedProperties(class)
	own.properties, own.unknown = addNames(own.properties, slices.Values(handed)), own.unknown || unnamed
	c.outside = own
	return own
}

func (a *Analyzer) ownFollowed() bool {
	return a.fn.lambda == noLambda && a.walking.class == a.fn.class && a.walking.trait == (codex.Class{}) && a.traitsFollowed(a.fn.class)
}

func (a *Analyzer) staticWritten(target ast.Expr, s *scope) {
	p, ok := ast.As[ast.StaticPropertyFetch](offsetBase(target))
	if !ok {
		return
	}
	a.quiet++
	class, known := a.class(p.Class(), s)
	a.quiet--
	if known || a.forgetsAliases() {
		a.staticAliasesWritten(p, class.class, s)
	}
	switch {
	case !known:
	case p.Name().Kind() == ast.KindVariable:
		a.forgetStatics(class.class, s, namedAtRunTime)
	default:
		a.forgetStaticState(class.class, s)
	}
}

// staticAliasesWritten notes that the written property may be the one that is known
// under other names of its class: self, static, parent and a name may mean the same.
func (a *Analyzer) staticAliasesWritten(p ast.StaticPropertyFetch, written codex.Class, s *scope) {
	owner, name := p.Class().Span().Text(a.src.Text), p.Name().Span().Text(a.src.Text)
	alias := func(class, member string) bool {
		return !strings.EqualFold(class, owner) && propertyLabel(member) == name && (a.forgetsAliases() || a.namesClass(class, written) || a.sameStatic(class, member, written))
	}
	var held []variable
	s.vars.ofClasses(func(_ int, v *variable) {
		if class, member, ok := strings.Cut(v.name, token.TextDoubleColon); ok && member == name && alias(class, member) {
			held = append(held, *v)
		}
	})
	s.forgetStaticPaths(alias)
	path, ok := a.pathOf(p.Expr())
	if !ok {
		return
	}
	value, ok := s.get(path)
	if !ok {
		return
	}
	for _, v := range held {
		s.setPath(v.name, v.with(value.valued, a.unionOf))
	}
}

// namesClass tells whether a class is written the way that may name another one here.
func (a *Analyzer) namesClass(name string, k codex.Class) bool {
	switch strings.ToLower(name) {
	case token.TextSelf, token.TextStatic, token.TextParent:
		return a.withinHierarchyOf(k)
	}
	return namesShortly(name, k)
}

func shortName(name string) string {
	return name[strings.LastIndexByte(name, token.CharBackslash)+1:]
}

func namesShortly(name string, k codex.Class) bool {
	return strings.EqualFold(name, shortName(k.Name())) || strings.EqualFold(strings.TrimPrefix(name, token.TextNamespaceSeparator), k.Name())
}

func namedAtRunTime(property string) bool {
	name := strings.TrimPrefix(property, token.TextVariablePrefix)
	return name != token.TextNone && (name[0] == token.CharDollar || name[0] == token.CharLeftBrace)
}

func (a *Analyzer) forgetStaticState(k codex.Class, s *scope) {
	a.forgetStatics(k, s, func(string) bool { return true })
}

func (a *Analyzer) forgetStatics(k codex.Class, s *scope, forgets func(property string) bool) {
	written := func(owner, property string) bool {
		if !forgets(property) {
			return false
		}
		switch strings.ToLower(owner) {
		case token.TextSelf, token.TextStatic, token.TextParent:
			return true
		}
		return namesShortly(owner, k) || a.sameStatic(owner, property, k)
	}
	s.forgetStaticPaths(written)
}

func (s *scope) forgetStaticPaths(written func(owner, property string) bool) {
	reads := func(path string) bool {
		owner, property, ok := strings.Cut(path, token.TextDoubleColon)
		return ok && written(owner, property) || readsStaticWhere(path, written)
	}
	var keys []string
	s.vars.ofClasses(func(_ int, v *variable) {
		if reads(v.name) {
			keys = append(keys, v.name)
		}
	})
	for _, key := range keys {
		s.dropPath(key)
	}
	s.forgetRelated(reads)
	s.propertiesWritten(reads)
}

func (a *Analyzer) preservable(property string, escapes bool) bool {
	look, ok := a.fn.class.Property(property)
	if !ok || look.Declaring().Name() != a.fn.class.Name() {
		return false
	}
	if readonlyMember(look) {
		return true
	}
	return !escapes || look.Visibility() == symbols.Private
}

func propertyOf(rest string) (string, bool) {
	name, tail, ok := splitMember(rest)
	if !ok || strings.Contains(tail, token.TextLeftParen) {
		return token.TextNone, false
	}
	return name, true
}

// resultOf names the method whose result a path starts with.
func resultOf(rest string) (string, bool) {
	name, tail, ok := splitMember(rest)
	return name, ok && strings.HasPrefix(tail, token.TextLeftParen)
}

func splitMember(rest string) (name, tail string, ok bool) {
	member, ok := strings.CutPrefix(rest, pathSeparator)
	if !ok {
		return token.TextNone, rest, false
	}
	name, tail = splitLabel(member)
	return name, tail, true
}

func splitLabel(text string) (label, tail string) {
	for end := range len(text) {
		if !lexer.IsLabelChar(text[end]) {
			return text[:end], text[end:]
		}
	}
	return text, token.TextNone
}

type ownCall struct {
	look  codex.Lookup
	exact bool
}

func (a *Analyzer) ownWrites(d declared, exactly bool) ownUse {
	class := a.fn.class
	if !a.ownFollowed() {
		return ownUse{unknown: true}
	}
	var own ownUse
	a.callsWrite(class, []ownCall{{look: d.look, exact: exactly}}, nil, &own)
	if own.escapes && !own.unknown {
		letOut := a.letOutWrites(class)
		own.letOut, own.unknown = letOut.properties, letOut.unknown
	}
	return own
}

func (a *Analyzer) declaredWrites(class codex.Class, look codex.Lookup) ownUse {
	walk := &a.ownWalk
	walk.begin()
	walk.pending = append(walk.pending, ownCall{look: look})
	own := ownUse{properties: walk.properties[:0], replaced: walk.replaced[:0]}
	walk.followDeclared(a, class, &own)
	walk.properties, walk.replaced = own.properties, own.replaced
	return own
}

func (w *ownWalk) begin() {
	if w.visited == nil {
		w.visited = map[codex.Member]uint32{}
	}
	w.pending = w.pending[:0]
	w.walk++
}

func (w *ownWalk) followDeclared(a *Analyzer, class codex.Class, own *ownUse) {
	for len(w.pending) > 0 {
		call := w.pending[len(w.pending)-1]
		w.pending = w.pending[:len(w.pending)-1]
		m := call.look.Member()
		if w.visited[m] == w.walk {
			continue
		}
		w.visited[m] = w.walk
		if a.cb.Builtin(m.File()) {
			own.builtinWrites(a.cb, class, m)
			continue
		}
		own.replaced = addNames(own.replaced, slices.Values(own.bodyWrites(a, class, call.look, a.calleeWritesAnalysed)))
		own.replaced = addNames(own.replaced, m.Body(a).Replaces())
		for name := range m.Body(a).Calls() {
			if called, ok := a.methodRunFrom(class, call.look, name); ok {
				w.pending = append(w.pending, ownCall{look: called})
			}
		}
		for name := range m.Body(a).ParentCalls() {
			if called, ok := a.parentMethod(class, call.look, name); ok {
				w.pending = append(w.pending, ownCall{look: called})
			}
		}
	}
}

func (a *Analyzer) parentMethod(class codex.Class, caller codex.Lookup, name string) (codex.Lookup, bool) {
	from := class
	if declaring, ok := a.cb.Class(caller.Declaring().Name()); ok && declaring.Decl().Kind() != symbols.Trait {
		from = declaring
	}
	parent, ok := a.classNamed(from.Decl().Parent())
	if !ok {
		return codex.Lookup{}, false
	}
	return parent.Method(name)
}

func (w *ownUse) bodyWrites(by codex.BodyReader, class codex.Class, look codex.Lookup, lent lentWrites) []string {
	body := look.Member().Body(by)
	w.unknown = w.unknown || body.Flags()&codex.WritesAnyProperty != 0
	w.properties = addNames(w.properties, body.Writes())
	if !body.LendsProperties() {
		return nil
	}
	callees := lent(class, look)
	w.unknown = w.unknown || callees.unnamed
	w.properties = addNames(w.properties, slices.Values(callees.lent))
	return callees.lent
}

func (w *ownUse) builtinWrites(cb *codex.Codebase, class codex.Class, m codex.Member) {
	if receiverEffectOf(m) == keepsReceiver {
		return
	}
	for look := range class.Members() {
		if member := look.Member(); member.Kind() == symbols.Property && cb.Builtin(member.File()) {
			w.properties, w.replaced = addName(w.properties, look.Name()), addName(w.replaced, look.Name())
		}
	}
}

func (a *Analyzer) letOutWrites(k codex.Class) ownUse {
	c := a.classScan()
	if c.letOutKnown {
		return c.letOut
	}
	c.letOutKnown = true
	if c.handsOutClosures && c.closures.unknown {
		c.letOut.unknown = true
		return c.letOut
	}
	walk := &a.ownWalk
	walk.begin()
	walk.call(k, c.handedOut)
	from := len(a.letOut)
	own := ownUse{properties: a.letOut[from:]}
	if c.handsOutClosures {
		for _, name := range c.closures.writes {
			own.properties = addName(own.properties, name)
		}
		walk.call(k, c.closures.calls)
	}
	walk.thisLetOut(a, k)
	a.callsWrite(k, walk.pending, nil, &own)
	a.letOut = append(a.letOut[:from], own.properties...)
	own.properties = a.letOut[from:len(a.letOut):len(a.letOut)]
	c.letOut = own
	return own
}

func (w *ownWalk) call(k codex.Class, calls []scannedCall) {
	for _, call := range calls {
		if look, ok := k.Method(call.name); ok {
			w.pending = append(w.pending, ownCall{look: look, exact: call.exact})
		}
	}
}

func (w *ownWalk) thisLetOut(by codex.BodyReader, k codex.Class) {
	letOut := false
	for look := range k.OwnMembers() {
		if look.Member().Kind() == symbols.Method && look.Member().Body(by).Flags()&codex.LetsThisOut != 0 {
			letOut = true
			break
		}
	}
	if letOut {
		w.reachable(k)
	}
}

func (w *ownWalk) reachable(k codex.Class) {
	for look := range k.OwnMembers() {
		if look.Member().Kind() == symbols.Method && look.Visibility() != symbols.Private && !strings.EqualFold(look.Name(), token.TextConstructor) {
			w.pending = append(w.pending, ownCall{look: look, exact: true})
		}
	}
}

func ownCode(k codex.Class, look codex.Lookup) bool {
	declaring := look.Declaring().Name()
	if declaring == k.Name() {
		return true
	}
	for trait := range k.Decl().Traits() {
		if strings.EqualFold(trait, declaring) {
			return true
		}
	}
	return false
}

func (a *Analyzer) traitsFollowed(k codex.Class) bool {
	for range k.Decl().Adaptations() {
		return false
	}
	for name := range k.Decl().Traits() {
		t, ok := a.cb.Class(name)
		if !ok || t.Decl().Kind() != symbols.Trait || !a.followable(t.Decl().File()) {
			return false
		}
		for range t.Decl().Traits() {
			return false
		}
	}
	return true
}

func (a *Analyzer) lambdaWritten(k codex.Class, property string) bool {
	for look := range k.OwnMembers() {
		m := look.Member()
		if m.Kind() != symbols.Method {
			continue
		}
		for written := range m.Body(a).LambdaWrites() {
			if written == property {
				return true
			}
		}
	}
	return false
}
