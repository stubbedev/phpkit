package project_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	supplyDir        = "supply"
	supplyRealDir    = "supply_real"
	supplyTemplate   = "supply_factory.tmpl"
	supplyGolden     = "supply.txt"
	supplySuffix     = "Factory"
	supplyPath       = "generated/%s.php"
	dogFile          = "Zoo/Dog.php"
	dogFactoryFile   = "Zoo/DogFactory.php"
	dogFactory       = `Zoo\DogFactory`
	catFactory       = `Zoo\CatFactory`
	lineSupplyStep   = "%s:"
	lineSupplyLookup = "  %s class=%s classes=%s table=%t supplied=%t"
	stepStart        = "at the start"
	stepSupplied     = "with the source"
	stepDeclared     = "after declaring Zoo\\DogFactory"
	stepUndeclared   = "after removing it"
	stepBaseGone     = "after removing Zoo\\Dog"
	stepUnsupplied   = "without the source"

	supplyFailingDir    = "supply_failing"
	supplyFailingGolden = "supply_failing.txt"
	brokenClass         = `Zoo\Broken`
	elsewhereClass      = `Zoo\Elsewhere`
	bindingClass        = `Zoo\Binding`
	ownBindingClass     = `Zoo\OwnBinding`
	lineSupplyFailure   = "%s class=%s"
	errNotSupplied      = "%s is not supplied"
	errSupplyReads      = "%s was read %d times, want %d"
)

func TestSuppliedClasses(t *testing.T) {
	template, err := os.ReadFile(filepath.Join(testdata, supplyTemplate))
	if err != nil {
		t.Fatal(err)
	}
	x := project.New(nil, token.Latest)
	if err := x.Parse(rooted(load(t, supplyDir)), abs(dogFile)); err != nil {
		t.Fatal(err)
	}
	source := func(name string) (string, string, bool) {
		base, ok := strings.CutSuffix(name, supplySuffix)
		if !ok {
			return token.TextNone, token.TextNone, false
		}
		if _, ok := x.Class(base); !ok {
			return token.TextNone, token.TextNone, false
		}
		short := name[strings.LastIndexByte(name, token.CharBackslash)+1:]
		return abs(fmt.Sprintf(supplyPath, short))[0], fmt.Sprintf(string(template), short, base), true
	}
	var lines []string
	describe := func(step string) {
		lines = append(lines, fmt.Sprintf(lineSupplyStep, step))
		for _, name := range [...]string{dogFactory, catFactory} {
			d, ok := x.Class(name)
			var all []string
			for _, c := range x.Classes(name) {
				all = append(all, pathOf(c.Path, true))
			}
			_, table := x.Table(d.Path)
			_, supplied := x.Supplied(d.Path)
			lines = append(lines, fmt.Sprintf(lineSupplyLookup, name, pathOf(d.Path, ok), strings.Join(all, orderSeparator), ok && table, supplied))
		}
	}
	describe(stepStart)
	x.SupplyClasses(source, nil)
	describe(stepSupplied)
	if err := x.Parse(rooted(load(t, supplyRealDir)), abs(dogFactoryFile)); err != nil {
		t.Fatal(err)
	}
	describe(stepDeclared)
	x.Remove(abs(dogFactoryFile)[0])
	describe(stepUndeclared)
	x.Remove(abs(dogFile)[0])
	describe(stepBaseGone)
	if err := x.Parse(rooted(load(t, supplyDir)), abs(dogFile)); err != nil {
		t.Fatal(err)
	}
	x.SupplyClasses(nil, nil)
	describe(stepUnsupplied)
	golden.Check(t, filepath.Join(testdata, supplyGolden), strings.Join(lines, token.TextNewline)+token.TextNewline)
}

func TestSuppliedClassFailures(t *testing.T) {
	x := project.New(nil, token.Latest)
	x.SupplyClasses(func(name string) (string, string, bool) {
		path := filepath.Join(testdata, supplyFailingDir, name[strings.LastIndexByte(name, token.CharBackslash)+1:]+token.TextSourceExtension)
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return filepath.ToSlash(path), string(src), true
	}, nil)
	var lines []string
	for _, name := range [...]string{brokenClass, elsewhereClass, bindingClass, ownBindingClass} {
		d, ok := x.Class(name)
		lines = append(lines, fmt.Sprintf(lineSupplyFailure, name, pathOf(d.Path, ok)))
	}
	lines = append(lines, x.SupplyErrors().Error())
	golden.Check(t, filepath.Join(testdata, supplyFailingGolden), strings.Join(lines, token.TextNewline)+token.TextNewline)
}

type suppliedPath string

func (p suppliedPath) Path() string { return string(p) }

func TestSuppliedFileIsReadOncePerSource(t *testing.T) {
	path := filepath.Join(testdata, supplyRealDir, filepath.FromSlash(dogFactoryFile))
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src, reads := string(content), 0
	x := project.New(nil, token.Latest)
	x.SupplyClasses(func(string) (string, string, bool) { return path, src, true }, func(path, _ string, _ *ast.File, _ *names.Table, _ *symbols.Table) project.SuppliedFile {
		reads++
		return suppliedPath(path)
	})
	ask := func(want int) {
		t.Helper()
		if err := x.Parse(rooted(load(t, supplyDir)), abs(dogFile)); err != nil {
			t.Fatal(err)
		}
		if _, ok := x.Class(dogFactory); !ok {
			t.Fatalf(errNotSupplied, dogFactory)
		}
		if f, ok := x.SuppliedFile(path); !ok || f.Path() != path {
			t.Errorf(errNotSupplied, path)
		}
		if reads != want {
			t.Errorf(errSupplyReads, path, reads, want)
		}
	}
	ask(1)
	ask(1)
	src += token.TextNewline
	ask(2)
}
