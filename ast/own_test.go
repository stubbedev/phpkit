package ast_test

import (
	"iter"
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	ownFixture   = "testdata/own/code.php"
	ownCases     = "own.txt"
	ownSeparator = ","
	ownNone      = "-"
	ownNoValue   = "none"
	errOwn       = "%s: %s, want %s"
	errOwnHas    = "%s: has returns %t and yields %t"
)

func listedTexts(src string, values iter.Seq[ast.Expr]) string {
	var texts []string
	for v := range values {
		text := ownNoValue
		if !v.IsNil() {
			text = v.Span().Text(src)
		}
		texts = append(texts, text)
	}
	if len(texts) == 0 {
		return ownNone
	}
	return strings.Join(texts, ownSeparator)
}

func returned(code ast.Node) iter.Seq[ast.Expr] {
	return func(yield func(ast.Expr) bool) {
		for r := range ast.Returns(code) {
			if !yield(r.Value()) {
				return
			}
		}
	}
}

func yielded(code ast.Node) iter.Seq[ast.Expr] {
	return func(yield func(ast.Expr) bool) {
		for y := range ast.Yields(code) {
			value := ast.Narrow[ast.YieldFrom](y).Operand
			if y.Kind() == ast.KindYield {
				value = ast.Narrow[ast.Yield](y).Value
			}
			if !yield(value()) {
				return
			}
		}
	}
}

func TestReturnsAndYieldsAreThoseOfTheCodeItself(t *testing.T) {
	data, err := os.ReadFile(ownFixture)
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	functions := map[string]ast.Node{}
	for s := range mustParse(t, src, token.Latest).Program().TopLevel() {
		if f, ok := ast.As[ast.FunctionDecl](s); ok {
			functions[f.Name().Span().Text(src)] = f.Node()
		}
	}
	for _, c := range casefile.Fixed(t, ownCases, 3) {
		code := functions[c[0]]
		if got := listedTexts(src, returned(code)); got != c[1] {
			t.Errorf(errOwn, c[0], got, c[1])
		}
		if got := listedTexts(src, yielded(code)); got != c[2] {
			t.Errorf(errOwn, c[0], got, c[2])
		}
		if returns, yields := ast.HasReturn(code), ast.HasYield(code); returns != (c[1] != ownNone) || yields != (c[2] != ownNone) {
			t.Errorf(errOwnHas, c[0], returns, yields)
		}
	}
}
