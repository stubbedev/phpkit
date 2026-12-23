package types_test

import (
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	paddingCases  = 70
	manyShapes    = 2048
	classes       = 128
	linearGrowth  = 3
	errGrown      = "adding a class to a union of %d compared %d classes, to one of %d compared %d"
	errManyShapes = "%s joined with %s: got %s beside many atoms, want %s"
	errGrowth     = "joining %d shapes compared %d classes, joining %d compared %d"
)

type countingHierarchy struct {
	hierarchy
	compared int
}

func (h *countingHierarchy) Extends(class, ancestor string) bool {
	h.compared++
	return class == ancestor
}

func comparedJoining(shapes int) int {
	h := &countingHierarchy{}
	a := types.NewArena()
	a.NormalizeAgainst(h)
	joined := make([]types.Type, shapes)
	for i := range joined {
		x, y := i/classes, i%classes
		joined[i] = a.Shape(types.ShapeSpec{Items: []types.Type{
			a.ShapeItem(a.IntLit(0), a.Named(strconv.Itoa(x), types.Exact), false),
			a.ShapeItem(a.IntLit(1), a.Named(strconv.Itoa(y), types.Exact), false),
			a.ShapeItem(a.IntLit(2), a.Named(strconv.Itoa((x+y)%classes), types.Exact), false),
		}})
	}
	a.Union(joined...)
	return h.compared
}

func TestJoiningShapesGrowsLinearly(t *testing.T) {
	once, twice := comparedJoining(manyShapes), comparedJoining(2*manyShapes)
	if twice > linearGrowth*once {
		t.Errorf(errGrowth, manyShapes, once, 2*manyShapes, twice)
	}
}

func comparedAdding(held int) int {
	h := &countingHierarchy{}
	a := types.NewArena()
	a.NormalizeAgainst(h)
	named := make([]types.Type, held)
	for i := range named {
		named[i] = a.Named(strconv.Itoa(i), types.Exact)
	}
	union := a.Union(named...)
	h.compared = 0
	a.Union(a.Named(selfClass, types.Exact), union)
	return h.compared
}

func TestAddingToAUnionGrowsLinearly(t *testing.T) {
	once, twice := comparedAdding(classes), comparedAdding(2*classes)
	if twice > linearGrowth*once {
		t.Errorf(errGrown, classes, once, 2*classes, twice)
	}
}

func TestShapesJoinAlikeBesideManyAtoms(t *testing.T) {
	a := types.NewArena()
	padding := make([]types.Type, paddingCases)
	for i := range padding {
		padding[i] = a.EnumCase(selfClass, strconv.Itoa(i))
	}
	var shapes []types.Type
	for _, c := range casefile.Fixed(t, containsCases, 3) {
		for _, src := range c[:2] {
			if shape := mustConvert(t, a, src); shape.Kind() == types.KindShape {
				shapes = append(shapes, shape)
			}
		}
	}
	for _, x := range shapes {
		for _, y := range shapes {
			want := a.Union(a.Union(x, y), a.Union(padding...))
			if got := a.Union(append(padding[:paddingCases:paddingCases], x, y)...); !types.Equal(got, want) {
				t.Errorf(errManyShapes, x, y, got, want)
			}
		}
	}
}
