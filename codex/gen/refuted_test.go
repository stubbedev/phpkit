package main

import (
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/types"
)

const (
	refutedStub   = "testdata/refuted.php"
	refutedGolden = "testdata/refuted.txt"
)

func TestRefutedParameters(t *testing.T) {
	index := project.New(nil, target)
	cb := codex.New(index, target)
	n := narrower{checker: types.NewChecker(cb), arena: types.NewArena()}
	decls := readStubFixture(t, refutedStub)
	for _, d := range decls {
		var described printer
		described.file([]*decl{d})
		f, err := scanInto(index, cb, d.key, described.b.String())
		if err != nil {
			t.Fatal(err)
		}
		n.refuted(d, f)
	}
	var p printer
	p.file(decls)
	golden.Check(t, refutedGolden, p.b.String())
}
