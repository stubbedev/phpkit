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

func TestResolveMethodThrows(t *testing.T) {
	read := func(path string) string {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}
	reflection := read(methodThrowsReflection)
	index := project.New(nil, target)
	f, err := scanInto(index, codex.New(index, target), methodThrowsReflection, reflection)
	if err != nil {
		t.Fatal(err)
	}
	b := newBase(f)
	stubs, err := readStubs(methodThrowsStub, read(methodThrowsStub), target)
	if err != nil {
		t.Fatal(err)
	}
	storm := read(methodThrowsStorm)
	decls, err := readStubs(methodThrowsStorm, storm, target)
	if err != nil {
		t.Fatal(err)
	}
	m := stormMap{classes: map[string]string{}}
	for _, d := range decls {
		m.classes[d.key] = methodThrowsStorm
	}
	methods, err := readStormMethods(genfile.Files{methodThrowsStorm: []byte(storm)}, m, b.classes)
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
