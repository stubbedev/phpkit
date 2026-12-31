package codex_test

import (
	"fmt"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	sameBodyCases  = "samebodies.txt"
	sameBodyFile   = "same.php"
	sameBodySource = "<?php class C extends P { public $a; public $b; %s function run($x, $y) { %s } }"
	sameBodyBefore = "abstract function before($z); protected $c = 1;"
	sameBodyMethod = "run"
	everyFactFile  = "testdata/everyfact/body.php"
	errSameBody    = "%q does as %q: %t"
	errNoBody      = "%q has no method"
	errFactMissing = "the method in %s has no %s"
	errFactLeftOut = "a body does the same without its %s"
	bodiesGlob     = "testdata/bodies/*.php"
	lineBody       = "%s::%s"
	lineMoved      = "moved code reaches %v"
	lineNamed      = "moved code of %s names its own %v"
	lineNames      = indent + "%s: %v"
	bodyWrites     = "writes"
	bodyCalls      = "calls"
	lambdaWrites   = "lambda writes"
	lambdaCalls    = "lambda calls"
	lineUnnamed    = indent + "writes unnamed properties"
	bodyLends      = "lends"
	lineAsks       = indent + "asks values"
	lineUnset      = "unsets %q"
	lineFluent     = indent + "returns $this"
	lineGetter     = indent + "returns a property"
	lineChained    = indent + "returns $this if %v do"
	lineStored     = indent + "stores parameter %d in %s"
	linePassed     = indent + "passes parameter %d as argument %d of %s"
	parentCalls    = "parent calls"
	lineParent     = indent + "passes parameter %d as argument %d of parent::%s"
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

func bodyOf(t *testing.T, path, src string) codex.Member {
	t.Helper()
	for class := range scan(t, path, src).Classes() {
		for m := range class.Members(codex.Unnoted{}) {
			if m.Kind() == symbols.Method && m.Name() == sameBodyMethod {
				return m
			}
		}
	}
	t.Fatalf(errNoBody, src)
	return codex.Member{}
}

func TestBodiesThatDoTheSame(t *testing.T) {
	for _, c := range casefile.Fixed(t, sameBodyCases, 3) {
		one := bodyOf(t, sameBodyFile, fmt.Sprintf(sameBodySource, token.TextNone, c[0]))
		other := bodyOf(t, sameBodyFile, fmt.Sprintf(sameBodySource, sameBodyBefore, c[1]))
		if want := casefile.Bool(t, c[2]); one.DoesAs(other) != want || other.DoesAs(one) != want {
			t.Errorf(errSameBody, c[0], c[1], !want)
		}
	}
}

// TestNoFactOfABodyIsLeftOut fails for a kind of fact that is added and not compared.
func TestNoFactOfABodyIsLeftOut(t *testing.T) {
	src, err := os.ReadFile(everyFactFile)
	if err != nil {
		t.Fatal(err)
	}
	less, all := bodyOf(t, everyFactFile, string(src)), bodyOf(t, everyFactFile, string(src))
	if !less.DoesAs(all) {
		t.Errorf(errSameBody, everyFactFile, everyFactFile, false)
	}
	less.WithoutEach(func(fact string, held bool) {
		if !held {
			t.Errorf(errFactMissing, everyFactFile, fact)
		} else if less.DoesAs(all) {
			t.Errorf(errFactLeftOut, fact)
		}
	})
}

type anyone struct{}

func (anyone) ReadsBodies(*codex.File, codex.BodyPart) {}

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
			if m.Returned(anyone{}).This() {
				d.add(lineFluent)
			}
			if body.Flags()&codex.ReturnsProperty != 0 {
				d.add(lineGetter)
			}
			if chained := slices.Collect(m.Returned(anyone{}).Chain()); len(chained) > 0 {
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
