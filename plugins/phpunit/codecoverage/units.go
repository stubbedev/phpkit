package codecoverage

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
)

const (
	textReference    = string(rune(token.CharAmpersand))
	textNullable     = string(rune(token.CharQuestion))
	textUnion        = string(rune(token.CharVerticalBar))
	textIntersection = string(rune(token.CharAmpersand))
	textBetween      = ", "
	textReturns      = ": "
	textAfterType    = " "
	relativeName     = token.TextNamespace + token.TextNamespaceSeparator
)

// UnitKind is what php-code-coverage takes a class for.
type UnitKind uint8

const (
	// ClassUnit is a class with a name or an enum.
	ClassUnit UnitKind = iota
	TraitUnit
)

// Visibility is who may call a method.
type Visibility uint8

const (
	Public Visibility = iota
	Protected
	Private
)

var visibilityTexts = [...]string{Public: token.TextPublic, Protected: token.TextProtected, Private: token.TextPrivate}

func (v Visibility) String() string { return visibilityTexts[v] }

// Callable is a method, or a function with its full name. It begins on the line of its name.
type Callable struct {
	Name       string
	Signature  string
	Start, End uint32
	// Complexity is the number of ways through the body when each decision is taken by itself, and
	// none where there is no body.
	Complexity int
	Visibility Visibility
}

// Unit is a class with its full name.
type Unit struct {
	Name, Namespace string
	Start           uint32
	Kind            UnitKind
	Methods         []Callable
}

// Units are what php-code-coverage counts by: the classes and then the traits of a file, and its
// functions. What is declared again under the same name is there once, as it is declared last.
type Units struct {
	Classes   []Unit
	Functions []Callable
}

type unitReader struct {
	src      string
	starts   ast.Lines
	resolved *names.Table
	traits   []Unit
	Units
}

// Declared gives the units of a file.
func Declared(tree *ast.File, src string) Units {
	r := &unitReader{src: src, starts: ast.NewLines(src), resolved: names.Resolve(tree, src)}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		r.read(n)
		return true
	})
	for i := range r.traits {
		r.Classes = put(r.Classes, r.traits[i], unitName)
	}
	return r.Units
}

func unitName(u *Unit) string { return u.Name }

func callableName(c *Callable) string { return c.Name }

func put[T any](list []T, one T, name func(*T) string) []T {
	for i := range list {
		if name(&list[i]) == name(&one) {
			list[i] = one
			return list
		}
	}
	return append(list, one)
}

func (r *unitReader) read(n ast.Node) {
	switch n.Kind() {
	case ast.KindClassDecl:
		if class := ast.Narrow[ast.ClassDecl](n); !class.Name().IsNil() {
			r.Classes = put(r.Classes, r.unit(ClassUnit, class.Name(), class.Members()), unitName)
		}
	case ast.KindEnumDecl:
		enum := ast.Narrow[ast.EnumDecl](n)
		r.Classes = put(r.Classes, r.unit(ClassUnit, enum.Name(), enum.Members()), unitName)
	case ast.KindTraitDecl:
		trait := ast.Narrow[ast.TraitDecl](n)
		r.traits = put(r.traits, r.unit(TraitUnit, trait.Name(), trait.Members()), unitName)
	case ast.KindFunctionDecl:
		fn := ast.Narrow[ast.FunctionDecl](n)
		c := r.callable(n, fn.Name(), fn.Body())
		c.Signature = r.signature(fn.ByRef(), fn.Name(), fn.Params(), fn.ReturnType(), r.fullName)
		c.Name, _ = r.declared(fn.Name())
		r.Functions = put(r.Functions, c, callableName)
	}
}

func (r *unitReader) line(offset uint32) uint32 {
	line, _ := r.starts.Position(min(offset, uint32(len(r.src))))
	return uint32(line) + 1
}

func (r *unitReader) declared(name ast.Identifier) (full, namespace string) {
	text := name.Span().Text(r.src)
	resolved, _ := r.resolved.Lookup(name.ID())
	namespace, _ = strings.CutSuffix(strings.TrimSuffix(resolved.Name, text), token.TextNamespaceSeparator)
	return resolved.Name, namespace
}

func (r *unitReader) unit(kind UnitKind, name ast.Identifier, members ast.Nodes[ast.Member]) Unit {
	u := Unit{Kind: kind, Start: r.line(name.Span().Start)}
	u.Name, u.Namespace = r.declared(name)
	for _, member := range members.All() {
		m, is := ast.As[ast.Method](member)
		if !is {
			continue
		}
		c := r.callable(m.Node(), m.Name(), m.Body())
		c.Signature = r.signature(m.ByRef(), m.Name(), m.Params(), m.ReturnType(), r.writtenName)
		c.Visibility = visibilityOf(m.Modifiers())
		u.Methods = put(u.Methods, c, callableName)
	}
	return u
}

