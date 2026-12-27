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
	handedKey       = "\\handed\\"
	handedNativeKey = handedKey + "native\\"
)

// lentSlot is what a reference is to: a property, or an item in one.
type lentSlot struct {
	// declared is what the property may hold there, or nil for anything.
	declared types.Type
	// native is the type that PHP keeps the property to whatever is written to it.
	native types.Type
}

func (a *Analyzer) lentSlotOf(property ast.Expr, s *scope) (slot lentSlot, ok bool) {
	p, ok := a.fetchedProperty(property, s)
	if !ok {
		return lentSlot{}, false
	}
	slot.declared = a.propertyType(p.class, p.look, p.receiver)
	if native := p.look.Member().Native(); !native.IsNil() {
		slot.native = a.boundNative(native, nil, callee{receiver: p.receiver, class: p.class})
	}
	return slot, true
}

// referredSlots gives the properties that a variable refers to.
func (a *Analyzer) referredSlots(name string, s *scope) (slots []lentSlot) {
	if !a.reports(codes(KeptReference)) {
		return nil
	}
	if handed, refers := s.get(handedKey + name); refers {
		native, _ := s.get(handedNativeKey + name)
		slots = append(slots, lentSlot{declared: handed.typ, native: native.typ})
	}
	for _, r := range s.references.named(s.vars.names.find(name)) {
		if r.property.IsNil() || len(r.keys) > 0 {
			continue
		}
		if slot, ok := a.lentSlotOf(r.property, s); ok {
			slots = append(slots, slot)
		}
	}
	return slots
}

// item gives the slot that the offsets of an expression lead to.
func (l lentSlot) item(e ast.Expr, a *Analyzer) lentSlot {
	for ; e.Kind() == ast.KindArrayDimFetch; e = ast.Narrow[ast.ArrayDimFetch](e).Array() {
		if l.native = (types.Type{}); l.declared.IsNil() || !a.allOf(l.declared, isArray) {
			return lentSlot{}
		}
		_, l.declared = a.keyValue(l.declared)
	}
	return l
}

// refused gives what a write leaves in the slot where that is not meant to hold it. Nothing
// is left of what PHP refuses to write there.
func (l lentSlot) refused(written types.Type, a *Analyzer) (left types.Type, refused bool) {
	if !l.native.IsNil() {
		written = a.storedAs(l.native, written)
	}
	return written, !l.declared.IsNil() && !a.check.Contains(l.declared, written)
}

// handedSlots gives the slots that a call may give a reference to, which are those of the
// properties that a method returning by reference returns.
func (a *Analyzer) handedSlots(call ast.Expr, s *scope) (slots []lentSlot) {
	if a.peeking() {
		return nil
	}
	switch call.Kind() {
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](call)
		name, named := codex.MemberName(m.Name(), a.src.Text)
		receiver := a.quietly(m.Object(), s).typ
		if !named || receiver.IsNil() {
			return nil
		}
		for atom := range receiver.Atoms() {
			if atom.Kind() != types.KindNamed {
				continue
			}
			if class, known := a.classNamed(atom.Class()); known {
				slots = append(slots, a.slotsHandedBy(class, name, MethodCall)...)
			}
		}
	case ast.KindStaticCall:
		c := ast.Narrow[ast.StaticCall](call)
		name, named := codex.MemberName(c.Name(), a.src.Text)
		a.quiet++
		target, known := a.class(c.Class(), s)
		a.quiet--
		if named && known {
			slots = a.slotsHandedBy(target.class, name, StaticCall)
		}
	}
	return slots
}

func (a *Analyzer) slotsHandedBy(class codex.Class, method string, kind CallKind) (slots []lentSlot) {
	look, ok := class.Method(method)
	if !ok || look.Member().Flags()&symbols.ByRef == 0 || !a.readable(look.Member().File()) {
		return nil
	}
	defer a.enterFile(look.Member().File())()
	defer a.leaveFollowed(a.enterFollowed())
	_, body, inner, ok := a.followedEntry(declared{member: look.Member(), look: look, class: class, name: method, kind: kind, ok: true})
	if !ok {
		return nil
	}
	defer a.leaveBody(inner)
	eachReturned(body.Node(), func(value ast.Expr) {
		if slot, ok := a.lentSlotOf(offsetBase(value), inner); ok {
			slots = append(slots, slot.item(value, a))
		}
	})
	return slots
}

