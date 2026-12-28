package undeclared

import (
	"bytes"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const errNoColon = "no colon stands before the return type at %d"

// blanker takes parts out of a source and leaves blanks in their place, so that what
// stays keeps its offsets.
type blanker struct {
	tb  testing.TB
	src []byte
}

// withoutTypes gives a source without its doc comments and the types it declares, and
// without the modifiers that need a type.
func withoutTypes(tb testing.TB) func(src string) string {
	return func(src string) string {
		tb.Helper()
		tree, err := parser.Parse(src, corpusPHP)
		if err != nil {
			tb.Fatal(err)
		}
		defer tree.Close()
		b := blanker{tb, []byte(src)}
		for doc := range tree.Docs() {
			b.blank(doc.Doc)
		}
		ast.Walk(tree.Program(), func(n ast.Node) bool {
			b.undeclare(n)
			return true
		})
		return string(b.src)
	}
}

func (b blanker) undeclare(n ast.Node) {
	switch n.Kind() {
	case ast.KindParam:
		p := ast.Narrow[ast.Param](n)
		b.blankType(p.Type())
		b.unrestrict(p.Modifiers())
	case ast.KindProperty:
		p := ast.Narrow[ast.Property](n)
		b.blankType(p.Type())
		b.unrestrict(p.Modifiers())
	case ast.KindClassDecl:
		for _, m := range ast.Narrow[ast.ClassDecl](n).Modifiers().All() {
			if m.Token() == token.Readonly {
				b.blank(m.Span())
			}
		}
	case ast.KindClassConst:
		b.blankType(ast.Narrow[ast.ClassConst](n).Type())
	case ast.KindFunctionDecl:
		b.blankReturn(ast.Narrow[ast.FunctionDecl](n).ReturnType())
	case ast.KindMethod:
		b.blankReturn(ast.Narrow[ast.Method](n).ReturnType())
	case ast.KindClosure:
		b.blankReturn(ast.Narrow[ast.Closure](n).ReturnType())
	case ast.KindArrowFunction:
		b.blankReturn(ast.Narrow[ast.ArrowFunction](n).ReturnType())
	}
}

func (b blanker) blank(s ast.Span) {
	for i := s.Start; i < s.End; i++ {
		if !token.IsLineBreak(b.src[i]) {
			b.src[i] = token.CharSpace
		}
	}
}

func (b blanker) blankType(t ast.Type) {
	if !t.IsNil() {
		b.blank(t.Span())
	}
}

func (b blanker) blankReturn(t ast.Type) {
	if t.IsNil() {
		return
	}
	colon := bytes.LastIndexByte(b.src[:t.Span().Start], token.CharColon)
	if colon < 0 {
		b.tb.Fatalf(errNoColon, t.Span().Start)
	}
	b.blank(ast.Span{Start: uint32(colon), End: t.Span().End})
}

// unrestrict takes out the modifiers that only a property with a type may have. The
// first of them becomes public where no other says that it is a property.
func (b blanker) unrestrict(modifiers ast.Nodes[ast.Modifier]) {
	var restricting []ast.Span
	stated := false
	for _, m := range modifiers.All() {
		switch m.Token() {
		case token.Readonly, token.PublicSet, token.ProtectedSet, token.PrivateSet:
			b.blank(m.Span())
			restricting = append(restricting, m.Span())
		default:
			stated = true
		}
	}
	if len(restricting) > 0 && !stated {
		copy(b.src[restricting[0].Start:], token.TextPublic)
	}
}
