package codex

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
)

// moving holds the closures of a file until it is known whether it binds any:
// one outside of a class can be bound by whoever gets it.
type moving struct {
	closures []movableClosure
	classEnd uint32
	end      uint32
	binds    bool
}

type movableClosure struct {
	node    ast.Node
	inClass bool
}

func (m *moving) closure(n ast.Node) {
	span := n.Span()
	if span.Start < m.end {
		return
	}
	m.end = span.End
	m.closures = append(m.closures, movableClosure{node: n, inClass: span.Start < m.classEnd})
}

func nameIs(e ast.Expr, src string, names ...string) bool {
	name, ok := MemberName(e, src)
	return ok && slices.ContainsFunc(names, func(wanted string) bool { return strings.EqualFold(name, wanted) })
}

func (s *scanner) movedNames() uint32 {
	first := len(s.f.names)
	for _, c := range s.moving.closures {
		if s.moving.binds || !c.inClass {
			ast.Walk(c.node, func(n ast.Node) bool {
				s.movedName(n)
				return true
			})
		}
	}
	moved := s.f.names[first:]
	slices.SortFunc(moved, func(x, y text) int { return int(int64(x.at) - int64(y.at)) })
	moved = slices.Compact(moved)
	s.f.names = s.f.names[:first+len(moved)]
	return uint32(len(moved))
}

func (s *scanner) movedName(n ast.Node) {
	WriteTargets(n, s.movedProperty)
	switch n.Kind() {
	case ast.KindMethodCall:
		s.movedMember(ast.Narrow[ast.MethodCall](n).Name())
	case ast.KindStaticCall:
		s.movedMember(ast.Narrow[ast.StaticCall](n).Name())
	case ast.KindArg:
		s.movedProperty(ast.Narrow[ast.Arg](n).Value())
	}
}

func (s *scanner) movedProperty(target ast.Expr) {
	switch target = OffsetsRemoved(target); target.Kind() {
	case ast.KindPropertyFetch:
		s.movedMember(ast.Narrow[ast.PropertyFetch](target).Name())
	case ast.KindStaticPropertyFetch:
		if v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](target).Name()); ok {
			s.f.names = append(s.f.names, s.intern(ast.VariableName(s.src, v)))
		}
	}
}

func (s *scanner) movedMember(name ast.Expr) {
	if text, ok := MemberName(name, s.src); ok {
		s.f.names = append(s.f.names, s.intern(text))
	}
}

// OffsetsRemoved gives what the offsets of an expression are taken of.
func OffsetsRemoved(e ast.Expr) ast.Expr {
	for e.Kind() == ast.KindArrayDimFetch {
		e = ast.Narrow[ast.ArrayDimFetch](e).Array()
	}
	return e
}
