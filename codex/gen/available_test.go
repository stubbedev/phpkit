package main

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	availableInput   = "testdata/available.php"
	availableGolden  = "testdata/available.txt"
	uncallableInput  = "testdata/uncallable.php"
	uncallableGolden = "testdata/uncallable.txt"
)

func TestReadStubsHonoursRemoved(t *testing.T) {
	src, err := os.ReadFile(availableInput)
	if err != nil {
		t.Fatal(err)
	}
	decls, err := readStubs(availableInput, string(src), target)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range decls {
		b.WriteString(d.key + token.TextNewline)
		if d.class == nil {
			continue
		}
		for _, m := range d.class.methods {
			b.WriteString(d.key + token.TextDoubleColon + m.name + token.TextNewline)
		}
	}
	golden.Check(t, availableGolden, b.String())
}

func TestAbstractMethodsOfConcreteClassesAreUncallable(t *testing.T) {
	src, err := os.ReadFile(uncallableInput)
	if err != nil {
		t.Fatal(err)
	}
	decls, err := readStubs(uncallableInput, string(src), target)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range decls {
		rendered := render([]*decl{d})
		for _, group := range slices.Sorted(maps.Keys(rendered)) {
			b.WriteString(rendered[group])
			if _, err := scanRendered(d.key, uncallableInput, rendered[group]); err != nil {
				t.Error(err)
			}
		}
	}
	golden.Check(t, uncallableGolden, b.String())
}