func (r *unitReader) callable(n ast.Node, name ast.Identifier, body ast.Block) Callable {
	return Callable{
		Name: name.Span().Text(r.src), Start: r.line(name.Span().Start), End: r.line(n.Span().End), Complexity: complexityOf(body),
	}
}

func visibilityOf(modifiers ast.Nodes[ast.Modifier]) Visibility {
	for _, m := range modifiers.All() {
		switch m.Token() {
		case token.Private:
			return Private
		case token.Protected:
			return Protected
		}
	}
	return Public
}

func complexityOf(body ast.Block) int {
	if body.IsNil() {
		return 0
	}
	ways := 1
	ast.Walk(body, func(n ast.Node) bool {
		if decides(n) {
			ways++
		}
		return true
	})
	return ways
}

func decides(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindCase, ast.KindCatch, ast.KindElseIf, ast.KindFor, ast.KindForeach, ast.KindIf, ast.KindMatchArm, ast.KindTernary, ast.KindWhile:
		return true
	case ast.KindBinary:
		switch ast.Narrow[ast.Binary](n).Op() {
		case token.BooleanAnd, token.BooleanOr, token.And, token.Or:
			return true
		}
	}
	return false
}

// typeName is a name in a type, and what php-parser writes before it within a union.
type typeName struct{ before, text string }

func (r *unitReader) signature(byRef bool, name ast.Identifier, params ast.Nodes[ast.Param], returns ast.Type, of func(ast.Name) typeName) string {
	var b strings.Builder
	if byRef {
		b.WriteString(textReference)
	}
	b.WriteString(name.Span().Text(r.src))
	b.WriteString(token.TextLeftParen)
	for i, param := range params.All() {
		if i > 0 {
			b.WriteString(textBetween)
		}
		if is := param.Type(); !is.IsNil() {
			writeType(&b, is, of)
			b.WriteString(textAfterType)
		}
		b.WriteString(param.Var().Span().Text(r.src))
	}
	b.WriteString(token.TextRightParen)
	if !returns.IsNil() {
		b.WriteString(textReturns)
		writeType(&b, returns, of)
	}
	return b.String()
}

func writeType(b *strings.Builder, is ast.Type, of func(ast.Name) typeName) {
	switch is.Kind() {
	case ast.KindNullableType:
		b.WriteString(textNullable)
		writeType(b, ast.Narrow[ast.NullableType](is).Inner(), of)
	case ast.KindUnionType:
		writeTypes(b, ast.Narrow[ast.UnionType](is).Types(), textUnion, of)
	case ast.KindIntersectionType:
		writeTypes(b, ast.Narrow[ast.IntersectionType](is).Types(), textIntersection, of)
	default:
		b.WriteString(of(ast.Narrow[ast.NamedType](is).Name()).text)
	}
}

func writeTypes(b *strings.Builder, list ast.Nodes[ast.Type], between string, of func(ast.Name) typeName) {
	for i, is := range list.All() {
		if i > 0 {
			b.WriteString(between)
		}
		if is.Kind() == ast.KindIntersectionType {
			b.WriteString(token.TextLeftParen)
			writeType(b, is, of)
			b.WriteString(token.TextRightParen)
			continue
		}
		name := of(ast.Narrow[ast.NamedType](is).Name())
		b.WriteString(name.before)
		b.WriteString(name.text)
	}
}

// fullName gives a name as the signature of a function has it.
func (r *unitReader) fullName(name ast.Name) typeName {
	if resolved, ok := r.resolved.Lookup(name.ID()); ok {
		return typeName{token.TextNamespaceSeparator, resolved.Name}
	}
	return r.reserved(name)
}

// writtenName gives a name as the signature of a method has it, which php-code-coverage reads before
// names are resolved.
func (r *unitReader) writtenName(name ast.Name) typeName {
	text := name.Span().Text(r.src)
	switch name.Token() {
	case token.NameFullyQualified:
		return typeName{token.TextNamespaceSeparator, text[len(token.TextNamespaceSeparator):]}
	case token.NameRelative:
		return typeName{relativeName, text[len(relativeName):]}
	}
	if _, class := r.resolved.Lookup(name.ID()); class {
		return typeName{text: text}
	}
	return r.reserved(name)
}

func (r *unitReader) reserved(name ast.Name) typeName {
	text := name.Span().Text(r.src)
	if token.EqualFoldASCII(text, token.TextSelf) || token.EqualFoldASCII(text, token.TextParent) {
		return typeName{text: text}
	}
	return typeName{text: token.ToLowerASCII(text)}
}
