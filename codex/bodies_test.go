package codex_test

import (
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	bodiesGlob   = "testdata/bodies/*.php"
	lineBody     = "%s::%s"
	lineMoved    = "moved code reaches %v"
	lineNamed    = "moved code of %s names its own %v"
	lineNames    = indent + "%s: %v"
	bodyWrites   = "writes"
	bodyCalls    = "calls"
	lambdaWrites = "lambda writes"
	lambdaCalls  = "lambda calls"
	lineUnnamed  = indent + "writes unnamed properties"
	bodyLends    = "lends"
	lineAsks     = indent + "asks values"
	lineUnset    = "unsets %q"
	lineFluent   = indent + "returns $this"
	lineGetter   = indent + "returns a property"
	lineChained  = indent + "returns $this if %v do"
	lineStored   = indent + "stores parameter %d in %s"
	linePassed   = indent + "passes parameter %d as argument %d of %s"
	parentCalls  = "parent calls"
	lineParent   = indent + "passes parameter %d as argument %d of parent::%s"
)

func TestBodies(t *testing.T) {
	sources, err := filepath.Glob(bodiesGlob)
	if err != nil || len(sources) == 0 {
		t.Fatalf(errGlob, bodiesGlob)
	}
	for _, path := range sources {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		golden.Check(t, strings.TrimSuffix(path, token.TextSourceExtension)+goldenExt, codextest.SlashPaths(strings.Join(describeBodies(scan(t, path, string(src))), token.TextNewline)+token.TextNewline, path))
	}
}

type anyone struct{}

func (anyone) ReadsBodies(*codex.File) {}

func describeBodies(f *codex.File) description {
	var d description
	if moved := slices.Collect(f.MovedNames()); len(moved) > 0 {
		d.add(lineMoved, moved)
	}
	if unset := slices.Collect(f.UnsetNames()); len(unset) > 0 {
		d.add(lineUnset, unset)
	}
	for c := range f.Classes() {
		var named []string
		for m := range c.Members(codex.Unnoted{}) {
			if m.Stated()&codex.NamedByMoved != 0 {
				named = append(named, m.Name())
			}
		}
		if len(named) > 0 {
			d.add(lineNamed, c.Name(), named)
		}
		for m := range c.Members(codex.Unnoted{}) {
			if m.Kind() != symbols.Method {
				continue
			}
			d.add(lineBody, c.Name(), m.Name())
			body := m.Body(anyone{})
			for _, list := range [...]struct {
				label string
				names iter.Seq[string]
			}{{bodyWrites, body.Writes()}, {bodyCalls, body.Calls()}, {lambdaWrites, body.LambdaWrites()}, {lambdaCalls, body.LambdaCalls()}, {parentCalls, body.ParentCalls()}, {bodyLends, body.Lends()}} {
				d.add(lineNames, list.label, slices.Collect(list.names))
			}
			if body.Flags()&codex.WritesUnnamed != 0 {
				d.add(lineUnnamed)
			}
			if body.Flags()&codex.AsksValues != 0 {
				d.add(lineAsks)
			}
			if body.Flags()&codex.ReturnsThis != 0 {
				d.add(lineFluent)
			}
			if body.Flags()&codex.ReturnsProperty != 0 {
				d.add(lineGetter)
			}
			if chained := slices.Collect(body.ReturnedChain()); len(chained) > 0 {
				d.add(lineChained, chained)
			}
			for stored := range body.Stores() {
				d.add(lineStored, stored.Param, stored.Property)
			}
			for passed := range body.Passes() {
				d.add(linePassed, passed.Param, passed.Arg, passed.Method)
			}
			for passed := range body.ParentPasses() {
				d.add(lineParent, passed.Param, passed.Arg, passed.Method)
			}
		}
	}
	return d
}
