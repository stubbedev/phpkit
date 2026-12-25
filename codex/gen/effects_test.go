package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	effectsReflection = "testdata/effects.php"
	effectsMetadata   = "testdata/effects_metadata.php"
	effectsKinds      = "testdata/effects_kinds.php"
	effectsMap        = "testdata/effects_map.php"
	effectsStub       = "testdata/effects_stub.php"
	effectsGolden     = "testdata/effects.txt"
)

func readMapFixture(t *testing.T, path string) functionMap {
	t.Helper()
	signatures, err := evalFile(genfile.Files{path: []byte(readFixture(t, path))}, path)
	if err != nil {
		t.Fatal(err)
	}
	fm, overloaded := functionMap{}, map[string][]mapEntry{}
	if err := fm.add(path, signatures, overloaded); err != nil {
		t.Fatal(err)
	}
	fm.overload(overloaded)
	return fm
}

func TestSideEffectTags(t *testing.T) {
	files := genfile.Files{}
	for name, path := range map[string]string{functionMetadata: effectsMetadata, sideEffectsFile: effectsKinds, effectsReflection: effectsReflection} {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = src
	}
	purities, err := readPurity(files)
	if err != nil {
		t.Fatal(err)
	}
	fm := readMapFixture(t, effectsMap)
	fm.classify(purities)
	index := project.New(nil, target)
	cb := codex.New(index, target)
	f, err := scanInto(index, cb, effectsReflection, string(files[effectsReflection]))
	if err != nil {
		t.Fatal(err)
	}
	decls, err := readStubs(effectsStub, readFixture(t, effectsStub), target)
	if err != nil {
		t.Fatal(err)
	}
	stubs := map[string]*callable{}
	for _, d := range decls {
		stubs[d.fn.name] = d.fn
	}
	o := overlays{src: sources{fm: fm}, ranker: narrower{checker: types.NewChecker(cb), arena: types.NewArena()}, used: map[string]bool{}}
	var out strings.Builder
	for m := range f.Functions() {
		c := o.callable(m, m.Name(), stubs[m.Name()], token.TextNone)
		var p printer
		p.callable(token.TextNone, &c)
		out.WriteString(p.b.String())
	}
	golden.Check(t, effectsGolden, out.String())
}
