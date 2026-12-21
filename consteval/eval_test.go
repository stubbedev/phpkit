package consteval_test

import (
	"testing"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/constevaltest"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	unknown         = "unknown"
	returnedCases   = "returned.txt"
	lookupCases     = "lookups.txt"
	sourcePrefix    = token.TextOpenTag + " "
	lookupSource    = sourcePrefix + `return ['a' => 'x', 3 => 'y'];`
	errReturned     = "%s\n got %s\nwant %s"
	errNotEvaluated = "not evaluated"
	errLookup       = "Lookup(%q) = %s, want %s"
	errPartsShared  = "%s: changing the parts Parts returned changed the value\n got %s\nwant %s"
)

func returnedValue(t *testing.T, src string) (consteval.Value, bool) {
	t.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	return consteval.Returned(tree, src, names.Resolve(tree, src))
}

func returned(t *testing.T, src string) string {
	t.Helper()
	v, ok := returnedValue(t, src)
	if !ok {
		return unknown
	}
	return constevaltest.Show(v)
}

func TestReturned(t *testing.T) {
	for _, c := range casefile.Fixed(t, returnedCases, 2) {
		src, want := c[0], c[1]
		if got := returned(t, sourcePrefix+src); got != want {
			t.Errorf(errReturned, src, got, want)
		}
	}
}

func TestLookup(t *testing.T) {
	tree, err := parser.Parse(lookupSource, token.Latest)
	tree = treetest.Keep(t, tree, err)
	v, ok := consteval.Returned(tree, lookupSource, names.Resolve(tree, lookupSource))
	if !ok {
		t.Fatal(errNotEvaluated)
	}
	for _, c := range casefile.Fixed(t, lookupCases, 2) {
		key, want := c[0], c[1]
		got := unknown
		if item, ok := v.Lookup(key); ok {
			got = constevaltest.Show(item)
		}
		if got != want {
			t.Errorf(errLookup, key, got, want)
		}
	}
}

func TestPartsAreTheCallersOwn(t *testing.T) {
	for _, c := range casefile.Fixed(t, returnedCases, 2) {
		src := c[0]
		v, ok := returnedValue(t, sourcePrefix+src)
		parts, hasParts := v.Parts()
		if !ok || !hasParts {
			continue
		}
		want := constevaltest.Show(v)
		for i := range parts {
			parts[i].Text += parts[i].Text
		}
		if got := constevaltest.Show(v); got != want {
			t.Errorf(errPartsShared, src, got, want)
		}
	}
}
