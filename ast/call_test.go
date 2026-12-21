package ast_test

import (
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	argFindCases  = "arg_find.txt"
	argFindPrefix = "<?php\nf("
	argFindSuffix = ");\n"
	errArgFind    = "f(%s).Find(%d, %q): got %q, %v; want %q, %v"
)

func TestArgListFind(t *testing.T) {
	for _, c := range casefile.Fixed(t, argFindCases, 5) {
		args, position, name, want, wantOK := c[0], casefile.Int(t, c[1]), c[2], c[3], casefile.Bool(t, c[4])
		src := argFindPrefix + args + argFindSuffix
		var call ast.Call
		ast.Walk(mustParse(t, src, token.Latest).Program().Node(), func(n ast.Node) bool {
			if found, ok := ast.As[ast.Call](n); ok {
				call = found
			}
			return true
		})
		e, ok := call.Args().Find(position, name, src)
		got := token.TextNone
		if ok {
			got = e.Span().Text(src)
		}
		if got != want || ok != wantOK {
			t.Errorf(errArgFind, args, position, name, got, ok, want, wantOK)
		}
	}
}
