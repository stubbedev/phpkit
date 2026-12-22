package main

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
)

const (
	methodThrowsReflection = "testdata/methodthrows.php"
	methodThrowsStorm      = "testdata/methodthrows_storm.php"
	methodThrowsStub       = "testdata/methodthrows.stub"
	methodThrowsGolden     = "testdata/methodthrows.txt"
)

func readFixture(t *testing.T, path string) string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func scanBase(t *testing.T, path string) base {
	t.Helper()
	index := project.New(nil, target)
	f, err := scanInto(index, codex.New(index, target), path, readFixture(t, path))
	if err != nil {
		t.Fatal(err)
	}
	return newBase(f)
}

func readStormFixture(t *testing.T, path string) (genfile.Files, stormMap) {
	t.Helper()
	src := readFixture(t, path)
	decls, err := readStubs(path, src, target)
	if err != nil {
		t.Fatal(err)
	}
	m := stormMap{classes: map[string]string{}}
	for _, d := range decls {
		m.classes[d.key] = path
	}
	return genfile.Files{path: []byte(src)}, m
}

func TestResolveMethodThrows(t *testing.T) {
	b := scanBase(t, methodThrowsReflection)
	stubs, err := readStubs(methodThrowsStub, readFixture(t, methodThrowsStub), target)
	if err != nil {
		t.Fatal(err)
	}
	files, m := readStormFixture(t, methodThrowsStorm)
	methods, err := readStormMethods(files, m, b.classes)
	if err != nil {
		t.Fatal(err)
	}
	throws := resolveMethodThrows(b, stubClasses(stubs), methods[target], functionMap{})
	var out strings.Builder
	for _, key := range slices.Sorted(maps.Keys(throws)) {
		for _, tag := range throws[key] {
			out.WriteString(key + space + tag.String() + token.TextNewline)
		}
	}
	golden.Check(t, methodThrowsGolden, out.String())
}
