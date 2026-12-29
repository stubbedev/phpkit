package ast_test

import (
	"math/bits"
	"os"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

const (
	errCovering    = "Covering(%q) visits the nodes %v, want %v"
	errFirstEnding = "firstEnding(%d, %d) = %d, %v, want %d"
	errLooked      = "firstEnding(%d, %d) looks at %d items, want at most %d"
	manyItems      = 1000
	leftOutEach    = 7
)

func TestCoveringVisitsWhatASpanLiesIn(t *testing.T) {
	src, err := os.ReadFile(syntaxFixture)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{string(src), badSource} {
		file := mustParse(t, source, token.Latest)
		ast.Walk(file.Program(), func(inner ast.Node) bool {
			at := inner.Span()
			if at.Start == at.End {
				return true
			}
			var want, got []ast.NodeID
			ast.Walk(file.Program(), func(n ast.Node) bool {
				if !n.Span().Covers(at) {
					return false
				}
				want = append(want, n.ID())
				return true
			})
			ast.Covering(file, at, func(n ast.Node) bool {
				got = append(got, n.ID())
				return true
			})
			if !slices.Equal(got, want) {
				t.Errorf(errCovering, at.Text(source), got, want)
			}
			return true
		})
	}
}

func TestFirstEndingLooksAtFewItems(t *testing.T) {
	for at := range uint32(manyItems) {
		looked := 0
		got, ok := ast.FirstEnding(manyItems, at, func(i int) (uint32, bool) {
			looked++
			return uint32(i), true
		})
		if !ok || got != int(at) {
			t.Errorf(errFirstEnding, manyItems, at, got, ok, at)
		}
		if most := bits.Len(manyItems) + 1; looked > most {
			t.Errorf(errLooked, manyItems, at, looked, most)
		}
	}
}

func TestFirstEndingPassesItemsLeftOut(t *testing.T) {
	there := func(i int) bool { return i%leftOutEach == 1 }
	for at := range uint32(manyItems) {
		want := int(at)
		for want < manyItems && !there(want) {
			want++
		}
		got, ok := ast.FirstEnding(manyItems, at, func(i int) (uint32, bool) { return uint32(i), there(i) })
		if ok != (want < manyItems) || got != want {
			t.Errorf(errFirstEnding, manyItems, at, got, ok, want)
		}
	}
}
