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

type ownWrites struct {
	properties []string
	direct     []string
	escapes    bool
	unknown    bool
}

type ownWalk struct {
	pending    []ownCall
	visited    []codex.Member
	properties []string
}

func receiverEffectOf(m codex.Member) receiverEffect {
	returns := m.Type()
	switch {
	case returns.Kind() == types.KindVoid && !slices.ContainsFunc(slices.Collect(m.Params()), callablePure):
		return writesReceiver
	case m.Doc()&codex.Pure != 0:
		return keepsReceiver
	case m.Doc()&codex.Impure != 0, isThisType(returns):
		return writesReceiver
	}
	return mayWriteReceiver
}

func callablePure(p codex.Param) bool { return p.Doc()&codex.PureUnlessCallableIsImpure != 0 }

func (a *Analyzer) receiverWritten(object ast.Expr, d declared, s *scope) {
	if codex.IsThis(object, a.src.Text) && a.fn.inClass || receiverEffectOf(d.member) != writesReceiver {
		return
	}
	if key, ok := a.stateKey(object); ok {
		a.stateWritten(key, s)
	}
}

func (a *Analyzer) thisWritten(d declared, exactly bool, s *scope) bool {
	effect := receiverEffectOf(d.member)
	if effect == keepsReceiver {
		return true
	}
	own := a.ownWrites(d, exactly)
	switch {
	case own.unknown && effect == writesReceiver:
		a.stateWritten(token.TextThis, s)
	case own.unknown:
	case effect == writesReceiver:
		s.mutateObject(token.TextThis, func(rest string) bool {
			property, isProperty := propertyOf(rest)
			return !isProperty || slices.Contains(own.properties, property) || !a.preservable(property, own.escapes)
		})
		a.forgetStaticState(a.fn.class, s)
	default:
		s.mutateObject(token.TextThis, func(rest string) bool {
			property, isProperty := propertyOf(rest)
			return isProperty && slices.Contains(own.direct, property)
		})
	}
	return !own.unknown
}

func (a *Analyzer) staticStateWritten(k codex.Class, m codex.Member, s *scope) {
	if receiverEffectOf(m) == writesReceiver && a.withinHierarchyOf(k) {
		a.forgetStaticState(k, s)
	}
}

func (a *Analyzer) stateWritten(key string, s *scope) {
	s.mutateObject(key, everyPath)
	if key == token.TextThis && a.fn.inClass {
		a.forgetStaticState(a.fn.class, s)
	}
}

func (a *Analyzer) forgetStaticState(k codex.Class, s *scope) {
	short := k.Name()[strings.LastIndexByte(k.Name(), token.CharBackslash)+1:]
	written := func(v variable) bool {
		owner, _, ok := strings.Cut(v.name, token.TextDoubleColon)
		if !v.path || !ok {
			return false
		}
		switch strings.ToLower(owner) {
		case token.TextSelf, token.TextStatic, token.TextParent:
			return true
		}
		return strings.EqualFold(owner, short) || strings.EqualFold(strings.TrimPrefix(owner, token.TextNamespaceSeparator), k.Name())
	}
	var keys []string
	for _, v := range s.vars {
		if written(v) {
			keys = append(keys, v.name)
		}
	}
	for _, key := range keys {
		s.dropPath(key)
	}
}

func (a *Analyzer) preservable(property string, escapes bool) bool {
	look, ok := a.fn.class.Property(property)
	if !ok || look.Declaring().Name() != a.fn.class.Name() {
		return false
	}
	return !escapes || look.Visibility() == symbols.Private
}

func propertyOf(rest string) (string, bool) {
	rest, ok := strings.CutPrefix(rest, pathSeparator)
	if !ok || strings.Contains(rest, token.TextLeftParen) {
		return token.TextNone, false
	}
	for end := range len(rest) {
		if !lexer.IsLabelChar(rest[end]) {
			return rest[:end], true
		}
	}
	return rest, true
}

type ownCall struct {
	look  codex.Lookup
	exact bool
}

func (a *Analyzer) ownWrites(d declared, exactly bool) ownWrites {
	walk := &a.ownWalk
	walk.pending, walk.visited = append(walk.pending[:0], ownCall{look: d.look, exact: exactly}), walk.visited[:0]
	own := ownWrites{properties: walk.properties[:0]}
	defer func() { walk.properties = own.properties }()
	class := a.fn.class
	if a.fn.lambda || a.walking.trait != (codex.Class{}) || !a.traitsFollowed(class) {
		own.unknown = true
		return own
	}
	followedOut := false
	for {
		if len(walk.pending) == 0 {
			if !followedOut {
				own.direct = own.properties
			}
			if !own.escapes || followedOut {
				return own
			}
			followedOut = true
			if !a.handedOutCalls(class, &own) {
				own.unknown = true
				return own
			}
			walk.thisLetOut(class)
			continue
		}
		call := walk.pending[len(walk.pending)-1]
		walk.pending = walk.pending[:len(walk.pending)-1]
		m := call.look.Member()
		if !ownCode(class, call.look) || m.Flags()&symbols.Abstract != 0 {
			own.escapes = true
			continue
		}
		if !call.exact && !runsExactly(declared{member: m, class: class}) {
			own.escapes = true
		}
		if slices.Contains(walk.visited, m) {
			continue
		}
		walk.visited = append(walk.visited, m)
		body := m.Body()
		if body&codex.WritesAnyProperty != 0 {
			own.unknown = true
			return own
		}
		own.escapes = own.escapes || body&codex.RunsOutside != 0
		for property := range m.Writes() {
			if !slices.Contains(own.properties, property) {
				own.properties = append(own.properties, property)
			}
		}
		for name := range m.Calls() {
			called, ok := class.Method(name)
			if !ok {
				own.escapes = true
				continue
			}
			walk.pending = append(walk.pending, ownCall{look: called})
		}
	}
}

func (a *Analyzer) handedOutCalls(k codex.Class, own *ownWrites) bool {
	c := a.classScan()
	if c.handsOutClosures {
		if c.closures.unknown {
			return false
		}
		for _, name := range c.closures.writes {
			own.properties = addName(own.properties, name)
		}
	}
	a.ownWalk.call(k, c.handedOut)
	if c.handsOutClosures {
		a.ownWalk.call(k, c.closures.calls)
	}
	return true
}

func (w *ownWalk) call(k codex.Class, calls []scannedCall) {
	for _, call := range calls {
		if look, ok := k.Method(call.name); ok {
			w.pending = append(w.pending, ownCall{look: look, exact: call.exact})
		}
	}
}

func (w *ownWalk) thisLetOut(k codex.Class) {
	letOut := false
	for look := range k.Members() {
		if look.Member().Kind() == symbols.Method && ownCode(k, look) && look.Member().Body()&codex.LetsThisOut != 0 {
			letOut = true
			break
		}
	}
	if !letOut {
		return
	}
	for look := range k.Members() {
		if look.Member().Kind() == symbols.Method && ownCode(k, look) && look.Visibility() != symbols.Private && !strings.EqualFold(look.Name(), token.TextConstructor) {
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
		if !ok || t.Decl().Kind() != symbols.Trait || !a.analysed(t.Decl().File().Path()) || !a.readable(t.Decl().File()) {
			return false
		}
		for range t.Decl().Traits() {
			return false
		}
	}
	return true
}

func lambdaWritten(k codex.Class, property string) bool {
	for look := range k.Members() {
		m := look.Member()
		if m.Kind() != symbols.Method || !ownCode(k, look) {
			continue
		}
		for written := range m.LambdaWrites() {
			if written == property {
				return true
			}
		}
	}
	return false
}
