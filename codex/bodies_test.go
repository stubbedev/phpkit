package codex_test

import (
	"iter"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	bodiesSource = "testdata/bodies/calls.php"
	bodiesGolden = "testdata/bodies/calls.txt"
	lineBody     = "%s::%s"
	lineNames    = indent + "%s: %v"
	bodyWrites   = "writes"
	bodyCalls    = "calls"
	lambdaWrites = "lambda writes"
	lambdaCalls  = "lambda calls"
)

func TestBodiesListWhatTheyWriteAndCall(t *testing.T) {
	src, err := os.ReadFile(bodiesSource)
	if err != nil {
		t.Fatal(err)
	}
	var d description
	for c := range scan(t, bodiesSource, string(src)).Classes() {
		for m := range c.Members() {
			if m.Kind() != symbols.Method {
				continue
			}
			d.add(lineBody, c.Name(), m.Name())
			for _, list := range [...]struct {
				label string
				names iter.Seq[string]
			}{{bodyWrites, m.Writes()}, {bodyCalls, m.Calls()}, {lambdaWrites, m.LambdaWrites()}, {lambdaCalls, m.LambdaCalls()}} {
				d.add(lineNames, list.label, slices.Collect(list.names))
			}
		}
	}
	golden.Check(t, bodiesGolden, strings.Join(d, token.TextNewline)+token.TextNewline)
}
