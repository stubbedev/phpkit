package codex

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/packed"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// moving holds the members that code names which may run in another class, until
// it is known whether the file binds any of its closures.
type moving struct {
	classes []enclosingClass
	named   []namedMember
	end     uint32
	binds   bool
}

type enclosingClass struct {
	end   uint32
	class int
}

// namedMember is named by code in a class of the file, or in none that is known
// to be the one it runs in.
type namedMember struct {
	name     text
	class    int
	callable bool
}

// CallablePairItems are the items of an array that names a method: a class or an
// object and the name.
const CallablePairItems = 2

const unknownClass = -1

func (m *moving) enter(class int, end uint32) {
	m.classes = append(m.classes, enclosingClass{end: end, class: class})
}

func (m *moving) classAt(at uint32) int {
	for len(m.classes) > 0 && m.classes[len(m.classes)-1].end <= at {
		m.classes = m.classes[:len(m.classes)-1]
	}
	if len(m.classes) == 0 {
		return unknownClass
	}
	return m.classes[len(m.classes)-1].class
}

func (s *scanner) callableArray(array ast.Array) {
	items := array.Items()
	if items.Len() != CallablePairItems || items.At(0).IsNil() || items.At(1).IsNil() {
		return
	}
	if name, ok := ast.StringValue(items.At(1).Value(), s.src); ok {
		s.callableNamed(name, array.Span().Start)
	}
}

func (s *scanner) callableString(literal ast.Literal) {
	if literal.Token() != token.ConstantString || !strings.Contains(literal.Span().Text(s.src), token.TextDoubleColon) {
		return
	}
	if callable, ok := ast.StringValue(literal.Expr(), s.src); ok {
		_, name, _ := strings.CutLast(callable, token.TextDoubleColon)
		s.callableNamed(name, literal.Span().Start)
	}
}

func (s *scanner) callableNamed(method string, at uint32) {
	s.moving.named = append(s.moving.named, namedMember{name: s.intern(method), class: s.moving.classAt(at), callable: true})
}

func nameIs(e ast.Expr, src string, names ...string) bool {
	name, ok := MemberName(e, src)
	return ok && slices.ContainsFunc(names, func(wanted string) bool { return strings.EqualFold(name, wanted) })
}

func (s *scanner) movedNames() uint32 {
	for i := range s.moving.named {
		if m := &s.moving.named[i]; s.moving.binds && !m.callable {
			m.class = unknownClass
		}
	}
	slices.SortFunc(s.moving.named, func(x, y namedMember) int {
		return cmp.Or(cmp.Compare(x.class, y.class), cmp.Compare(x.name.at, y.name.at))
	})
	first, class := len(s.f.names), unknownClass
	for _, m := range slices.Compact(s.moving.named) {
		if m.class != class {
			class = m.class
			s.indexMembers(class)
		}
		if class == unknownClass || !s.declares(class, m.name) {
			s.f.names = append(s.f.names, m.name)
		}
	}
	moved := s.f.names[first:]
	slices.SortFunc(moved, func(x, y text) int { return cmp.Compare(x.at, y.at) })
	moved = slices.Compact(moved)
	s.f.names = s.f.names[:first+len(moved)]
	return uint32(len(moved))
}

func (s *scanner) membersOf(class int) []memberRecord {
	return cut(s.f.members, s.f.classes[class].members)
}

func (s *scanner) indexMembers(class int) {
	clear(s.methods)
	for i, m := range s.membersOf(class) {
		if m.kind == symbols.Method || m.kind == symbols.Property {
			s.methods[s.hash(s.nameOf(m))] = i
		}
	}
}

// declares tells whether the class that is indexed has the member itself: code
// in the class that names it means that one.
func (s *scanner) declares(class int, name text) bool {
	member := packed.Text(s.bytes(name))
	i, ok := s.methods[s.hash(member)]
	return ok && strings.EqualFold(s.nameOf(s.membersOf(class)[i]), member)
}

// movedName notes the member that a node writes, calls or hands to a call when it
// is in a closure.
func (s *scanner) movedName(n ast.Node) {
	if n.Span().Start >= s.moving.end {
		return
	}
	switch n.Kind() {
	case ast.KindMethodCall:
		s.movedMember(ast.Narrow[ast.MethodCall](n).Name())
	case ast.KindStaticCall:
		s.movedMember(ast.Narrow[ast.StaticCall](n).Name())
	case ast.KindArg:
		s.movedProperty(ast.Narrow[ast.Arg](n).Value())
	default:
		WriteTargets(n, s.moveProperty)
	}
}

func (s *scanner) movedProperty(target ast.Expr) {
	switch target = OffsetsRemoved(target); target.Kind() {
	case ast.KindPropertyFetch:
		s.movedMember(ast.Narrow[ast.PropertyFetch](target).Name())
	case ast.KindStaticPropertyFetch:
		if v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](target).Name()); ok {
			s.moves(ast.VariableName(s.src, v), v.Span().Start)
		}
	}
}

func (s *scanner) movedMember(name ast.Expr) {
	if text, ok := MemberName(name, s.src); ok {
		s.moves(text, name.Span().Start)
	}
}

func (s *scanner) moves(member string, at uint32) {
	s.moving.named = append(s.moving.named, namedMember{name: s.intern(member), class: s.moving.classAt(at)})
}

// OffsetsRemoved gives what the offsets of an expression are taken of.
func OffsetsRemoved(e ast.Expr) ast.Expr {
	for e.Kind() == ast.KindArrayDimFetch {
		e = ast.Narrow[ast.ArrayDimFetch](e).Array()
	}
	return e
}