func eachReturned(body ast.Node, visit func(value ast.Expr)) {
	codex.WalkOwnCode(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl:
			return false
		case ast.KindReturn:
			if value := ast.Narrow[ast.Return](n).Value(); !value.IsNil() {
				visit(value)
			}
		}
		return true
	})
}

// handedReferred notes what a variable is a reference to that a call gave. Where it may be
// to several slots it holds what all of them are meant to, and PHP refuses what none takes.
func (a *Analyzer) handedReferred(name string, value ast.Expr, s *scope) {
	if a.strict&StrictAliases == 0 {
		return
	}
	var shared lentSlot
	for _, slot := range a.handedSlots(value, s) {
		if slot.declared.IsNil() {
			continue
		}
		if slot.native.IsNil() {
			slot.native = a.arena.Mixed(types.MixedAny)
		}
		if !shared.declared.IsNil() {
			slot = lentSlot{declared: a.sharedDeclared(shared.declared, slot.declared), native: a.arena.Union(shared.native, slot.native)}
		}
		shared = slot
	}
	if !shared.declared.IsNil() {
		s.put(variable{name: s.arena.Text(handedKey, name), valued: documented(shared.declared), path: true})
		s.put(variable{name: s.arena.Text(handedNativeKey, name), valued: documented(shared.native), path: true})
	}
}

// sharedDeclared gives what two slots are both meant to hold.
func (a *Analyzer) sharedDeclared(x, y types.Type) types.Type {
	if x == y {
		return x
	}
	return a.check.Intersect(a.arena, x, y)
}

func isHandedKey(name string) bool { return strings.HasPrefix(name, handedKey) }

// handedJoined joins what two branches know of the slot that a variable refers to, as
// handedReferred does for the slots of one call.
func (a *Analyzer) handedJoined(own, other *variable) valued {
	if strings.HasPrefix(own.name, handedNativeKey) {
		return documented(a.either(own.typ, other.typ))
	}
	return documented(a.sharedDeclared(own.typ, other.typ))
}

// handedWritten reports what a write leaves in the property that a variable refers to.
func (a *Analyzer) handedWritten(target ast.Expr, s *scope) {
	if s.vars.count(markedVariable) == 0 || a.strict&StrictAliases == 0 {
		return
	}
	v, ok := dimRoot(target)
	if !ok {
		return
	}
	name := ast.VariableName(a.src.Text, v)
	handed, refers := s.get(handedKey + name)
	held, ok := s.get(name)
	if !refers || !ok || held.typ.IsNil() {
		return
	}
	native, _ := s.get(handedNativeKey + name)
	if left, refused := (lentSlot{declared: handed.typ, native: native.typ}).refused(held.typ, a); refused {
		a.breach(UnprovenWrite, target.Span(), msgReferencedWrite, v.Span().Text(a.src.Text), left, handed.typ)
	}
}

// handedProperties gives the names of the properties that the methods of a class hand out
// by reference, which any code may write to then.
func (a *Analyzer) handedProperties(class codex.Class) (names []string, unnamed bool) {
	for look := range class.Members() {
		m := look.Member()
		if m.Kind() != symbols.Method || m.Flags()&symbols.ByRef == 0 || a.cb.Builtin(m.File()) {
			continue
		}
		if !a.readable(m.File()) {
			return nil, true
		}
		leave := a.enterFile(m.File())
		eachReturned(declarationAt[ast.Method](a.tree, m.Span()).Body().Node(), func(value ast.Expr) {
			switch state := codex.StateOf(value, token.TextThis, a.src.Text); {
			case state.Written == 0:
			case state.Property == token.TextNone:
				unnamed = true
			case !slices.Contains(names, state.Property):
				names = append(names, strings.Clone(state.Property))
			}
		})
		leave()
	}
	return names, unnamed
}

func (a *Analyzer) handsOut(class codex.Class, property string) bool {
	names, unnamed := a.handedProperties(class)
	return unnamed || slices.Contains(names, property)
}
