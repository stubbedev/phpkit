package codex

import (
	"math"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	intBase        = 0
	numberBits     = 64
	maxShapeItems  = 64
	textUnderscore = string(rune(token.CharUnderscore))
)

func (s *scanner) value(e ast.Expr) types.ID {
	if e.IsNil() {
		return 0
	}
	t := s.valueType(e)
	return t.ID()
}

func (s *scanner) valueType(e ast.Expr) types.Type {
	a := s.arena
	switch e.Kind() {
	case ast.KindLiteral:
		return LiteralType(a, ast.Narrow[ast.Literal](e), s.src)
	case ast.KindInterpolatedString:
		return a.String(0)
	case ast.KindMagicConst:
		return MagicConstType(a, ast.Narrow[ast.MagicConst](e).Token())
	case ast.KindConstFetch:
		return s.constFetch(ast.Narrow[ast.ConstFetch](e))
	case ast.KindClassConstFetch:
		return s.classConstFetch(ast.Narrow[ast.ClassConstFetch](e))
	case ast.KindPropertyFetch:
		return s.propertyFetch(ast.Narrow[ast.PropertyFetch](e))
	case ast.KindArray:
		return s.array(ast.Narrow[ast.Array](e))
	case ast.KindUnary:
		return s.unary(ast.Narrow[ast.Unary](e))
	case ast.KindBinary:
		return s.binary(ast.Narrow[ast.Binary](e))
	case ast.KindNew:
		if ref, ok := ClassOf(ast.Narrow[ast.New](e).Class(), s.source()); ok {
			return a.Named(ref.Name, types.Exact)
		}
	}
	return types.Type{}
}

func MagicConstType(a *types.Arena, k token.Kind) types.Type {
	if k == token.LineConst {
		return a.IntRange(types.Range{Min: 1, HasMin: true})
	}
	return a.String(0)
}

func LiteralType(a *types.Arena, lit ast.Literal, src string) types.Type {
	text := lit.Span().Text(src)
	switch lit.Token() {
	case token.IntegerLiteral:
		if v, err := strconv.ParseInt(text, intBase, numberBits); err == nil {
			return a.IntLit(v)
		}
		return a.Float()
	case token.FloatLiteral:
		if v, err := strconv.ParseFloat(strings.ReplaceAll(text, textUnderscore, token.TextNone), numberBits); err == nil {
			return a.FloatLit(v)
		}
		return a.Float()
	case token.ConstantString:
		if v, ok := lexer.Unquote(text); ok {
			return a.StringLit(v)
		}
		return a.String(0)
	}
	return types.Type{}
}

func KeywordConstant(a *types.Arena, name string) (types.Type, bool) {
	name = lexer.TrimLeadingSeparator(name)
	switch {
	case strings.EqualFold(name, token.TextTrue):
		return a.True(), true
	case strings.EqualFold(name, token.TextFalse):
		return a.False(), true
	case strings.EqualFold(name, token.TextNull):
		return a.Null(), true
	case name == token.TextInf:
		return a.FloatLit(math.Inf(1)), true
	case name == token.TextNan:
		return a.FloatLit(math.NaN()), true
	}
	return types.Type{}, false
}

func (s *scanner) constFetch(fetch ast.ConstFetch) types.Type {
	text := fetch.Name().Span().Text(s.src)
	if t, ok := KeywordConstant(s.arena, text); ok {
		return t
	}
	r, ok := s.names.Lookup(fetch.Name().ID())
	switch {
	case !ok:
	case r.Fallback:
		return s.arena.FallbackConstant(r.Name)
	default:
		return s.arena.ClassConst(token.TextNone, r.Name)
	}
	return s.arena.ClassConst(token.TextNone, text)
}

func (s *scanner) source() Source {
	return Source{s.src, s.names, Enclosing{Self: s.scope.self, Parent: s.scope.parent, Kind: s.scope.kind}}
}

type Enclosing struct {
	Self   string
	Parent string
	Kind   symbols.ClassKind
}

type ClassRef struct {
	Name string
	Late types.Late
}

func ClassOf(e ast.Expr, src Source) (ClassRef, bool) {
	if fetch, ok := ast.As[ast.ConstFetch](e); ok {
		return ClassNamed(fetch.Name(), src)
	}
	if name, ok := ast.As[ast.Name](e); ok {
		return ClassNamed(name, src)
	}
	return ClassRef{}, false
}

func SelfNamed(e ast.Expr, src Source) (types.Late, bool) {
	r, ok := ClassOf(e, src)
	return r.Late, ok && src.In.Self != token.TextNone && strings.EqualFold(r.Name, src.In.Self) && (src.In.Kind != symbols.Trait || ClassKeyword(e, src.Text))
}

func ClassNamed(name ast.Name, src Source) (ClassRef, bool) {
	if r, ok := src.Names.Lookup(name.ID()); ok {
		return ClassRef{Name: r.Name}, true
	}
	in := src.In
	var buf [keyBuffer]byte
	switch string(token.AppendLowerASCII(buf[:0], name.Span().Text(src.Text))) {
	case token.TextSelf:
		return ClassRef{Name: in.Self}, in.Self != token.TextNone
	case token.TextStatic:
		return ClassRef{Name: in.Self, Late: types.Static}, in.Self != token.TextNone
	case token.TextParent:
		return ClassRef{Name: in.Parent}, in.Parent != token.TextNone
	}
	return ClassRef{}, false
}

