package ast_test

import (
	"testing"

	phpast "github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	returnedArrayCases = "returned_arrays.txt"
	stringValueCases   = "string_values.txt"
	returnArrayPrefix  = "<?php\nreturn ["
	returnArraySuffix  = "];\n"
	errItems           = "%q: %d items, want %d"
	errStringValue     = "%s: got %q, %v; want %q, %v"
)

func TestReturnedArray(t *testing.T) {
	for _, c := range casefile.Fixed(t, returnedArrayCases, 2) {
		src, items := c[0], casefile.Int(t, c[1])
		array, ok := mustParse(t, src, token.Latest).ReturnedArray()
		got := -1
		if ok {
			got = array.Items().Len()
		}
		if got != items {
			t.Errorf(errItems, src, got, items)
		}
	}
}

func TestStringValue(t *testing.T) {
	for _, c := range casefile.Fixed(t, stringValueCases, 3) {
		expr, want, wantOK := c[0], c[1], casefile.Bool(t, c[2])
		src := returnArrayPrefix + expr + returnArraySuffix
		array, _ := mustParse(t, src, token.Latest).ReturnedArray()
		got, ok := phpast.StringValue(array.Items().At(0).Value(), src)
		if got != want || ok != wantOK {
			t.Errorf(errStringValue, expr, got, ok, want, wantOK)
		}
	}
}
