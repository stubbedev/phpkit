package main

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	membersReflection = "testdata/members.php"
	membersStorm      = "testdata/members_storm.php"
	membersGolden     = "testdata/members.txt"
	methodsReflection = "testdata/methods.php"
	methodsStorm      = "testdata/methods_storm.php"
	methodsStub       = "testdata/methods.stub"
	methodsMap        = "testdata/methods_map.php"
	methodsGolden     = "testdata/methods.txt"
	extensionsFixture = "testdata/extensions.php"
	extensionsGolden  = "testdata/extensions.txt"
	fixtureExtension  = "amqp/"
)

func TestMissingMembers(t *testing.T) {
	b, _ := scanBase(t, membersReflection)
	files, m := readStormFixture(t, membersStorm)
	var out strings.Builder
	for v := token.PHP74; v <= target; v++ {
		decls, err := missingMembers(files, m, b, nil, v)
		if err != nil {
			t.Fatal(err)
		}
		var p printer
		p.file(decls)
		out.WriteString(v.String() + token.TextNewline + p.b.String())
	}
	golden.Check(t, membersGolden, out.String())
}

func TestAddedMethods(t *testing.T) {
	b, cb := scanBase(t, methodsReflection)
	files, m := readStormFixture(t, methodsStorm)
	signatures := readMapFixture(t, methodsMap)
	in := inputs{fms: &functionMaps{}, stubs: readStubFixture(t, methodsStub)}
	for v := token.PHP74; v <= target; v++ {
		added, err := missingMembers(files, m, b, in.stubs, v)
		if err != nil {
			t.Fatal(err)
		}
		in.fms[v], in.added[v] = signatures, added
	}
	overlays, err := buildVersioned(b, m, in, narrower{checker: types.NewChecker(cb), arena: types.NewArena()}, &report{})
	if err != nil {
		t.Fatal(err)
	}
	rendered := overlays.files()
	var out strings.Builder
	for _, group := range slices.Sorted(maps.Keys(rendered)) {
		out.WriteString(group + token.TextNewline + rendered[group])
	}
	golden.Check(t, methodsGolden, out.String())
}

func TestExtensionMembersByVersion(t *testing.T) {
	files := genfile.Files{fixtureExtension + filepath.Base(extensionsFixture): []byte(readFixture(t, extensionsFixture))}
	e, err := readExtensions(files, newPresence())
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	print := func(title string, decls []*decl) string {
		var p printer
		p.file(decls)
		out.WriteString(title + token.TextNewline + p.b.String())
		return p.b.String()
	}
	lasting, _, err := scan(extensionsFixture, print(extensionsGolden, e.lasting()))
	if err != nil {
		t.Fatal(err)
	}
	b := newBase(lasting)
	for v := token.PHP74; v <= target; v++ {
		print(v.String(), e.added(b, v))
	}
	golden.Check(t, extensionsGolden, out.String())
}
