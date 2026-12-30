package cursor_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	aroundCases = "around.txt"
	valueCases  = "values.txt"
	errTexts    = "%s: %q, want %q"
)

func TestAround(t *testing.T) {
	for _, c := range casefile.Read(t, aroundCases) {
		tree, src, off := cursorTree(t, c[0])
		var got []string
		for i, at := range cursor.Around(tree, src, off) {
			if i > 0 || at != (ast.Span{End: uint32(len(src))}) {
				got = append(got, at.Text(src))
			}
		}
		got = slices.DeleteFunc(got, func(text string) bool { return strings.HasPrefix(text, token.TextOpenTag) })
		if !slices.Equal(got, c[1:]) {
			t.Errorf(errTexts, c[0], got, c[1:])
		}
	}
}

func TestValues(t *testing.T) {
	for _, c := range casefile.Read(t, valueCases) {
		tree, src, off := cursorTree(t, c[0])
		var got []string
		for _, e := range cursor.Values(tree, src, ast.Span{Start: off, End: off}) {
			got = append(got, e.Span().Text(src))
		}
		if !slices.Equal(got, c[1:]) {
			t.Errorf(errTexts, c[0], got, c[1:])
		}
	}
}
