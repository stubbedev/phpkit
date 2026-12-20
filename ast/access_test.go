package ast_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	exprSpanningCases    = "expr_spanning.txt"
	exprNotSpanningCases = "expr_not_spanning.txt"
	exprSpanningSource   = "<?php\n$a = foo($b->c(), 1);\nfunction f() {}\n"
	errSpanning          = "%q: got %s"
)

func TestExprSpanning(t *testing.T) {
	file := mustParse(t, exprSpanningSource, token.Latest)
	span := func(text string) ast.Span {
		start := uint32(strings.Index(exprSpanningSource, text))
		return ast.Span{Start: start, End: start + uint32(len(text))}
	}
	for _, c := range casefile.Fixed(t, exprSpanningCases, 2) {
		text, want := c[0], kindNamed(t, c[1])
		got := ast.ExprSpanning(file.Program().Node(), span(text))
		if got.IsNil() || got.Span() != span(text) || got.Kind() != want {
			t.Errorf(errSpanning, text, got.Kind())
		}
	}
	for _, text := range casefile.Strings(t, exprNotSpanningCases) {
		if got := ast.ExprSpanning(file.Program().Node(), span(text)); !got.IsNil() {
			t.Errorf(errSpanning, text, got.Kind())
		}
	}
}