func (s *scanner) classConstFetch(fetch ast.ClassConstFetch) types.Type {
	ref, ok := ClassOf(fetch.Class(), s.source())
	class := ref.Name
	if !ok {
		return types.Type{}
	}
	constant := fetch.Name().Span().Text(s.src)
	if strings.EqualFold(constant, token.TextClass) {
		return s.arena.ClassStringLit(class)
	}
	return s.arena.ClassConst(class, constant)
}

func (s *scanner) propertyFetch(fetch ast.PropertyFetch) types.Type {
	name := fetch.Name()
	if name.Kind() != ast.KindIdentifierExpr {
		return types.Type{}
	}
	var op types.Operator
	switch name.Span().Text(s.src) {
	case token.TextEnumValue:
		op = types.ValueOf
	case token.TextEnumName:
		op = types.CaseName
	default:
		return types.Type{}
	}
	object := s.valueType(fetch.Object())
	if object.IsNil() {
		return types.Type{}
	}
	return s.arena.Operator(op, object)
}

func (s *scanner) unary(u ast.Unary) types.Type {
	operand := s.valueType(u.Operand())
	switch u.Op() {
	case token.Minus:
		switch operand.Kind() {
		case types.KindIntLit:
			return s.arena.IntLit(-operand.IntValue())
		case types.KindFloatLit:
			return s.arena.FloatLit(-operand.FloatValue())
		}
	case token.Plus:
		if operand.Kind() == types.KindIntLit || operand.Kind() == types.KindFloatLit {
			return operand
		}
	case token.Bang:
		return s.arena.Bool()
	}
	return types.Type{}
}

func (s *scanner) binary(b ast.Binary) types.Type {
	switch b.Op() {
	case token.Dot:
		l, r := s.valueType(b.Left()), s.valueType(b.Right())
		if deferredValue(l) || deferredValue(r) {
			return s.arena.Operator(types.Concatenation, l, r)
		}
		return s.arena.Concat(l, r)
	case token.Plus, token.Minus:
		return s.sum(b.Op(), s.valueType(b.Left()), s.valueType(b.Right()))
	}
	return types.Type{}
}

func deferredValue(t types.Type) bool {
	return t.Kind() == types.KindClassConst || t.Kind() == types.KindOperator
}

func (s *scanner) sum(op token.Kind, l, r types.Type) types.Type {
	if l.Kind() == types.KindIntLit && r.Kind() == types.KindIntLit {
		if total, ok := intSum(op, l.IntValue(), r.IntValue()); ok {
			return s.arena.IntLit(total)
		}
	}
	x, okX := l.NumberValue()
	y, okY := r.NumberValue()
	switch {
	case !okX || !okY:
		return types.Type{}
	case op == token.Minus:
		return s.arena.FloatLit(x - y)
	}
	return s.arena.FloatLit(x + y)
}

func intSum(op token.Kind, x, y int64) (int64, bool) {
	if op == token.Minus {
		difference := x - y
		return difference, (x >= 0) == (y >= 0) || (difference >= 0) == (x >= 0)
	}
	total := x + y
	return total, (x >= 0) != (y >= 0) || (total >= 0) == (x >= 0)
}

func (s *scanner) array(arr ast.Array) types.Type {
	a := s.arena
	items := arr.Items()
	if items.Len() > maxShapeItems {
		return s.generalArray(items)
	}
	shape := make([]types.Type, 0, items.Len())
	next, list := int64(0), true
	for _, item := range items.All() {
		if item.IsNil() || item.Unpack() || item.ByRef() {
			return s.generalArray(items)
		}
		key := a.IntLit(next)
		if k := item.Key(); !k.IsNil() {
			key = a.CastKey(s.valueType(k))
			if key.IsNil() {
				return s.generalArray(items)
			}
		}
		if key.Kind() == types.KindIntLit {
			list = list && key.IntValue() == next
			next = max(next, key.IntValue()+1)
		} else {
			list = false
		}
		shape = append(shape, a.ShapeItem(key, s.orMixed(s.valueType(item.Value())), false))
	}
	return a.Shape(types.ShapeSpec{Items: shape, List: list && len(shape) > 0})
}

func (s *scanner) orMixed(t types.Type) types.Type {
	if t.IsNil() {
		return s.arena.Mixed(types.MixedAny)
	}
	return t
}

func (s *scanner) generalArray(items ast.Nodes[ast.ArrayItem]) types.Type {
	a := s.arena
	var key, value types.Type
	list, size := true, types.MaybeEmpty
	for _, item := range items.All() {
		if item.IsNil() {
			continue
		}
		if item.Unpack() {
			list = false
			key, value = a.Union(key, a.ArrayKey()), a.Union(value, a.Mixed(types.MixedAny))
			continue
		}
		size = types.NonEmptySize
		k := a.IntRange(types.Range{HasMin: true})
		if !item.Key().IsNil() {
			list = false
			if k = a.CastKey(s.valueType(item.Key())); k.IsNil() {
				k = a.ArrayKey()
			}
		}
		key, value = a.Union(key, k), a.Union(value, s.orMixed(s.valueType(item.Value())))
	}
	if list {
		return a.List(s.orMixed(value), size)
	}
	return a.Array(s.orMixed(key), s.orMixed(value), size)
}
