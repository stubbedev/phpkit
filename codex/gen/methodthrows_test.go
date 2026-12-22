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

func scanBase(t *testing.T, path string) (base, *codex.Codebase) {
	t.Helper()
	index := project.New(nil, target)
	cb := codex.New(index, target)
	f, err := scanInto(index, cb, path, readFixture(t, path))
	if err != nil {
		t.Fatal(err)
	}
	return newBase(f), cb
}

func readStubFixture(t *testing.T, path string) []*decl {
	t.Helper()
	decls, err := readStubs(path, readFixture(t, path), target)
	if err != nil {
		t.Fatal(err)
	}
	return decls
}

func readStormFixture(t *testing.T, path string) (genfile.Files, stormMap) {
	t.Helper()
	m := stormMap{classes: map[string]string{}}
	for _, d := range readStubFixture(t, path) {
		m.classes[d.key] = path
	}
	return genfile.Files{path: []byte(readFixture(t, path))}, m
}

func TestResolveMethodThrows(t *testing.T) {
	b, _ := scanBase(t, methodThrowsReflection)
	stubs := readStubFixture(t, methodThrowsStub)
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
